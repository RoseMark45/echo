package middleware

import (
	"bytes"
	"errors"
	"io"
	"net/http"

	"github.com/labstack/echo/v4"
)

const DefaultBodyCacheLimit int64 = 1 << 20

const bodyCacheKey = "body_cache.raw_body"

var ErrBodyTooLarge = errors.New("request body exceeds configured cache limit")

type BodyCacheConfig struct {
	Limit int64
}

type CachedBinder struct {
	Binder echo.Binder
}

func BodyCache() echo.MiddlewareFunc {
	return BodyCacheWithConfig(BodyCacheConfig{})
}

func BodyCacheWithConfig(config BodyCacheConfig) echo.MiddlewareFunc {
	limit := config.Limit
	if limit <= 0 {
		limit = DefaultBodyCacheLimit
	}

	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			body, err := cacheRequestBody(c.Request(), limit)
			if err != nil {
				if errors.Is(err, ErrBodyTooLarge) {
					return echo.NewHTTPError(http.StatusRequestEntityTooLarge, ErrBodyTooLarge.Error())
				}
				return err
			}

			c.Set(bodyCacheKey, body)
			return next(c)
		}
	}
}

func (b CachedBinder) Bind(i interface{}, c echo.Context) error {
	if err := binderOrDefault(b.Binder).Bind(i, c); err != nil {
		return err
	}
	RestoreBody(c)
	return nil
}

func RawBody(c echo.Context) []byte {
	body, _ := c.Get(bodyCacheKey).([]byte)
	if body == nil {
		return nil
	}

	copied := make([]byte, len(body))
	copy(copied, body)
	return copied
}

func RestoreBody(c echo.Context) {
	body, _ := c.Get(bodyCacheKey).([]byte)
	if body == nil || c.Request() == nil {
		return
	}

	c.Request().Body = io.NopCloser(bytes.NewReader(body))
}

func cacheRequestBody(req *http.Request, limit int64) ([]byte, error) {
	if req == nil || req.Body == nil {
		return nil, nil
	}

	limited := http.MaxBytesReader(nil, req.Body, limit)
	body, err := io.ReadAll(limited)
	if err != nil {
		req.Body.Close()
		if isTooLarge(err) {
			return nil, ErrBodyTooLarge
		}
		return nil, err
	}

	if err := req.Body.Close(); err != nil {
		return nil, err
	}

	req.Body = io.NopCloser(bytes.NewReader(body))
	return body, nil
}

func binderOrDefault(b echo.Binder) echo.Binder {
	if b != nil {
		return b
	}
	return &echo.DefaultBinder{}
}

func isTooLarge(err error) bool {
	var maxBytesErr *http.MaxBytesError
	return errors.As(err, &maxBytesErr)
}
