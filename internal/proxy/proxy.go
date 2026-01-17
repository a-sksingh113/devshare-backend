package proxy

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"

	"github.com/devshare/backend/internal/tunnel"
)

type Proxy struct {
	tunnelManager *tunnel.Manager
}

func NewProxy(tm *tunnel.Manager) *Proxy {
	return &Proxy{
		tunnelManager: tm,
	}
}

func (p *Proxy) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// Extract subdomain from Host header
	host := r.Host
	subdomain := p.extractSubdomain(host)

	log.Printf("[Proxy] Request: %s %s, Host: %s, Subdomain: %s", r.Method, r.URL.Path, host, subdomain)

	if subdomain == "" {
		log.Printf("[Proxy] Invalid subdomain")
		http.Error(w, "Invalid subdomain", http.StatusBadRequest)
		return
	}

	// Get tunnel for subdomain
	tunnel, exists := p.tunnelManager.GetTunnel(subdomain)
	if !exists {
		log.Printf("[Proxy] Tunnel not found for subdomain: %s", subdomain)
		http.Error(w, "Tunnel not found or inactive", http.StatusNotFound)
		return
	}

	// Determine which local port to forward to based on path
	localPort := p.getLocalPort(tunnel, r.URL.Path)
	log.Printf("[Proxy] Matched port %d for path: %s", localPort, r.URL.Path)
	if localPort == 0 {
		log.Printf("[Proxy] No route configured for path: %s", r.URL.Path)
		http.Error(w, "No route configured for this path", http.StatusNotFound)
		return
	}

	// Forward request through tunnel
	resp, err := tunnel.ForwardRequest(r)
	if err != nil {
		log.Printf("Error forwarding request: %v", err)
		http.Error(w, "Error forwarding request", http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()

	// Copy response headers
	for key, values := range resp.Header {
		for _, value := range values {
			w.Header().Add(key, value)
		}
	}

	// Write status code
	w.WriteHeader(resp.StatusCode)

	// Copy response body
	io.Copy(w, resp.Body)
}

func (p *Proxy) extractSubdomain(host string) string {
	// Remove port if present
	if idx := strings.Index(host, ":"); idx != -1 {
		host = host[:idx]
	}

	// Extract subdomain
	parts := strings.Split(host, ".")

	// For localhost: subdomain.localhost -> 2 parts
	// For production: subdomain.devshare.dev -> 3+ parts
	if len(parts) >= 2 && parts[len(parts)-1] == "localhost" {
		return parts[0]
	}

	// For production domains (subdomain.devshare.dev)
	if len(parts) >= 3 {
		return parts[0]
	}

	return ""
}

func (p *Proxy) getLocalPort(t *tunnel.Tunnel, path string) int {
	// Match longest path prefix
	var matchedPath string
	var matchedPort int

	for routePath, port := range t.Routes {
		if strings.HasPrefix(path, routePath) {
			if len(routePath) > len(matchedPath) {
				matchedPath = routePath
				matchedPort = port
			}
		}
	}

	return matchedPort
}

// HealthCheck endpoint
func (p *Proxy) HealthCheck(w http.ResponseWriter, r *http.Request) {
	activeTunnels := p.tunnelManager.GetActiveTunnels()
	response := fmt.Sprintf("DevShare Proxy OK - Active tunnels: %d", len(activeTunnels))
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(response))
}
