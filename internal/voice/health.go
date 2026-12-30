// Package voice provides HTTP handlers for the voice gateway.
package voice

import (
	"io"
	"log/slog"
	"net/http"
)

// Ready reports whether the gateway can serve HTTP requests.
func Ready(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if _, err := io.WriteString(w, `{"status":"ready"}`); err != nil {
		slog.Error("write readiness response", "error", err)
	}
}
