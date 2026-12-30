package main

import (
	"os"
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
