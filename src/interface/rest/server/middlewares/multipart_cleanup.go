/*
Copyright 2019 The Cloud-Barista Authors.
Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at
    http://www.apache.org/licenses/LICENSE-2.0
Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package middlewares

import (
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"

	"github.com/labstack/echo/v4"
)

// RemoveMultipartTempFiles deletes upload temp files; net/http skips them once a middleware replaces the request.
func RemoveMultipartTempFiles(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		defer func() {
			if form := c.Request().MultipartForm; form != nil {
				_ = form.RemoveAll()
			}
		}()
		return next(c)
	}
}

// maxDiscardBytes bounds how much of a refused upload is read and thrown away before the reply.
const maxDiscardBytes = 4 << 30

// LimitMultipartBody refuses a multipart body above maxBytes on routes whose path contains one of routeParts.
func LimitMultipartBody(maxBytes int64, routeParts ...string) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			req := c.Request()
			onRoute := slices.ContainsFunc(routeParts, func(part string) bool { return strings.Contains(c.Path(), part) })
			if !onRoute || !strings.HasPrefix(req.Header.Get(echo.HeaderContentType), echo.MIMEMultipartForm) {
				return next(c)
			}
			if req.ContentLength > maxBytes {
				// Answering mid-upload resets the connection for the client and for proxies in between
				_, _ = io.CopyN(io.Discard, req.Body, maxDiscardBytes)
				return c.JSON(http.StatusRequestEntityTooLarge, map[string]string{
					"message": fmt.Sprintf("upload too large: the request body may be at most %d bytes", maxBytes),
				})
			}
			req.Body = http.MaxBytesReader(c.Response(), req.Body, maxBytes)
			return next(c)
		}
	}
}
