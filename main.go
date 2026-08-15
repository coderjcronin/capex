package main

import (
	"bufio"
	"log"
	"os"
	"strings"

	"github.com/coderjcronin/capex/internal/database"
)

type apiConfig struct {
	db       database.Client
	platform string
}

func main() {

	if f, err := os.Open(".env"); err == nil {
		scanner := bufio.NewScanner(f)
		for scanner.Scan() {
			line := strings.TrimSpace(scanner.Text())
			if line == "" || strings.HasPrefix(line, "#") {
				continue
			}
			parts := strings.SplitN(line, "=", 2)
			if len(parts) != 2 {
				continue
			}
			key := strings.TrimSpace(parts[0])
			val := strings.Trim(strings.TrimSpace(parts[1]), `"`)
			if key != "" {
				// Only set if not already present in environment
				if _, exists := os.LookupEnv(key); !exists {
					os.Setenv(key, val)
				}
			}
			if scanner.Err() != nil {
				log.Fatal(scanner.Err())
			}
		}
		f.Close()
	}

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
