package api

import (
	"database/sql"
	"net/http"

	"github.com/devshare/backend/internal/tunnel"
	"github.com/gorilla/mux"
)

type Router struct {
	db            *sql.DB
	tunnelManager *tunnel.Manager
	router        *mux.Router
}

func NewRouter(db *sql.DB, tm *tunnel.Manager) http.Handler {
	r := &Router{
		db:            db,
		tunnelManager: tm,
		router:        mux.NewRouter(),
	}

	r.setupRoutes()
	return r.router
}

func (r *Router) setupRoutes() {
	api := r.router.PathPrefix("/api").Subrouter()

	// Auth routes
	api.HandleFunc("/auth/register", r.Register).Methods("POST")
	api.HandleFunc("/auth/login", r.Login).Methods("POST")
	api.HandleFunc("/auth/me", r.AuthMiddleware(r.GetCurrentUser)).Methods("GET")

	// Project routes
	api.HandleFunc("/projects", r.AuthMiddleware(r.CreateProject)).Methods("POST")
	api.HandleFunc("/projects", r.AuthMiddleware(r.GetProjects)).Methods("GET")
	api.HandleFunc("/projects/{id}", r.AuthMiddleware(r.GetProject)).Methods("GET")
	api.HandleFunc("/projects/{id}", r.AuthMiddleware(r.UpdateProject)).Methods("PUT")
	api.HandleFunc("/projects/{id}", r.AuthMiddleware(r.DeleteProject)).Methods("DELETE")

	// Route management
	api.HandleFunc("/projects/{id}/routes", r.AuthMiddleware(r.CreateRoute)).Methods("POST")
	api.HandleFunc("/projects/{id}/routes", r.AuthMiddleware(r.GetRoutes)).Methods("GET")
	api.HandleFunc("/routes/{id}", r.AuthMiddleware(r.DeleteRoute)).Methods("DELETE")

	// API Key management
	api.HandleFunc("/api-keys", r.AuthMiddleware(r.CreateAPIKey)).Methods("POST")
	api.HandleFunc("/api-keys", r.AuthMiddleware(r.GetAPIKeys)).Methods("GET")
	api.HandleFunc("/api-keys/{id}", r.AuthMiddleware(r.DeleteAPIKey)).Methods("DELETE")

	// Tunnel management
	api.HandleFunc("/tunnels/connect", r.HandleTunnelConnect).Methods("GET")
	api.HandleFunc("/tunnels/active", r.AuthMiddleware(r.GetActiveTunnels)).Methods("GET")

	// Health check
	api.HandleFunc("/health", r.HealthCheck).Methods("GET")
}
