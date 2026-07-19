package main

import (
    "github.com/labstack/echo/v4"
    "github.com/labstack/echo/v4/middleware"
)

func main() {
    e := echo.New()

    // Configure the BodyCache middleware
    bodyCacheConfig := middleware.BodyCacheConfig{
        MaxBodySize: 1024 * 1024, // 1MB
    }

    // Use the BodyCache middleware
    e.Use(middleware.BodyCache(bodyCacheConfig))

    // Other middlewares and routes
    e.Use(middleware.Logger())
    e.Use(middleware.Recover())

    e.POST("/bind", func(c echo.Context) error {
        var data map[string]interface{}
        if err := c.Bind(&data); err!= nil {
            return err
        }
        return c.JSON(http.StatusOK, data)
    })

    e.Start(":8080")
}
