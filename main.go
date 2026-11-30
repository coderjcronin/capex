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
	db                *database.Queries
	jwtSecret         string
	wpAPIKey          string
	platform          string
	squareSigKey      string
	squareWebhookURL  string
	squareAccessToken string
}

//go:embed static_html/*
var staticFiles embed.FS

func main() {

	if err := godotenv.Load(".env"); err != nil {
		log.Fatal("Error loading .env file")
	}

	pathToDB := os.Getenv("DB_PATH")
	platform := os.Getenv("PLATFORM")
	switch platform {
	case "dev":
		log.Println("Running in development mode")
	case "prod":
		log.Println("Running in production mode")
	default:
		log.Fatal("Invalid PLATFORM environment variable")
	}

	if pathToDB == "" {
		log.Fatal("DB_PATH environment variable is not set")
	}

	db, err := sql.Open("postgres", pathToDB)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	dbQueries := database.New(db)

	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		log.Fatal("JWT_SECRET environment variable is not set")
	}
	wpAPIKey := os.Getenv("WP_API_KEY")

	apicfg := apiConfig{
		db:                dbQueries,
		jwtSecret:         jwtSecret,
		wpAPIKey:          wpAPIKey,
		platform:          platform,
		squareSigKey:      os.Getenv("SQUARE_WEBHOOK_SIGNATURE_KEY"),
		squareWebhookURL:  os.Getenv("SQUARE_WEBHOOK_URL"),
		squareAccessToken: os.Getenv("SQUARE_ACCESS_TOKEN"),
	}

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
		// Public Auth Routes
		r.Post("/login", apicfg.handlerLogin)

		// Bootstrap: allow open user creation only in dev mode; require admin JWT in prod
		if platform == "dev" {
			r.Post("/users", apicfg.handlerCreateUser)
		} else {
			r.With(apicfg.middlewareRequireAuth).Post("/users", apicfg.handlerCreateUser)
		}

		// WordPress-Readable Routes (accepts X-API-Key OR Admin Bearer JWT)
		r.Group(func(r chi.Router) {
			r.Use(apicfg.middlewareWPOrAuth)
			r.Get("/contributors/active", apicfg.handlerListActiveContributors)
			r.Get("/events", apicfg.handlerListEvents)
		})

		// Admin-Only Routes (requires valid Admin Bearer JWT)
		r.Group(func(r chi.Router) {
			r.Use(apicfg.middlewareRequireAuth)

			// Contributors
			r.Post("/contributors", apicfg.handlerCreateContributor)
			r.Get("/contributors", apicfg.handlerListAllContributors)
			r.Get("/contributors/{id}", apicfg.handlerGetContributor)
			r.Put("/contributors/{id}", apicfg.handlerUpdateContributor)
			r.Delete("/contributors/{id}", apicfg.handlerDeleteContributor)

			// Events & Tickets
			r.Post("/events", apicfg.handlerCreateEvent)
			r.Get("/events/{eventID}", apicfg.handlerGetEvent)
			r.Put("/events/{eventID}", apicfg.handlerUpdateEvent)
			r.Delete("/events/{eventID}", apicfg.handlerDeleteEvent)

			r.Post("/events/{eventID}/tickets", apicfg.handlerUpsertEventTicket)
			r.Get("/events/{eventID}/roster", apicfg.handlerListEventRoster)
			r.Post("/events/{eventID}/checkin/{contributorID}", apicfg.handlerCheckInContributor)
			r.Get("/events/{eventID}/stats", apicfg.handlerGetEventStats)

			// Banlist
			r.Post("/banlist", apicfg.handlerCreateBan)
			r.Get("/banlist", apicfg.handlerListActiveBans)
			r.Put("/banlist/{id}", apicfg.handlerUpdateBan)
			r.Delete("/banlist/{id}", apicfg.handlerDeleteBan)

			// Statuses
			r.Post("/statuses", apicfg.handlerCreateStatus)
			r.Get("/statuses", apicfg.handlerListStatuses)
		})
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
			apicfg.db.WipeProcessedWebhooksTable(r.Context())
			w.Write([]byte("CAPEX API reset"))
		}

	})

	r.Post("/webhooks/square", apicfg.handlerSquareWebhook)

	http.ListenAndServe(":8080", r)

}
