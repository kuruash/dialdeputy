package config

import (
	"os"
	"strings"
	"testing"
)

func TestDefaultPort(t *testing.T) {
	t.Setenv("PORT", "") // Restore the original environment after the test.
	if err := os.Unsetenv("PORT"); err != nil {
		t.Fatal(err)
	}
	if port, err := portFromEnv(); err != nil || port != 8080 {
		t.Fatalf("got (%d, %v), want (8080, nil)", port, err)
	}
}

func TestCustomPort(t *testing.T) {
	for value, want := range map[string]int{"1": 1, "18080": 18080, "65535": 65535} {
		t.Setenv("PORT", value)
		if port, err := portFromEnv(); err != nil || port != want {
			t.Errorf("PORT=%q got (%d, %v), want (%d, nil)", value, port, err, want)
		}
	}
}

func TestInvalidPort(t *testing.T) {
	for _, value := range []string{"", "0", "-1", "65536", "abc", " 8080", "1.5"} {
		t.Setenv("PORT", value)
		if _, err := portFromEnv(); err == nil {
			t.Errorf("expected error for PORT=%q", value)
		}
	}
}

func TestLoadWithoutVoice(t *testing.T) {
	for _, key := range []string{"PORT", "TWILIO_ACCOUNT_SID", "TWILIO_AUTH_TOKEN", "TWILIO_PHONE_NUMBER", "PUBLIC_BASE_URL"} {
		t.Setenv(key, "")
		if err := os.Unsetenv(key); err != nil {
			t.Fatal(err)
		}
	}
	cfg, err := Load()
	if err != nil || cfg != (Config{Port: 8080}) {
		t.Fatal("expected default gateway settings without credentials")
	}
	if cfg.ValidateVoice() == nil {
		t.Fatal("voice requires credentials")
	}
}

func setVoiceEnv(t *testing.T) Config {
	t.Helper()
	cfg := Config{
		Port:              18080,
		TwilioAccountSID:  "AC" + strings.Repeat("aB09", 8),
		TwilioAuthToken:   "synthetic-token",
		TwilioPhoneNumber: "+12025550123",
		PublicBaseURL:     "https://gateway.example.com",
	}
	t.Setenv("PORT", "18080")
	t.Setenv("TWILIO_ACCOUNT_SID", cfg.TwilioAccountSID)
	t.Setenv("TWILIO_AUTH_TOKEN", cfg.TwilioAuthToken)
	t.Setenv("TWILIO_PHONE_NUMBER", cfg.TwilioPhoneNumber)
	t.Setenv("PUBLIC_BASE_URL", cfg.PublicBaseURL)
	return cfg
}

func TestLoadWithVoice(t *testing.T) {
	want := setVoiceEnv(t)
	got, err := Load()
	if err != nil || got != want {
		t.Fatal("expected all gateway settings to load")
	}
}

func TestInvalidVoiceSettings(t *testing.T) {
	for key, invalid := range map[string][]string{
		"TWILIO_ACCOUNT_SID":  {"AC123", "SK" + strings.Repeat("a", 32), "AC" + strings.Repeat("g", 32)},
		"TWILIO_AUTH_TOKEN":   {"   "},
		"TWILIO_PHONE_NUMBER": {"12345", "+01234", "+1", "+12-34", "+" + strings.Repeat("1", 16)},
		"PUBLIC_BASE_URL":     {"http://gateway.example.com", "https:///path", "https://:443", "https://user:private@example.com", "https://example.com/%zz"},
	} {
		t.Run(key, func(t *testing.T) {
			cfg := setVoiceEnv(t)
			check := func() {
				t.Helper()
				got, err := Load()
				if err == nil || !strings.Contains(err.Error(), key) || got != (Config{}) {
					t.Fatalf("expected a %s error and no configuration", key)
				}
				for _, value := range []string{cfg.TwilioAuthToken, cfg.TwilioPhoneNumber, cfg.TwilioAccountSID, os.Getenv(key)} {
					if strings.TrimSpace(value) != "" && strings.Contains(err.Error(), value) {
						t.Fatal("error exposed a configuration value")
					}
				}
			}
			if err := os.Unsetenv(key); err != nil {
				t.Fatal(err)
			}
			check()
			for _, value := range append(invalid, "") {
				t.Setenv(key, value)
				check()
			}
		})
	}
}
