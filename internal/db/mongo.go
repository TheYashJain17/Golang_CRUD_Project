package db

import (
	"context"
	"fmt"
	"golangcrudproject/internal/config"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func Connect(cfg config.Config) (*mongo.Client, *mongo.Database, error) {

	//this prevents your app from freezing
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*10)

	defer cancel()

	clientOptions := options.Client().ApplyURI(cfg.MongoURI)

	client, err := mongo.Connect(ctx, clientOptions)

	if err != nil {

		return nil, nil, fmt.Errorf("mongo connection failed")

	}

	if err := client.Ping(ctx, nil); err != nil {

		// fmt.Println(err)

		return nil, nil, fmt.Errorf("mongo ping failed")

	}

	database := client.Database(cfg.MongoDB)

	return client, database, nil

}
func Disconnect(client *mongo.Client) error {

	ctx, cancel := context.WithTimeout(context.Background(), time.Second*10)

	defer cancel()

	return client.Disconnect(ctx)

}
