package notes

import (
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// So basically through handler we talk with our DB through our repo which we created in notes.repo file.

type Handler struct {
	repo *NotesRepo
}

func NewHanlder(repo *NotesRepo) *Handler {

	return &Handler{

		repo,
	}

}

func (h *Handler) CreateNote(c *gin.Context) {

	var req CreateNoteRequest

	//this shouldbindjson is going to do 2 things, first parse the json into req struct like the struct format we defined and second will validate the data we are recieving with the help of binding tag we used inside our struct that whether the field is required or anything else.
	if err := c.ShouldBindJSON(&req); err != nil {

		fmt.Println(err)
		c.JSON(http.StatusBadRequest, gin.H{

			"success": false,
			"message": "failed",
			"error":   err,
		})

		return
	}

	now := time.Now().UTC()

	note := Note{

		ID:        primitive.NewObjectID(),
		Title:     req.Title,
		Content:   req.Content,
		CreatedAt: now,
		UpdatedAt: now,
	}

	created, err := h.repo.CreateNote(c.Request.Context(), note) //c.Request.Context() provides us the parent contexrt which we need to pass here as our method inside our repo expects the parent context.

	if err != nil {

		c.JSON(http.StatusInternalServerError, gin.H{

			"success": false,
			"message": "failed",
			"error":   fmt.Sprintf("Failed to create note %s", err),
		})
		return

	}

	c.JSON(http.StatusCreated, gin.H{

		"success": true,
		"message": "success",
		"data":    created,
	})
}

func (h *Handler) ListNotes(c *gin.Context) {

	ctx := c.Request.Context()

	notes, err := h.repo.ListNotes(ctx)

	if err != nil {

		c.JSON(http.StatusBadGateway, gin.H{

			"success": false,
			"message": "failed",
			"error":   err,
		})

		return

	}

	c.JSON(http.StatusOK, gin.H{

		"success": true,
		"message": "success",
		"data":    notes,
	})

}

func (h *Handler) GetNoteById(c *gin.Context) {

	id := c.Param("id")

	if id == "" {

		c.JSON(http.StatusBadRequest, gin.H{

			"success": false,
			"message": "failed",
			"error":   "please provide id of the note",
		})

		return
	}

	objectId, err := primitive.ObjectIDFromHex(id) //this will convert the string into mongo object id type

	if err != nil {

		c.JSON(http.StatusBadRequest, gin.H{

			"success": false,
			"message": "failed",
			"error":   "invalid id",
		})

		return

	}

	note, err := h.repo.ListNoteById(c.Request.Context(), objectId)

	if err != nil {

		c.JSON(http.StatusBadRequest, gin.H{

			"success": false,
			"message": "failed",
			"error":   err,
		})

		return

	}

	c.JSON(http.StatusOK, gin.H{

		"success": true,
		"message": "success",
		"data":    note,
	})

}

func (h *Handler) UpdateNoteById(c *gin.Context) {

	id := c.Param("id")

	if id == "" {

		c.JSON(http.StatusBadRequest, gin.H{

			"success": false,
			"message": "failed",
			"error":   "please provide id of the note",
		})

		return
	}

	objId, err := primitive.ObjectIDFromHex(id)

	if err != nil {

		c.JSON(http.StatusBadRequest, gin.H{

			"success": false,
			"message": "failed",
			"error":   "please provide valid id",
		})

		return

	}

	var req UpdateNoteRequest

	if err := c.ShouldBindJSON(&req); err != nil {

		c.JSON(http.StatusBadRequest, gin.H{

			"success": false,
			"message": "failed",
			"error":   "please provide valid data to update note",
		})

		return

	}

	updated, err := h.repo.UpdateNote(c.Request.Context(), objId, req)

	if err != nil {

		c.JSON(http.StatusInternalServerError, gin.H{

			"success": false,
			"message": "failed",
			"error":   "failed to update the note",
		})

		return

	}

	c.JSON(http.StatusOK, gin.H{

		"success": true,
		"message": "success",
		"data":    updated,
	})

}

func (h *Handler) DeleteNote(c *gin.Context) {

	id := c.Param("id")

	if id == "" {

		c.JSON(http.StatusBadRequest, gin.H{

			"success": false,
			"message": "failed",
			"error":   "please provide id of the note",
		})

		return
	}

	objId, err := primitive.ObjectIDFromHex(id)

	if err != nil {

		c.JSON(http.StatusBadRequest, gin.H{

			"success": false,
			"message": "failed",
			"error":   "please provide valid id",
		})

		return

	}

	res, err := h.repo.DeleteNote(c.Request.Context(), objId)

	if err != nil {

		c.JSON(http.StatusInternalServerError, gin.H{

			"success": false,
			"message": "failed",
			"error":   "failed to delete the note",
		})

		return

	}

	if !res {

		c.JSON(http.StatusNotFound, gin.H{

			"success": false,
			"message": "failed",
			"error":   "note not found",
		})

		return

	}

	c.JSON(http.StatusNoContent, gin.H{

		"success": true,
		"message": "success",
		"data":    "note deleted successfully",
	})

}
