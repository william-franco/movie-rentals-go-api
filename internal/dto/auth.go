package dto

// RegisterRequest is the body for POST /auth/register.
type RegisterRequest struct {
	Name     string `json:"name" example:"Ana Silva"`
	Email    string `json:"email" example:"ana@example.com"`
	Password string `json:"password" example:"secret123"`
}

// LoginRequest is the body for POST /auth/login.
type LoginRequest struct {
	Email    string `json:"email" example:"ana@example.com"`
	Password string `json:"password" example:"secret123"`
}

// AuthResponse is returned after register or login.
type AuthResponse struct {
	Token string      `json:"token"`
	User  UserProfile `json:"user"`
}

// UserProfile is public user data.
type UserProfile struct {
	ID        int64  `json:"id" example:"1"`
	Name      string `json:"name" example:"Ana Silva"`
	Email     string `json:"email" example:"ana@example.com"`
	CreatedAt string `json:"created_at" example:"2026-01-01T00:00:00Z"`
}

// ErrorResponse is a generic API error.
type ErrorResponse struct {
	Error string `json:"error" example:"invalid request"`
}

// HealthResponse is the JSON body for GET /health.
type HealthResponse struct {
	Status string `json:"status" example:"ok"`
}