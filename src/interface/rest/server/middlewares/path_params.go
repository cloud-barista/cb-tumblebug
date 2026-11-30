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
	"net/url"
	"slices"
	"strings"

	"github.com/labstack/echo/v4"
)

// DecodePathParams hands handlers the decoded value of each path parameter, so an ID such as
// "aws+ap-northeast-2+t3.small" is the same whether the client sent "+" or "%2B". Echo routes on
// URL.RawPath when it is set (an escape the path did not need, like "%2B") and then passes the values
// through undecoded; without RawPath they are already decoded. Parameters named in skip stay as sent.
func DecodePathParams(skip ...string) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			if c.Request().URL.RawPath == "" {
				return next(c)
			}
			names, values := c.ParamNames(), c.ParamValues()
			for i := range values {
				if i < len(names) && slices.Contains(skip, names[i]) {
					continue
				}
				// an encoded slash stays encoded: handlers build store keys and downstream paths from these values
				if decoded, err := url.PathUnescape(values[i]); err == nil && !strings.Contains(decoded, "/") {
					values[i] = decoded
				}
			}
			c.SetParamValues(values...)
			return next(c)
		}
	}
}
