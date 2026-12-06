package service

import (
	"fmt"
	"time"

	"github.com/william-franco/movie-rentals-go-api/internal/common/config"
)

// DaysLate counts calendar days after due_date when returnDate is later (date-only, UTC).
func DaysLate(dueDate string, returnDate time.Time) (int, error) {
	due, err := time.Parse("2006-01-02", dueDate)
	if err != nil {
		return 0, fmt.Errorf("invalid due_date: %w", err)
	}
	ret := dateOnlyUTC(returnDate)
	due = dateOnlyUTC(due)
	if !ret.After(due) {
		return 0, nil
	}
	days := int(ret.Sub(due).Hours() / 24)
	if days < 1 {
		days = 1
	}
	return days, nil
}

// FineCents computes fine for a return on returnDate.
func FineCents(dueDate string, returnDate time.Time) (int64, error) {
	rate, ok := config.FinePerDayCents()
	if !ok {
		return 0, fmt.Errorf("fine not configured")
	}
	days, err := DaysLate(dueDate, returnDate)
	if err != nil {
		return 0, err
	}
	return int64(days) * rate, nil
}

func dateOnlyUTC(t time.Time) time.Time {
	u := t.UTC()
	return time.Date(u.Year(), u.Month(), u.Day(), 0, 0, 0, 0, time.UTC)
}

// ParseDate parses YYYY-MM-DD or RFC3339 and returns date-only UTC.
func ParseDate(s string) (time.Time, error) {
	s = trimDate(s)
	if t, err := time.Parse("2006-01-02", s); err == nil {
		return dateOnlyUTC(t), nil
	}
	if t, err := time.Parse(time.RFC3339, s); err == nil {
		return dateOnlyUTC(t), nil
	}
	return time.Time{}, fmt.Errorf("invalid date")
}

func trimDate(s string) string {
	if len(s) >= 10 {
		return s[:10]
	}
	return s
}