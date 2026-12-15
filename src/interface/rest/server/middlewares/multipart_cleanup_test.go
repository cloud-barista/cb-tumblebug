package middlewares

import (
	"bytes"
	"context"
	"errors"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/labstack/echo/v4"
)

type ctxKey struct{}

// replaceRequest stands in for the middlewares that hand the handler a copy of the request.
func replaceRequest(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		c.SetRequest(c.Request().WithContext(context.WithValue(c.Request().Context(), ctxKey{}, 1)))
		return next(c)
	}
}

type countingReader struct {
	r io.Reader
	n int64
}

func (c *countingReader) Read(p []byte) (int, error) {
	n, err := c.r.Read(p)
	c.n += int64(n)
	return n, err
}

func multipartBody(t *testing.T, fileBytes int) (*bytes.Buffer, string) {
	t.Helper()
	body := &bytes.Buffer{}
	w := multipart.NewWriter(body)
	if err := w.WriteField("path", "/tmp"); err != nil {
		t.Fatal(err)
	}
	part, err := w.CreateFormFile("file", "upload.bin")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := part.Write(bytes.Repeat([]byte("x"), fileBytes)); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return body, w.FormDataContentType()
}

// spoolHandler parses the form with a tiny memory limit, so the file goes to a temp file, and records its path.
func spoolHandler(spooled *string) echo.HandlerFunc {
	return func(c echo.Context) error {
		if err := c.Request().ParseMultipartForm(1 << 10); err != nil {
			return err
		}
		fh := c.Request().MultipartForm.File["file"][0]
		f, err := fh.Open()
		if err != nil {
			return err
		}
		defer f.Close()
		if osFile, ok := f.(*os.File); ok {
			*spooled = osFile.Name()
		}
		return c.String(http.StatusOK, "ok")
	}
}

func TestRemoveMultipartTempFiles(t *testing.T) {
	t.Setenv("TMPDIR", t.TempDir())

	var spooled string
	e := echo.New()
	e.Use(RemoveMultipartTempFiles)
	e.Use(replaceRequest)
	e.POST("/upload", spoolHandler(&spooled))
	srv := httptest.NewServer(e)
	defer srv.Close()

	body, contentType := multipartBody(t, 64<<10)
	resp, err := http.Post(srv.URL+"/upload", contentType, body)
	if err != nil {
		t.Fatal(err)
	}
	io.Copy(io.Discard, resp.Body)
	resp.Body.Close()
	srv.Close() // waits for the server side of the request to finish

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}
	if spooled == "" {
		t.Fatal("the upload was not spooled to a temp file, so the test proves nothing")
	}
	if _, err := os.Stat(spooled); !os.IsNotExist(err) {
		t.Fatalf("temp file %s is still there after the request (stat err: %v)", spooled, err)
	}
}

func TestLimitMultipartBody(t *testing.T) {
	const limit = 32 << 10

	tests := []struct {
		name       string
		route      string
		fileBytes  int
		wantStatus int
		wantCalled bool
	}{
		{"oversized upload on a limited route is refused before the handler", "/ns/:nsId/transferFile/infra/:infraId", 64 << 10, http.StatusRequestEntityTooLarge, false},
		{"upload within the limit passes", "/ns/:nsId/transferFile/infra/:infraId", 1 << 10, http.StatusOK, true},
		{"other routes are not limited", "/ns/:nsId/other/:infraId", 64 << 10, http.StatusOK, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			called := false
			e := echo.New()
			e.Use(LimitMultipartBody(limit, "/transferFile"))
			e.POST(tt.route, func(c echo.Context) error {
				called = true
				if _, err := io.Copy(io.Discard, c.Request().Body); err != nil {
					return c.String(http.StatusBadRequest, err.Error())
				}
				return c.String(http.StatusOK, "ok")
			})

			body, contentType := multipartBody(t, tt.fileBytes)
			url := strings.NewReplacer(":nsId", "default", ":infraId", "infra01").Replace(tt.route)
			req := httptest.NewRequest(http.MethodPost, url, body)
			req.Header.Set(echo.HeaderContentType, contentType)
			rec := httptest.NewRecorder()
			e.ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus || called != tt.wantCalled {
				t.Fatalf("status = %d, handler called = %v; want %d, %v", rec.Code, called, tt.wantStatus, tt.wantCalled)
			}
		})
	}

	t.Run("a refused upload is read to the end so the client gets the reply, not a reset", func(t *testing.T) {
		e := echo.New()
		e.Use(LimitMultipartBody(limit, "/transferFile"))
		e.POST("/transferFile", func(c echo.Context) error { return c.String(http.StatusOK, "ok") })
		srv := httptest.NewServer(e)
		defer srv.Close()

		body, contentType := multipartBody(t, 8<<20)
		counted := &countingReader{r: body}
		req, err := http.NewRequest(http.MethodPost, srv.URL+"/transferFile", counted)
		if err != nil {
			t.Fatal(err)
		}
		req.ContentLength = int64(body.Len())
		req.Header.Set(echo.HeaderContentType, contentType)
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatalf("the client got an error instead of a reply: %v", err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusRequestEntityTooLarge || counted.n != req.ContentLength {
			t.Fatalf("status = %d, sent %d of %d bytes; want 413 and the whole body", resp.StatusCode, counted.n, req.ContentLength)
		}
	})

	t.Run("a body without a declared length is cut off at the limit", func(t *testing.T) {
		e := echo.New()
		e.Use(LimitMultipartBody(limit, "/transferFile"))
		var readErr error
		e.POST("/transferFile", func(c echo.Context) error {
			_, readErr = io.Copy(io.Discard, c.Request().Body)
			return c.String(http.StatusOK, "ok")
		})
		body, contentType := multipartBody(t, 64<<10)
		req := httptest.NewRequest(http.MethodPost, "/transferFile", io.NopCloser(body))
		req.ContentLength = -1
		req.Header.Set(echo.HeaderContentType, contentType)
		e.ServeHTTP(httptest.NewRecorder(), req)

		var tooLarge *http.MaxBytesError
		if !errors.As(readErr, &tooLarge) {
			t.Fatalf("read error = %v, want *http.MaxBytesError", readErr)
		}
	})
}
