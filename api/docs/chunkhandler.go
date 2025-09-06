package docs

import (
	"fmt"
	"net/http"

	"github.com/Nagarjuna278/kepler/database"
	"github.com/labstack/echo/v4"
)

func (h *DocHandler) editChunk(c echo.Context) error {
	fmt.Println("editing the doc")
	newchunk := new(database.Chunk)
	if err := c.Bind(&newchunk); err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "Bad Request"})
	}

	var fetchchunk database.Doc
	result := h.DB.Find(&fetchchunk, "chunkid = ?", newchunk.ChunkId)

	if result.Error != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": "error fetching the chunk"})
	}

	return c.JSON(http.StatusCreated, echo.Map{"message": "successfully edited the doc"})
}
