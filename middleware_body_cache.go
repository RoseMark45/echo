package main

import (
	"bytes"
	"io"
	"net/http"
)

// CachedBodyWriter is a helper that saves request body for re-reading
type CachedBodyWriter struct {
	body []byte
}

// WrapBody returns a new ReadCloser that can be re-read
func WrapBody(r *http.Request) ([]byte, error) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		return nil, err
	}
	r.Body = io.NopCloser(bytes.NewBuffer(body))
	return body, nil
}

// EchoContext represents the subset of echo.Context we need
type EchoContext interface {
	Request() *http.Request
	Set(key string, val interface{})
	Get(key string) interface{}
}

// BodyCacheEchoMiddleware is an echo-compatible body cache middleware
// Usage: e.Use(BodyCacheEchoMiddleware)
func BodyCacheEchoMiddleware(next func(EchoContext) error) func(EchoContext) error {
	return func(c EchoContext) error {
		body, err := WrapBody(c.Request())
		if err != nil {
			return err
		}
		c.Set("cachedBody", body)
		return next(c)
	}
}
