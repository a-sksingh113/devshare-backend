package api

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/devshare/backend/internal/models"
	"github.com/gorilla/mux"
	"golang.org/x/crypto/bcrypt"
)

func (r *Router) CreateAPIKey(w http.ResponseWriter, req *http.Request) {
	user := req.Context().Value(userContextKey).(models.User)

	var reqData struct {
		Name string `json:"name"`
	}
	if err := json.NewDecoder(req.Body).Decode(&reqData); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	// Generate random API key
	keyBytes := make([]byte, 32)
	if _, err := rand.Read(keyBytes); err != nil {
		respondError(w, http.StatusInternalServerError, "Error generating API key")
		return
	}
	apiKey := base64.URLEncoding.EncodeToString(keyBytes)

	// Hash the API key
	hashedKey, err := bcrypt.GenerateFromPassword([]byte(apiKey), bcrypt.DefaultCost)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "Error hashing API key")
		return
	}

	// Insert into database
	var keyData models.APIKey
	err = r.db.QueryRow(
		"INSERT INTO api_keys (user_id, key_hash, name) VALUES ($1, $2, $3) RETURNING id, user_id, name, created_at",
		user.ID, string(hashedKey), reqData.Name,
	).Scan(&keyData.ID, &keyData.UserID, &keyData.Name, &keyData.CreatedAt)

	if err != nil {
		respondError(w, http.StatusInternalServerError, "Error creating API key")
		return
	}

	// Return the plain API key (only time it's visible)
	respondJSON(w, http.StatusCreated, map[string]interface{}{
		"id":      keyData.ID,
		"name":    keyData.Name,
		"api_key": apiKey,
		"message": "Save this API key, it won't be shown again",
	})
}

func (r *Router) GetAPIKeys(w http.ResponseWriter, req *http.Request) {
	user := req.Context().Value(userContextKey).(models.User)

	rows, err := r.db.Query(
		"SELECT id, user_id, name, last_used, created_at FROM api_keys WHERE user_id = $1 ORDER BY created_at DESC",
		user.ID,
	)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "Error fetching API keys")
		return
	}
	defer rows.Close()

	var keys []models.APIKey
	for rows.Next() {
		var key models.APIKey
		if err := rows.Scan(&key.ID, &key.UserID, &key.Name, &key.LastUsed, &key.CreatedAt); err != nil {
			continue
		}
		keys = append(keys, key)
	}

	respondJSON(w, http.StatusOK, keys)
}

func (r *Router) DeleteAPIKey(w http.ResponseWriter, req *http.Request) {
	user := req.Context().Value(userContextKey).(models.User)
	vars := mux.Vars(req)
	keyID, _ := strconv.Atoi(vars["id"])

	_, err := r.db.Exec("DELETE FROM api_keys WHERE id = $1 AND user_id = $2", keyID, user.ID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "Error deleting API key")
		return
	}

	respondJSON(w, http.StatusOK, map[string]string{"message": "API key deleted"})
}
