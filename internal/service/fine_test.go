package service

import (
	"testing"
	"time"
)

func TestDaysLate_OnTime(t *testing.T) {
	t.Setenv("APP_ENV", "development")
	d, err := DaysLate("2026-11-28", time.Date(2026, 11, 28, 15, 0, 0, 0, time.UTC))
	if err != nil || d != 0 {
		t.Fatalf("got %d err %v", d, err)
	}
}

func TestDaysLate_OneDay(t *testing.T) {
	t.Setenv("APP_ENV", "development")
	d, err := DaysLate("2026-11-27", time.Date(2026, 11, 28, 0, 0, 0, 0, time.UTC))
	if err != nil || d != 1 {
		t.Fatalf("got %d", d)
	}
}

func TestFineCents_TwoDays(t *testing.T) {
	t.Setenv("APP_ENV", "development")
	t.Setenv("FINE_PER_DAY_CENTS", "500")
	f, err := FineCents("2026-11-25", time.Date(2026, 11, 27, 0, 0, 0, 0, time.UTC))
	if err != nil || f != 1000 {
		t.Fatalf("fine=%d err=%v", f, err)
	}
}