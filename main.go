package main

import (
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/devshare/backend/internal/api"
	"github.com/devshare/backend/internal/database"
	"github.com/devshare/backend/internal/proxy"
	"github.com/devshare/backend/internal/tunnel"
	"github.com/joho/godotenv"
	"github.com/rs/cors"
)

func main() {
	// Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using system environment variables")
	}

	// Initialize database
	db, err := database.NewDB()
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	// Run migrations
	if err := database.RunMigrations(db); err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}

	// Initialize tunnel manager
	tunnelManager := tunnel.NewManager()
	go tunnelManager.Run()

	// Initialize reverse proxy
	reverseProxy := proxy.NewProxy(tunnelManager)

	// Initialize API router
	apiRouter := api.NewRouter(db, tunnelManager)

	// Setup CORS
	c := cors.New(cors.Options{
		AllowedOrigins:   []string{"http://localhost:3000", "http://localhost:3001"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Content-Type", "Authorization"},
		AllowCredentials: true,
	})

	// Main router - smart routing based on subdomain
	mux := http.NewServeMux()

	// Serve static files (install script and downloads)
	mux.HandleFunc("/install.ps1", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		http.ServeFile(w, r, "./public/install.ps1")
	})
	mux.Handle("/downloads/", http.StripPrefix("/downloads/", http.FileServer(http.Dir("./downloads"))))

	// Wrap with subdomain-aware handler
	smartHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Always serve installer/downloads directly (never via tunnel), even on subdomains.
		// This avoids users hitting TUNNEL_NOT_FOUND when they click download links.
		if r.URL.Path == "/install.ps1" {
			w.Header().Set("Content-Type", "text/plain; charset=utf-8")
			http.ServeFile(w, r, "./public/install.ps1")
			return
		}
		if strings.HasPrefix(r.URL.Path, "/downloads/") {
			http.StripPrefix("/downloads/", http.FileServer(http.Dir("./downloads"))).ServeHTTP(w, r)
			return
		}

		// Check if this is a subdomain request (e.g., new.localhost:8080)
		host := r.Host
		if idx := strings.Index(host, ":"); idx != -1 {
			host = host[:idx]
		}

		parts := strings.Split(host, ".")
		hasSubdomain := false

		// Check if it's a subdomain request
		if len(parts) >= 2 && parts[len(parts)-1] == "localhost" {
			// For localhost: any parts > 1 means subdomain (e.g., new.localhost)
			hasSubdomain = len(parts) > 1 && parts[0] != "localhost"
		} else if len(parts) >= 3 {
			// For production: subdomain.devshare.dev (3+ parts)
			hasSubdomain = true
		}

		log.Printf("[Router] Host: %s, Parts: %v, HasSubdomain: %v, Path: %s", host, parts, hasSubdomain, r.URL.Path)

		// If has subdomain, always use proxy (tunnel)
		if hasSubdomain {
			reverseProxy.ServeHTTP(w, r)
			return
		}

		// No subdomain - check if it's an API request
		if strings.HasPrefix(r.URL.Path, "/api/") {
			c.Handler(apiRouter).ServeHTTP(w, r)
		} else {
			reverseProxy.ServeHTTP(w, r)
		}
	})

	mux.Handle("/", smartHandler)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("DevShare server starting on port %s", port)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}
