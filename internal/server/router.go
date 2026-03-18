package server

import (
	"golangcrudproject/internal/notes"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/mongo"
)

func NewRouter(db *mongo.Database) *gin.Engine {

	router := gin.Default()

	router.GET("/health", func(c *gin.Context) {

		c.JSON(http.StatusOK, gin.H{

			"success": true,
			"message": "GoodBye World",
		})

	})

	notes.RegisterRoutes(router, db)

	return router

}
