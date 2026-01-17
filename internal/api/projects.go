package api

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/devshare/backend/internal/models"
	"github.com/gorilla/mux"
)

func (r *Router) CreateProject(w http.ResponseWriter, req *http.Request) {
	user := req.Context().Value(userContextKey).(models.User)

	var reqData models.CreateProjectRequest
	if err := json.NewDecoder(req.Body).Decode(&reqData); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	// Validate input
	if reqData.Name == "" || reqData.Subdomain == "" {
		respondError(w, http.StatusBadRequest, "Name and subdomain are required")
		return
	}

	// Start transaction
	tx, err := r.db.Begin()
	if err != nil {
		respondError(w, http.StatusInternalServerError, "Error starting transaction")
		return
	}
	defer tx.Rollback()

	// Insert project
	var project models.Project
	err = tx.QueryRow(
		"INSERT INTO projects (user_id, name, subdomain, description) VALUES ($1, $2, $3, $4) RETURNING id, user_id, name, subdomain, description, created_at, updated_at",
		user.ID, reqData.Name, reqData.Subdomain, reqData.Description,
	).Scan(&project.ID, &project.UserID, &project.Name, &project.Subdomain, &project.Description, &project.CreatedAt, &project.UpdatedAt)

	if err != nil {
		respondError(w, http.StatusInternalServerError, "Error creating project")
		return
	}

	// Insert routes
	for _, route := range reqData.Routes {
		_, err := tx.Exec(
			"INSERT INTO routes (project_id, path, local_port, description) VALUES ($1, $2, $3, $4)",
			project.ID, route.Path, route.LocalPort, route.Description,
		)
		if err != nil {
			respondError(w, http.StatusInternalServerError, "Error creating routes")
			return
		}
	}

	if err := tx.Commit(); err != nil {
		respondError(w, http.StatusInternalServerError, "Error committing transaction")
		return
	}

	// Fetch routes
	project.Routes, _ = r.getProjectRoutes(project.ID)

	respondJSON(w, http.StatusCreated, project)
}

func (r *Router) GetProjects(w http.ResponseWriter, req *http.Request) {
	user := req.Context().Value(userContextKey).(models.User)

	rows, err := r.db.Query(
		"SELECT id, user_id, name, subdomain, description, created_at, updated_at FROM projects WHERE user_id = $1 ORDER BY created_at DESC",
		user.ID,
	)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "Error fetching projects")
		return
	}
	defer rows.Close()

	var projects []models.Project
	for rows.Next() {
		var project models.Project
		err := rows.Scan(&project.ID, &project.UserID, &project.Name, &project.Subdomain, &project.Description, &project.CreatedAt, &project.UpdatedAt)
		if err != nil {
			continue
		}
		project.Routes, _ = r.getProjectRoutes(project.ID)
		projects = append(projects, project)
	}

	respondJSON(w, http.StatusOK, projects)
}

func (r *Router) GetProject(w http.ResponseWriter, req *http.Request) {
	user := req.Context().Value(userContextKey).(models.User)
	vars := mux.Vars(req)
	projectID, _ := strconv.Atoi(vars["id"])

	var project models.Project
	err := r.db.QueryRow(
		"SELECT id, user_id, name, subdomain, description, created_at, updated_at FROM projects WHERE id = $1 AND user_id = $2",
		projectID, user.ID,
	).Scan(&project.ID, &project.UserID, &project.Name, &project.Subdomain, &project.Description, &project.CreatedAt, &project.UpdatedAt)

	if err == sql.ErrNoRows {
		respondError(w, http.StatusNotFound, "Project not found")
		return
	} else if err != nil {
		respondError(w, http.StatusInternalServerError, "Error fetching project")
		return
	}

	project.Routes, _ = r.getProjectRoutes(project.ID)
	respondJSON(w, http.StatusOK, project)
}

func (r *Router) UpdateProject(w http.ResponseWriter, req *http.Request) {
	user := req.Context().Value(userContextKey).(models.User)
	vars := mux.Vars(req)
	projectID, _ := strconv.Atoi(vars["id"])

	var reqData models.CreateProjectRequest
	if err := json.NewDecoder(req.Body).Decode(&reqData); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	_, err := r.db.Exec(
		"UPDATE projects SET name = $1, description = $2, updated_at = CURRENT_TIMESTAMP WHERE id = $3 AND user_id = $4",
		reqData.Name, reqData.Description, projectID, user.ID,
	)

	if err != nil {
		respondError(w, http.StatusInternalServerError, "Error updating project")
		return
	}

	r.GetProject(w, req)
}

func (r *Router) DeleteProject(w http.ResponseWriter, req *http.Request) {
	user := req.Context().Value(userContextKey).(models.User)
	vars := mux.Vars(req)
	projectID, _ := strconv.Atoi(vars["id"])

	_, err := r.db.Exec("DELETE FROM projects WHERE id = $1 AND user_id = $2", projectID, user.ID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "Error deleting project")
		return
	}

	respondJSON(w, http.StatusOK, map[string]string{"message": "Project deleted"})
}

func (r *Router) getProjectRoutes(projectID int) ([]models.Route, error) {
	rows, err := r.db.Query(
		"SELECT id, project_id, path, local_port, description, created_at FROM routes WHERE project_id = $1 ORDER BY path",
		projectID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var routes []models.Route
	for rows.Next() {
		var route models.Route
		if err := rows.Scan(&route.ID, &route.ProjectID, &route.Path, &route.LocalPort, &route.Description, &route.CreatedAt); err != nil {
			continue
		}
		routes = append(routes, route)
	}

	return routes, nil
}
