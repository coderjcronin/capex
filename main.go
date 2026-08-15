package main

import (
	"log"
	"os"

	"github.com/joho/godotenv"

	"github.com/coderjcronin/capex/internal/database"
)

type apiConfig struct {
	db       database.Client
	platform string
}

func main() {

	godotenv.Load(".env")

	pathToDB := os.Getenv("DB_PATH")
	platform := os.Getenv("PLATFORM")

	if pathToDB == "" {
		log.Fatal("DB_PATH environment variable is not set")
	}

	db, err := database.NewClient(pathToDB)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	if platform == "" {
		log.Fatal("PLATFORM environment variable is not set")
	}

	config := apiConfig{
		db:       db,
		platform: platform,
	}

	//println("DB_PATH:", config.db)
	println("PLATFORM:", config.platform)
}
