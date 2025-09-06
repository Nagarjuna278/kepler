package api

import (
	"github.com/Nagarjuna278/kepler/api/docs"
	"github.com/Nagarjuna278/kepler/api/users"
	"github.com/Nagarjuna278/kepler/database"
	"github.com/labstack/echo/v4"
)

// SetupAPI routes is reponsible for all the path routing and adding middleware to the paths like validating the JWT and such if any
func SetupAPIroutes(e *echo.Echo, h *database.Handler) {

	usersGroup := e.Group("/users")
	users.SetupUserRoutes(usersGroup, h)

	docsGroup := e.Group("/docs")
	docsGroup.Use(users.JWTAuthMiddleware)
	docs.SetupDocsRoutes(docsGroup, h)
}
