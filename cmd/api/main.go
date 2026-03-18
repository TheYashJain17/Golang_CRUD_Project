package main

//Now here in this main.go file we will connect everything which we build till yet config, db, server and will prepare a proper system.

import (
	"fmt"
	"golangcrudproject/internal/config"
	"golangcrudproject/internal/db"
	"golangcrudproject/internal/server"
	"log"
)

func main() {

	cfg, err := config.LoadConfig() //first of all loading our env variables by loading config

	if err != nil {

		log.Fatalf("Config Error %v", err)

	}

	client, database, err := db.Connect(cfg) //now here we are establishing connection with the DB and passing the config file which we fetched above

	if err != nil {

		fmt.Println(err)

		log.Fatalf("DB Error")

	}

	defer func() {

		if err := db.Disconnect(client); err != nil { //for safety reasons if something goes wrong calling disconnect method

			log.Printf("mongo disconnected")

		}

	}()

	router := server.NewRouter(database) //now finally here creating a new router

	addr := fmt.Sprintf(":%s", cfg.ServerPort) //fetching the port from the loaded config.

	if err := router.Run(addr); err != nil { // here running the router on the extracted port.

		log.Fatalf("Server Failed")

	}

}
