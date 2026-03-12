package notes

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Note struct {
	ID        primitive.ObjectID `bson:"_id" json:"id"` //bson is used in case of mongodb , like in bson format we saved data into mongodb , so we are defining the key for bson  as well as json here.
	Title     string             `bson:"title" json:"title"`
	Content   string             `bson:"content" json:"contet"`
	Pinned    bool               `bson:"pinned" json:"pinned"`
	CreatedAt time.Time          `bson:"createdAt" json:"createdAt"`
	UpdatedAt time.Time          `bson:"updatedAt" json:"updatedAt"`
}

type CreateNoteRequest struct {
	Title   string `json:"title" binding:"required"` //by writing binding we are telling that this is a required field and if user doesnt provide this field and then throw an error.
	Content string `json:"content" binding:"required"`
	Pinned  bool   `json:"pinned"`
}

type UpdateNoteRequest struct {
	Title   *string `json:"title"`
	Content *string `json:"content"`
	Pinned  *bool   `json:"pinned"`
}
