package routes

import (
	"go-lambda/internal/database"
	modules "go-lambda/internal/modules/auth"
	"net/http"

	"github.com/labstack/echo/v4"
)

// type DBProvider func(context.Context) (*gorm.DB, error)

type Routers struct {
	getDB database.Provider
}

func Routes(e *echo.Echo, getDB database.Provider) {
	g := e.Group("/api/v1")
	g.GET("/health", func(c echo.Context) error {
		return c.JSON(http.StatusOK, map[string]string{
			"messages": "OK",
		})
	})

	modules.AuthRoute(g, getDB)
}
