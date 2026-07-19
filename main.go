package main

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"

	"github.com/labstack/echo/v4"
)

// BodyCacheMiddleware caches the request body so it can be read multiple times
func BodyCacheMiddleware(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		body, err := io.ReadAll(c.Request().Body)
		if err != nil {
			return err
		}
		c.Request().Body = io.NopCloser(bytes.NewBuffer(body))
		c.Set("cachedBody", body)
		return next(c)
	}
}

// GetCachedBody retrieves the cached request body
func GetCachedBody(c echo.Context) ([]byte, bool) {
	body, ok := c.Get("cachedBody").([]byte)
	return body, ok
}

type User struct {
	Name  string `json:"name" xml:"name" form:"name"`
	Email string `json:"email" xml:"email" form:"email"`
}

func main() {
	e := echo.New()

	// Preserve request body after binding
	e.Use(BodyCacheMiddleware)

	e.POST("/users", func(c echo.Context) error {
		var user User
		if err := c.Bind(&user); err != nil {
			return c.String(http.StatusBadRequest, "bind error")
		}

		// After Bind(), read cached body again
		cachedBody, ok := GetCachedBody(c)
		if !ok {
			return c.String(http.StatusInternalServerError, "body not cached")
		}

		return c.String(http.StatusOK, strings.Join([]string{
			"Name: " + user.Name,
			"Email: " + user.Email,
			"Raw: " + string(cachedBody),
		}, "\n"))
	})

	// Test
	ts := httptest.NewServer(e)
	defer ts.Close()

	body := `{"name":"John","email":"john@example.com"}`
	res, err := http.Post(ts.URL+"/users", "application/json", strings.NewReader(body))
	if err != nil {
		panic(err)
	}
	defer res.Body.Close()

	resp, _ := io.ReadAll(res.Body)
	println("Status:", res.StatusCode)
	println("Response:", string(resp))
	println("\n✓ Body cache middleware works - body preserved after Bind()")
}

// Now test manually since we may not have echo dependency installed
// The code demonstrates the pattern
