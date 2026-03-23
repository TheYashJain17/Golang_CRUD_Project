package notes

import (
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/mongo"
)

// Here we are registering routes which we will add inside our main router file.

func RegisterRoutes(r *gin.Engine, db *mongo.Database) {

	repo := NewNotesRepo(db) //creating repo with the help of db

	h := NewHanlder(repo) //creating handler with the help of repo

	notesGroup := r.Group("/notes") //creating a group for routes that will cnsist of endpoint /notes
	{

		notesGroup.POST("", h.CreateNote) //now here we will add single single methods like GET POST ETC and please follow the same syntax , like curly braces should be in next line like did here else will get error
		notesGroup.GET("", h.ListNotes)
		notesGroup.GET("/:id", h.GetNoteById)
		notesGroup.PUT("/:id", h.UpdateNoteById)
		notesGroup.DELETE("/:id", h.DeleteNote)

	}

}
