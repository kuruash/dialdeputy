package voice

import (
	"encoding/xml"
	"errors"
	"log/slog"
	"net/http"
	"net/url"

	"github.com/kuruash/dialdeputy/internal/config"
	"github.com/twilio/twilio-go/client"
)

type voiceResponse struct {
	XMLName xml.Name          `xml:"Response"`
	Relay   conversationRelay `xml:"Connect>ConversationRelay"`
}

type conversationRelay struct {
	URL                          string `xml:"url,attr"`
	Greeting                     string `xml:"welcomeGreeting,attr"`
	Interruptible                string `xml:"interruptible,attr"`
	ReportInputDuringAgentSpeech string `xml:"reportInputDuringAgentSpeech,attr"`
}

// NewVoiceWebhook uses the configured public host even behind a TLS proxy.
func NewVoiceWebhook(cfg config.Config) http.HandlerFunc {
	base, err := url.Parse(cfg.PublicBaseURL)
	ready := err == nil && cfg.ValidateVoice() == nil
	validator := client.NewRequestValidator(cfg.TwilioAuthToken)
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.Header().Set("Allow", http.MethodPost)
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		if !ready {
			http.Error(w, "voice unavailable", http.StatusServiceUnavailable)
			return
		}
		signatures := r.Header.Values(client.SignatureHeader)
		if len(signatures) != 1 || signatures[0] == "" {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, 64<<10)
		if err := r.ParseForm(); err != nil || len(r.PostForm) == 0 {
			var tooLarge *http.MaxBytesError
			if errors.As(err, &tooLarge) {
				http.Error(w, "form too large", http.StatusRequestEntityTooLarge)
				return
			}
			http.Error(w, "invalid form", http.StatusBadRequest)
			return
		}
		// The SDK accepts one value per key. Never discard extra values.
		params := make(map[string]string, len(r.PostForm))
		for k, values := range r.PostForm {
			if len(values) != 1 || k == "" {
				http.Error(w, "invalid form", http.StatusBadRequest)
				return
			}
			params[k] = values[0]
		}
		// Render terminates TLS. Only the original path and raw query come from the request.
		if !validator.Validate("https://"+base.Host+r.URL.RequestURI(), params, signatures[0]) {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		response := voiceResponse{Relay: conversationRelay{
			URL:                          "wss://" + base.Host + "/twilio/relay",
			Interruptible:                "speech",
			ReportInputDuringAgentSpeech: "speech",
			Greeting:                     "Welcome to DialDeputy. How can I help you today?",
		}}
		w.Header().Set("Content-Type", "application/xml; charset=utf-8")
		if err := xml.NewEncoder(w).Encode(response); err != nil {
			slog.Error("failed to write voice response")
		}
	}
}
