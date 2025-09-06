package users

import (
	"github.com/Nagarjuna278/kepler/database"
	"github.com/labstack/echo/v4"
	"gorm.io/gorm"
)

type userHandler struct {
	DB *gorm.DB
}

func SetupUserRoutes(g *echo.Group, h *database.Handler) {
	userHandler := &userHandler{DB: h.DB}
	g.POST("/signup", userHandler.createUser)
	g.POST("/signin", userHandler.loginUser)
}
