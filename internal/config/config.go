package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	MongoURI   string
	MongoDB    string
	ServerPort string
}

func LoadConfig() (Config, error) {

	//godotenv.load read .env and set them into the process environment
	//after setting the .env file into the process environment then we will use os.Getenv function to get that particular value

	//Can understand this as we install dotenv package in nodejs and then use dotenv.config() then only we able to use process.env.VARIABLE_NAME , can understand like this

	if err := godotenv.Load(); err != nil {

		return Config{}, fmt.Errorf("Failed to load .env")

	}

	mongoURI, err := abstractEnvValues("MONGO_URI")

	if err != nil {

		return Config{}, err

	}
	mongoDB, err := abstractEnvValues("MONGO_DB_NAME")

	if err != nil {

		return Config{}, err

	}
	port, err := abstractEnvValues("PORT")

	if err != nil {

		return Config{}, err

	}

	return Config{

		MongoURI:   mongoURI,
		MongoDB:    mongoDB,
		ServerPort: port,
	}, nil

}

func abstractEnvValues(key string) (string, error) {

	val := os.Getenv(key)

	if val == "" {

		return "", fmt.Errorf("Missing env variable")

	}

	return val, nil

}
