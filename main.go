package main

import (
	"database/sql"
	"embed"
	"io"
	"log"
	"net/http"
	"os"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/joho/godotenv"

	"github.com/coderjcronin/capex/internal/database"

	_ "github.com/lib/pq"
)

type apiConfig struct {
	db *database.Queries
}

//go:embed static_html/*
var staticFiles embed.FS

func main() {

	if err := godotenv.Load(".env"); err != nil {
		log.Fatal("Error loading .env file")
	}

	pathToDB := os.Getenv("DB_PATH")
	platform := os.Getenv("PLATFORM")
	if platform == "dev" {
		log.Println("Running in development mode")
	} else if platform == "prod" {
		log.Println("Running in production mode")
	}

	if pathToDB == "" {
		log.Fatal("DB_PATH environment variable is not set")
	}

	apicfg := apiConfig{}

	db, err := sql.Open("postgres", pathToDB)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	dbQueries := database.New(db)
	apicfg.db = dbQueries
	log.Println("Database connected.")

	if platform == "" {
		log.Fatal("PLATFORM environment variable is not set")
	}

	r := chi.NewRouter()
	r.Use(middleware.Logger)

	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"*"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"*"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: false,
		MaxAge:           300,
	}))

	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		f, err := staticFiles.Open("static_html/index.html")
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		defer f.Close()
		if _, err := io.Copy(w, f); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
	})

	r.Route("/api", func(r chi.Router) {
		r.Get("/contributors/active", apicfg.handlerListActiveContributors)
		r.Post("/events/{eventID}/checkin/{contributorID}", apicfg.handlerCheckInContributor)
		r.Get("/events/{eventID}/stats", apicfg.handlerGetEventStats)
	})

	r.Get("/reset", func(w http.ResponseWriter, r *http.Request) {
		if platform != "dev" {
			w.WriteHeader(http.StatusForbidden)
			w.Write([]byte("Reset endpoint is only available in development mode"))
			return
		} else {
			log.Println("Resetting database...")
			apicfg.db.WipeUserTable(r.Context())
			apicfg.db.WipeContributorTable(r.Context())
			apicfg.db.WipeBanlistTable(r.Context())
			apicfg.db.WipeEventTable(r.Context())
			apicfg.db.WipeStatusTable(r.Context())
			w.Write([]byte("CAPEX API reset"))
		}
	})
	http.ListenAndServe(":8080", r)

}
