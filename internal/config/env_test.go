package config

import "testing"

func TestIsDevelopment(t *testing.T) {
	t.Setenv("APP_ENV", "development")
	if !IsDevelopment() {
		t.Fatal()
	}
}

func TestFinePerDayCents_DevDefault(t *testing.T) {
	t.Setenv("APP_ENV", "development")
	t.Setenv("FINE_PER_DAY_CENTS", "")
	v, ok := FinePerDayCents()
	if !ok || v != 500 {
		t.Fatalf("v=%d ok=%v", v, ok)
	}
}

func TestFinePerDayCents_ProductionMissing(t *testing.T) {
	t.Setenv("APP_ENV", "production")
	t.Setenv("FINE_PER_DAY_CENTS", "")
	_, ok := FinePerDayCents()
	if ok {
		t.Fatal("expected not ok")
	}
}