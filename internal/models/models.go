package models

import "time"

type User struct {
	ID           int       `json:"id"`
	Email        string    `json:"email"`
	PasswordHash string    `json:"-"`
	Name         string    `json:"name"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type Project struct {
	ID          int       `json:"id"`
	UserID      int       `json:"user_id"`
	Name        string    `json:"name"`
	Subdomain   string    `json:"subdomain"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	Routes      []Route   `json:"routes,omitempty"`
}

type Tunnel struct {
	ID           int        `json:"id"`
	ProjectID    int        `json:"project_id"`
	TunnelID     string     `json:"tunnel_id"`
	Status       string     `json:"status"`
	PublicURL    string     `json:"public_url"`
	ConnectedAt  *time.Time `json:"connected_at"`
	LastActivity *time.Time `json:"last_activity"`
	CreatedAt    time.Time  `json:"created_at"`
}

type Route struct {
	ID          int       `json:"id"`
	ProjectID   int       `json:"project_id"`
	Path        string    `json:"path"`
	LocalPort   int       `json:"local_port"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
}

type APIKey struct {
	ID        int        `json:"id"`
	UserID    int        `json:"user_id"`
	KeyHash   string     `json:"-"`
	Name      string     `json:"name"`
	LastUsed  *time.Time `json:"last_used"`
	CreatedAt time.Time  `json:"created_at"`
}

// Request/Response types
type RegisterRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	Name     string `json:"name"`
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type AuthResponse struct {
	Token string `json:"token"`
	User  User   `json:"user"`
}

type CreateProjectRequest struct {
	Name        string  `json:"name"`
	Subdomain   string  `json:"subdomain"`
	Description string  `json:"description"`
	Routes      []Route `json:"routes"`
}

type TunnelConnectRequest struct {
	ProjectID string `json:"project_id"`
	APIKey    string `json:"api_key"`
}
