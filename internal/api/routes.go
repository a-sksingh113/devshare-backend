package api

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/devshare/backend/internal/models"
	"github.com/gorilla/mux"
)

func (r *Router) CreateRoute(w http.ResponseWriter, req *http.Request) {
	user := req.Context().Value(userContextKey).(models.User)
	vars := mux.Vars(req)
	projectID, _ := strconv.Atoi(vars["id"])

	var route models.Route
	if err := json.NewDecoder(req.Body).Decode(&route); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	// Verify project ownership
	var ownerID int
	err := r.db.QueryRow("SELECT user_id FROM projects WHERE id = $1", projectID).Scan(&ownerID)
	if err != nil || ownerID != user.ID {
		respondError(w, http.StatusForbidden, "Not authorized")
		return
	}

	err = r.db.QueryRow(
		"INSERT INTO routes (project_id, path, local_port, description) VALUES ($1, $2, $3, $4) RETURNING id, project_id, path, local_port, description, created_at",
		projectID, route.Path, route.LocalPort, route.Description,
	).Scan(&route.ID, &route.ProjectID, &route.Path, &route.LocalPort, &route.Description, &route.CreatedAt)

	if err != nil {
		respondError(w, http.StatusInternalServerError, "Error creating route")
		return
	}

	respondJSON(w, http.StatusCreated, route)
}

func (r *Router) GetRoutes(w http.ResponseWriter, req *http.Request) {
	user := req.Context().Value(userContextKey).(models.User)
	vars := mux.Vars(req)
	projectID, _ := strconv.Atoi(vars["id"])

	// Verify project ownership
	var ownerID int
	err := r.db.QueryRow("SELECT user_id FROM projects WHERE id = $1", projectID).Scan(&ownerID)
	if err != nil || ownerID != user.ID {
		respondError(w, http.StatusForbidden, "Not authorized")
		return
	}

	routes, err := r.getProjectRoutes(projectID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "Error fetching routes")
		return
	}

	respondJSON(w, http.StatusOK, routes)
}

func (r *Router) DeleteRoute(w http.ResponseWriter, req *http.Request) {
	user := req.Context().Value(userContextKey).(models.User)
	vars := mux.Vars(req)
	routeID, _ := strconv.Atoi(vars["id"])

	// Verify ownership through project
	_, err := r.db.Exec(
		"DELETE FROM routes WHERE id = $1 AND project_id IN (SELECT id FROM projects WHERE user_id = $2)",
		routeID, user.ID,
	)

	if err != nil {
		respondError(w, http.StatusInternalServerError, "Error deleting route")
		return
	}

	respondJSON(w, http.StatusOK, map[string]string{"message": "Route deleted"})
}
