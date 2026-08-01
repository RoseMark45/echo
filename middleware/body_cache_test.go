package middleware

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/labstack/echo/v4"
)

type bindPayload struct {
	Foo string `json:"foo" xml:"foo" form:"foo"`
}

func TestCachedBinderRestoresBodyAfterBind(t *testing.T) {
	tests := []struct {
		name        string
		contentType string
		body        string
	}{
		{name: "json", contentType: echo.MIMEApplicationJSON, body: `{"foo":"bar"}`},
		{name: "xml", contentType: echo.MIMEApplicationXML, body: `<payload><foo>bar</foo></payload>`},
		{name: "form", contentType: echo.MIMEApplicationForm, body: `foo=bar`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := echo.New()
			e.Binder = CachedBinder{Binder: e.Binder}
			e.Use(BodyCache())
			e.Use(func(next echo.HandlerFunc) echo.HandlerFunc {
				return func(c echo.Context) error {
					var payload bindPayload
					if err := c.Bind(&payload); err != nil {
						return err
					}
					if payload.Foo != "bar" {
						t.Fatalf("Bind() decoded Foo=%q, want bar", payload.Foo)
					}
					return next(c)
				}
			})
			e.POST("/", func(c echo.Context) error {
				body, err := io.ReadAll(c.Request().Body)
				if err != nil {
					return err
				}
				if string(body) != tt.body {
					t.Fatalf("downstream body=%q, want %q", string(body), tt.body)
				}
				return c.NoContent(http.StatusNoContent)
			})

			req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(tt.body))
			req.Header.Set(echo.HeaderContentType, tt.contentType)
			rec := httptest.NewRecorder()

			e.ServeHTTP(rec, req)
			if rec.Code != http.StatusNoContent {
				t.Fatalf("status=%d, body=%s", rec.Code, rec.Body.String())
			}
		})
	}
}

func TestBodyCacheHandlesEmptyBody(t *testing.T) {
	e := echo.New()
	e.Use(BodyCache())
	e.POST("/", func(c echo.Context) error {
		body, err := io.ReadAll(c.Request().Body)
		if err != nil {
			return err
		}
		if len(body) != 0 {
			t.Fatalf("body=%q, want empty", string(body))
		}
		return c.NoContent(http.StatusNoContent)
	})

	req := httptest.NewRequest(http.MethodPost, "/", http.NoBody)
	rec := httptest.NewRecorder()

	e.ServeHTTP(rec, req)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("status=%d, body=%s", rec.Code, rec.Body.String())
	}
}

func TestBodyCacheRejectsLargeBody(t *testing.T) {
	e := echo.New()
	e.Use(BodyCacheWithConfig(BodyCacheConfig{Limit: 3}))
	e.POST("/", func(c echo.Context) error {
		t.Fatal("handler should not run for oversized body")
		return nil
	})

	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader("too large"))
	rec := httptest.NewRecorder()

	e.ServeHTTP(rec, req)
	if rec.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("status=%d, want %d", rec.Code, http.StatusRequestEntityTooLarge)
	}
}

func TestRawBodyReturnsCopy(t *testing.T) {
	e := echo.New()
	e.Use(BodyCache())
	e.POST("/", func(c echo.Context) error {
		raw := RawBody(c)
		raw[0] = 'X'
		again := RawBody(c)
		if string(again) != "abc" {
			t.Fatalf("RawBody returned mutable cache: %q", string(again))
		}
		return c.NoContent(http.StatusNoContent)
	})

	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader("abc"))
	rec := httptest.NewRecorder()

	e.ServeHTTP(rec, req)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("status=%d, body=%s", rec.Code, rec.Body.String())
	}
}
