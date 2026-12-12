package config

import (
	"os"
	"strconv"
	"strings"
)

// IsDevelopment reports whether APP_ENV is development.
func IsDevelopment() bool {
	return strings.EqualFold(strings.TrimSpace(os.Getenv("APP_ENV")), "development")
}

// DBPath returns the SQLite file path.
func DBPath() string {
	if p := strings.TrimSpace(os.Getenv("DB_PATH")); p != "" {
		return p
	}
	return "./data/movie-rentals.db"
}

// JWTSecret returns the signing secret (dev default only in development).
func JWTSecret() string {
	if s := strings.TrimSpace(os.Getenv("JWT_SECRET")); s != "" {
		return s
	}
	if IsDevelopment() {
		return "dev-jwt-secret-change-me"
	}
	return ""
}

// AdminEmail returns bootstrap admin email.
func AdminEmail() string {
	if s := strings.TrimSpace(os.Getenv("ADMIN_EMAIL")); s != "" {
		return s
	}
	if IsDevelopment() {
		return "admin@example.com"
	}
	return ""
}

// AdminPassword returns bootstrap admin password.
func AdminPassword() string {
	if s := os.Getenv("ADMIN_PASSWORD"); s != "" {
		return s
	}
	if IsDevelopment() {
		return "admin123456"
	}
	return ""
}

const defaultFinePerDayCents = 500

// FinePerDayCents returns the fine charged per overdue calendar day.
func FinePerDayCents() (int64, bool) {
	s := strings.TrimSpace(os.Getenv("FINE_PER_DAY_CENTS"))
	if s == "" {
		if IsDevelopment() {
			return defaultFinePerDayCents, true
		}
		return 0, false
	}
	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil || n < 0 {
		if IsDevelopment() {
			return defaultFinePerDayCents, true
		}
		return 0, false
	}
	return n, true
}
