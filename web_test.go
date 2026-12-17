package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealth(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"porta":12840`) ||
		!strings.Contains(rec.Body.String(), `"agente":"ara1284"`) {
		t.Fatal(rec.Body.String())
	}
}

func TestDemoAndSimulate(t *testing.T) {
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/demo", nil))
	if !strings.Contains(rec.Body.String(), "All-hands status") {
		t.Fatal("demo")
	}
	rec = httptest.NewRecorder()
	body := `{"scenarios":[{"name":"X","participants":10,"duration_min":60,"hourly_rate":50,"frequency_month":4,"prep_min":0,"room_cost":0,"value_score":2,"async_replace_pct":90}]}`
	handler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/simulate", strings.NewReader(body)))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"kill"`) {
		t.Fatal(rec.Body.String())
	}
	rec = httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/simulate", strings.NewReader("{bad")))
	if rec.Code != http.StatusBadRequest {
		t.Fatal("bad json should 400")
	}
}
