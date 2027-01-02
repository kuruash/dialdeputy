package main

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/kuruash/dialdeputy/internal/config"
	"github.com/kuruash/dialdeputy/internal/voice"
)

func TestRunRejectsInvalidPort(t *testing.T) {
	t.Setenv("PORT", "0")
	if err := run(); err == nil || !strings.Contains(err.Error(), "PORT") {
		t.Fatal("expected a PORT error before starting the server")
	}
}

func TestRoutesWithoutVoiceConfig(t *testing.T) {
	cfg := config.Config{}
	handler := routes(cfg, voice.NewRelay(cfg, voice.FixedResponder{}))
	for _, tc := range []struct {
		method, path string
		want         int
	}{
		{"GET", "/health/ready", 200},
		{"POST", "/twilio/voice", 503},
		{"GET", "/twilio/voice", 405},
		{"GET", "/twilio/relay", 503},
	} {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(tc.method, tc.path, nil))
		if rec.Code != tc.want {
			t.Errorf("%s %s: got %d, want %d", tc.method, tc.path, rec.Code, tc.want)
		}
	}
}
