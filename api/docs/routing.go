package docs

import (
	"github.com/Nagarjuna278/kepler/database"
	"github.com/labstack/echo/v4"
	"gorm.io/gorm"
)

type DocHandler struct {
	DB *gorm.DB
}

func SetupDocsRoutes(g *echo.Group, h *database.Handler) {
	dh := &DocHandler{DB: h.DB}
	g.POST("/createdoc", dh.createDoc)
}
