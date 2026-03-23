package notes

import (
	"context"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.mongodb.org/mongo-driver/v2/bson"
)

/*

repo is nothing but our data access layer , which means all the functions which are going to directly interact with our db like find , create etc
are going to be kept here

*/

type NotesRepo struct {
	collection *mongo.Collection
}

func NewNotesRepo(db *mongo.Database) *NotesRepo {

	return &NotesRepo{

		collection: db.Collection("notes"),
	}

}

/*

Here we are following the concept of parent and child content, what we usually do is , we define context.Background() as our parent context
Nut now here we are taking parent context as the params which we are passing inside the context.Withtimeout() and thats how we are defining
5 seconds of timeout  this is extra security and  we know it is not a good practice to define parent context again and again
if we already have a parent context , so thats why using this approach

*/

/*
In Simple words

We derive a child context from the parent context using context.WithTimeout.
This child context will automatically be cancelled if:
1. The parent context is cancelled, or
2. The timeout of 5 seconds is reached.

This ensures that the database operation does not run indefinitely
and is bounded by a maximum execution time.
*/

func (r *NotesRepo) CreateNote(parentCtx context.Context, note Note) (Note, error) {

	childCtx, cancel := context.WithTimeout(parentCtx, time.Second*5)

	defer cancel()

	_, err := r.collection.InsertOne(childCtx, note) //now here we will pass the child context which we generated with the help of parent context , because child content has the 5 seconds duration limit , if something wrong happens we wil cancel the operation.

	if err != nil {

		return Note{}, fmt.Errorf("Failed to create the note")

	}

	return note, nil
}

func (r *NotesRepo) ListNotes(parentCtx context.Context) ([]Note, error) {

	ctx, cancel := context.WithTimeout(parentCtx, time.Second*5)

	defer cancel()

	// var requestedData Note;

	filter := bson.M{} //bson.M is a map which is used to create filter for passing in the below query which mongo filter expects , this is a empty filter.

	cursor, err := r.collection.Find(ctx, filter) //this find returns cursor which is like a iterator over the matching documents.

	if err != nil {

		fmt.Println(err)

		return nil, fmt.Errorf("Finding notes failed %W", err)

	}

	defer cursor.Close(ctx) //cursor must be called after the use to avoid any kind of leaks.

	var notes []Note

	if err := cursor.All(ctx, &notes); err != nil { //so cursor.All will read all the documents and will decode as per our struct which we stored inside notes variable

		return nil, fmt.Errorf("Decoding notes failed %W", err)

	}

	return notes, nil

}

func (r *NotesRepo) ListNoteById(parentCtx context.Context, id primitive.ObjectID) (Note, error) {

	ctx, cancel := context.WithTimeout(parentCtx, time.Second*5)

	defer cancel()

	filter := bson.M{"_id": id} //using _id because inside our note model under bson we have mentioned id as _id so it would be saved as _id thats why taking _id here.

	var note Note

	if err := r.collection.FindOne(ctx, filter, options.FindOne()).Decode(&note); //here findone doesnt returns a cursor like find command , its only returns a single document thats why using options as 3 parameter adn decoding that with the help of variable we made above , obviously passing pointer value because want to store the data inside the variable we made.
	err != nil {

		return Note{}, fmt.Errorf("Getting error in finding document: %w", err)

	}

	return note, nil

}

func (r *NotesRepo) UpdateNote(parentCtx context.Context, id primitive.ObjectID, note UpdateNoteRequest) (Note, error) {

	ctx, cancel := context.WithTimeout(parentCtx, time.Second*5)

	defer cancel()

	idInterface := bson.M{"_id": id}

	updateInterface := bson.M{

		"$set": bson.M{

			"title":     note.Title,
			"content":   note.Content,
			"pinned":    note.Pinned,
			"UpdatedAt": time.Now().UTC(),
		},
	}

	after := options.After //this will help us the get the document as it would be after update.

	opts := options.FindOneAndUpdateOptions{ //now this one will help us in getting the actual document which would look after update and we will use the after we created inside this.

		ReturnDocument: &after,
	}

	var updateNote Note

	err := r.collection.FindOneAndUpdate(ctx, idInterface, updateInterface, &opts).Decode(updateNote)

	if err != nil {

		return Note{}, fmt.Errorf("Update note failed %w", err)

	}

	return updateNote, nil

}

func (r *NotesRepo) DeleteNote(parentCtx context.Context, id primitive.ObjectID) (bool, error) {

	ctx, cancel := context.WithTimeout(parentCtx, time.Second*5)

	defer cancel()

	filter := bson.M{"_id": id}

	res, err := r.collection.DeleteOne(ctx, filter)

	if err != nil {

		return false, fmt.Errorf("failed to delete the note %w", err)

	}

	if res.DeletedCount == 0 {

		return false, fmt.Errorf("failed to delete the note %w", err)

	}

	return true, nil

}
