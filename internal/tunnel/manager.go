package tunnel

import (
	"bytes"
	"fmt"
	"io"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"
)

type Manager struct {
	tunnels   map[string]*Tunnel
	mu        sync.RWMutex
	Upgrader  websocket.Upgrader
	broadcast chan Message
}

type Tunnel struct {
	ID         string
	ProjectID  int
	Subdomain  string
	Connection *websocket.Conn
	Routes     map[string]int // path -> local port mapping
	LastPing   time.Time
	Connected  time.Time
	mu         sync.RWMutex
	Responses  map[string]chan Message // requestID -> response channel
	ResponseMu sync.RWMutex
}

type Message struct {
	Type      string      `json:"type"`
	RequestID string      `json:"request_id,omitempty"`
	Path      string      `json:"path,omitempty"`
	Method    string      `json:"method,omitempty"`
	Headers   http.Header `json:"headers,omitempty"`
	Body      []byte      `json:"body,omitempty"`
	Status    int         `json:"status,omitempty"`
	Error     string      `json:"error,omitempty"`
}

func NewManager() *Manager {
	return &Manager{
		tunnels: make(map[string]*Tunnel),
		Upgrader: websocket.Upgrader{
			CheckOrigin: func(r *http.Request) bool {
				return true // Allow all origins for now
			},
		},
		broadcast: make(chan Message, 100),
	}
}

func (m *Manager) Run() {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			m.cleanupInactiveTunnels()
		}
	}
}

func (m *Manager) RegisterTunnel(projectID int, subdomain string, routes map[string]int, conn *websocket.Conn) *Tunnel {
	m.mu.Lock()
	defer m.mu.Unlock()

	tunnelID := uuid.New().String()
	tunnel := &Tunnel{
		ID:         tunnelID,
		ProjectID:  projectID,
		Subdomain:  subdomain,
		Connection: conn,
		Routes:     routes,
		LastPing:   time.Now(),
		Connected:  time.Now(),
		Responses:  make(map[string]chan Message),
	}

	m.tunnels[subdomain] = tunnel
	log.Printf("Tunnel registered: %s for subdomain: %s", tunnelID, subdomain)
	return tunnel
}

func (m *Manager) GetTunnel(subdomain string) (*Tunnel, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	tunnel, exists := m.tunnels[subdomain]
	return tunnel, exists
}

func (m *Manager) RemoveTunnel(subdomain string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if tunnel, exists := m.tunnels[subdomain]; exists {
		tunnel.Connection.Close()
		delete(m.tunnels, subdomain)
		log.Printf("Tunnel removed: %s", subdomain)
	}
}

func (m *Manager) cleanupInactiveTunnels() {
	m.mu.Lock()
	defer m.mu.Unlock()

	for subdomain, tunnel := range m.tunnels {
		if time.Since(tunnel.LastPing) > 60*time.Second {
			tunnel.Connection.Close()
			delete(m.tunnels, subdomain)
			log.Printf("Cleaned up inactive tunnel: %s", subdomain)
		}
	}
}

func (t *Tunnel) ForwardRequest(req *http.Request) (*http.Response, error) {
	requestID := uuid.New().String()

	// Read request body
	var body []byte
	if req.Body != nil {
		body, _ = io.ReadAll(req.Body)
		req.Body.Close()
	}

	// Create response channel
	respChan := make(chan Message, 1)
	t.ResponseMu.Lock()
	t.Responses[requestID] = respChan
	t.ResponseMu.Unlock()

	defer func() {
		t.ResponseMu.Lock()
		delete(t.Responses, requestID)
		t.ResponseMu.Unlock()
	}()

	// Send request to CLI client
	msg := Message{
		Type:      "request",
		RequestID: requestID,
		Path:      req.URL.Path,
		Method:    req.Method,
		Headers:   req.Header,
		Body:      body,
	}

	t.mu.Lock()
	err := t.Connection.WriteJSON(msg)
	t.mu.Unlock()

	if err != nil {
		return nil, err
	}

	// Wait for response with timeout
	select {
	case response := <-respChan:
		t.LastPing = time.Now()

		// Check if we got an error response
		if response.Error != "" {
			log.Printf("Tunnel forwarding error: %s", response.Error)
			return &http.Response{
				StatusCode: http.StatusBadGateway,
				Header:     make(http.Header),
				Body:       io.NopCloser(bytes.NewReader([]byte(response.Error))),
			}, nil
		}

		// Default to 502 if status is invalid
		statusCode := response.Status
		if statusCode == 0 {
			statusCode = http.StatusBadGateway
		}

		// Convert to http.Response
		httpResp := &http.Response{
			StatusCode: statusCode,
			Header:     response.Headers,
			Body:       io.NopCloser(bytes.NewReader(response.Body)),
		}

		return httpResp, nil
	case <-time.After(30 * time.Second):
		return nil, fmt.Errorf("request timeout")
	}
}

func (m *Manager) GetActiveTunnels() []string {
	m.mu.RLock()
	defer m.mu.RUnlock()

	var subdomains []string
	for subdomain := range m.tunnels {
		subdomains = append(subdomains, subdomain)
	}
	log.Printf("GetActiveTunnels called: %d tunnels (%v)", len(subdomains), subdomains)
	return subdomains
}
