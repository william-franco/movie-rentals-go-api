package ports

import "time"

// TokenIssuer signs JWT access tokens.
type TokenIssuer interface {
	Issue(userID int64, role string, now time.Time) (string, error)
}