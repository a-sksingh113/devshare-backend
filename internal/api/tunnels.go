package api

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/devshare/backend/internal/models"
	"github.com/devshare/backend/internal/tunnel"
	"golang.org/x/crypto/bcrypt"
)

func (r *Router) HandleTunnelConnect(w http.ResponseWriter, req *http.Request) {
	// Upgrade to WebSocket
	conn, err := r.tunnelManager.Upgrader.Upgrade(w, req, nil)
	if err != nil {
		log.Printf("WebSocket upgrade failed: %v", err)
		return
	}
	defer conn.Close()

	// Read initial handshake message
	var handshake struct {
		ProjectID int            `json:"project_id"`
		APIKey    string         `json:"api_key"`
		Routes    map[string]int `json:"routes"` // path -> port mapping
	}

	if err := conn.ReadJSON(&handshake); err != nil {
		log.Printf("Failed to read handshake: %v", err)
		return
	}

	// Get project details
	var subdomain string
	var userID int
	err = r.db.QueryRow(`
		SELECT subdomain, user_id
		FROM projects 
		WHERE id = $1
	`, handshake.ProjectID).Scan(&subdomain, &userID)

	if err != nil {
		log.Printf("Project not found: %v", err)
		conn.WriteJSON(map[string]string{"error": "Invalid credentials"})
		return
	}

	// Verify API key against all user's API keys
	rows, err := r.db.Query(`
		SELECT key_hash FROM api_keys WHERE user_id = $1
	`, userID)
	if err != nil {
		log.Printf("Error fetching API keys: %v", err)
		conn.WriteJSON(map[string]string{"error": "Invalid credentials"})
		return
	}
	defer rows.Close()

	validKey := false
	for rows.Next() {
		var keyHash string
		if err := rows.Scan(&keyHash); err != nil {
			continue
		}
		if bcrypt.CompareHashAndPassword([]byte(keyHash), []byte(handshake.APIKey)) == nil {
			validKey = true
			break
		}
	}

	if !validKey {
		log.Printf("Invalid API key for user %d", userID)
		conn.WriteJSON(map[string]string{"error": "Invalid credentials"})
		return
	}

	// Register tunnel
	tun := r.tunnelManager.RegisterTunnel(handshake.ProjectID, subdomain, handshake.Routes, conn)
	defer r.tunnelManager.RemoveTunnel(subdomain)

	// Send success response
	domain := os.Getenv("DOMAIN")
	if domain == "" {
		domain = "devshare.dev"
	}

	// Use http:// for localhost, https:// for production
	protocol := "https://"
	if strings.Contains(domain, "localhost") {
		protocol = "http://"
	}

	publicURL := protocol + subdomain + "." + domain
	conn.WriteJSON(map[string]interface{}{
		"status":     "connected",
		"tunnel_id":  tun.ID,
		"public_url": publicURL,
	})

	log.Printf("Tunnel connected: %s -> %s", subdomain, publicURL)

	// Keep connection alive and handle messages
	for {
		var msg map[string]interface{}
		if err := conn.ReadJSON(&msg); err != nil {
			log.Printf("Connection closed: %v", err)
			break
		}

		// Handle ping/pong
		if msg["type"] == "ping" {
			conn.WriteJSON(map[string]string{"type": "pong"})
			continue
		}

		// Handle responses
		if msg["type"] == "response" {
			// Parse full message
			msgBytes, _ := json.Marshal(msg)
			var response tunnel.Message
			json.Unmarshal(msgBytes, &response)

			// Send to waiting request handler
			tun.ResponseMu.RLock()
			if respChan, ok := tun.Responses[response.RequestID]; ok {
				select {
				case respChan <- response:
				default:
				}
			}
			tun.ResponseMu.RUnlock()
		}
	}
}

func (r *Router) GetActiveTunnels(w http.ResponseWriter, req *http.Request) {
	user := req.Context().Value(userContextKey).(models.User)

	rows, err := r.db.Query(`
		SELECT t.id, t.project_id, t.tunnel_id, t.status, t.public_url, t.connected_at, t.last_activity 
		FROM tunnels t 
		JOIN projects p ON p.id = t.project_id 
		WHERE p.user_id = $1 AND t.status = 'active'
	`, user.ID)

	if err != nil {
		respondError(w, http.StatusInternalServerError, "Error fetching tunnels")
		return
	}
	defer rows.Close()

	var tunnels []models.Tunnel
	for rows.Next() {
		var tunnel models.Tunnel
		if err := rows.Scan(&tunnel.ID, &tunnel.ProjectID, &tunnel.TunnelID, &tunnel.Status,
			&tunnel.PublicURL, &tunnel.ConnectedAt, &tunnel.LastActivity); err != nil {
			continue
		}
		tunnels = append(tunnels, tunnel)
	}

	respondJSON(w, http.StatusOK, tunnels)
}

func (r *Router) HealthCheck(w http.ResponseWriter, req *http.Request) {
	activeTunnels := r.tunnelManager.GetActiveTunnels()
	response := map[string]interface{}{
		"status":         "healthy",
		"active_tunnels": len(activeTunnels),
	}
	respondJSON(w, http.StatusOK, response)
}
