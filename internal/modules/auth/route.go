package auth

import (
	"go-lambda/internal/database"
	"go-lambda/internal/repositories"

	"github.com/labstack/echo/v4"
)

func AuthRoute(g *echo.Group, getDB database.Provider) {
	repo := repositories.NewUserRepo(getDB)
	sv := NewUserService(repo)
	h := NewUserHandler(sv)

	u := g.Group("/user")
	u.GET("/", h.GetByEmail)

}
