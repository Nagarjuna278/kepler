package docs

import (
	"net/http"

	"github.com/Nagarjuna278/kepler/database"
	"github.com/labstack/echo/v4"
)

func (h *DocHandler) createDoc(c echo.Context) error {
	newdoc := new(database.Doc)
	newchunk := new(database.Chunk)
	newdoc.Chunks = append(newdoc.Chunks, *newchunk)
	if err := h.DB.Create(newdoc).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": "Internal server error on creating the document"})
	}
	return c.JSON(http.StatusCreated, echo.Map{"message": "successfully created the doc", "data": newdoc})
}

type ChunkList struct {
	ChunkId int64
	Content string
}

func (h *DocHandler) addChunk(c echo.Context) error {
	newchunk := new(database.EditChunk)

	// A Bind error typically means a bad request, not a server error.
	if err := c.Bind(&newchunk); err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "Invalid request body"})
	}

	// Start a database transaction. All subsequent operations will be part of this.
	tx := h.DB.Begin()

	// If any part of the function fails, the deferred rollback will revert all changes.
	// The final tx.Commit() will override this if successful.
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			panic(r) // Re-throw the panic to be handled by higher-level error handlers
		}
	}()

	var err error

	switch newchunk.Oper {
	case database.Add:
		// Create an EditChunk to log the operation
		if err = tx.Create(&newchunk).Error; err != nil {
			tx.Rollback()
			return c.JSON(http.StatusInternalServerError, echo.Map{"error": "Failed to create log entry for chunk addition"})
		}
		// The actual chunk creation/splitting logic would go here.
		// For example: err = tx.Create(&database.Chunk{Text: newchunk.Text, DocID: someID}).Error

	case database.Del:
		// Use the correct model for deletion (e.g., database.Chunk)
		if err = tx.Delete(&database.Chunk{}, "id = ? ", newchunk.ChunkId).Error; err != nil {
			tx.Rollback()
			return c.JSON(http.StatusInternalServerError, echo.Map{"error": "Failed to delete the chunk"})
		}

	case database.Replace:
		// Find the correct chunk by ID and update its content
		if err = tx.Model(&database.Chunk{}).Where("id = ?", newchunk.ChunkId).Update("Text", newchunk.Text).Error; err != nil {
			tx.Rollback()
			return c.JSON(http.StatusInternalServerError, echo.Map{"error": "Failed to update chunk content"})
		}

	default:
		tx.Rollback()
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "Invalid operation type provided"})
	}

	// If no errors occurred, commit the transaction.
	if tx.Commit().Error != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": "Failed to commit database transaction"})
	}

	return c.JSON(http.StatusAccepted, echo.Map{"message": "Chunk operation completed"})
}
