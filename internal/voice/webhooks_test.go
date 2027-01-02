package voice

import (
	"crypto/hmac"
	"crypto/sha1"
	"encoding/base64"
	"encoding/xml"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/kuruash/dialdeputy/internal/config"
)

const (
	publicHost = "gateway.example.com"
	voicePath  = "/twilio/voice"
	formType   = "application/x-www-form-urlencoded"
	formBody   = "Extra=a%2Bb+c&CallSid=synthetic&Empty="
)

func webhookConfig() config.Config {
	return config.Config{
		TwilioAccountSID:  "AC" + strings.Repeat("a", 32),
		TwilioAuthToken:   "synthetic-token",
		TwilioPhoneNumber: "+12025550123",
		PublicBaseURL:     "https://" + publicHost + "/",
	}
}

// Sign the fixture independently, using its decoded fields in name order.
func signFixture(token, target string) string {
	mac := hmac.New(sha1.New, []byte(token))
	mac.Write([]byte(target + "CallSidsyntheticEmptyExtraa+b c"))
	return base64.StdEncoding.EncodeToString(mac.Sum(nil))
}

func TestVoiceWebhook(t *testing.T) {
	cfg := webhookConfig()
	handler := NewVoiceWebhook(cfg)
	for _, query := range []string{"", "?z=%2B&CallSid=query%20value"} {
		req := httptest.NewRequest("POST", "http://internal.local:8080"+voicePath+query, strings.NewReader(formBody))
		req.Header.Set("Content-Type", formType+"; charset=utf-8")
		req.Header.Set("X-Forwarded-Host", "ignored.example.com")
		req.Header.Set("X-Forwarded-Proto", "http")
		req.Header.Set("X-Twilio-Signature", signFixture(cfg.TwilioAuthToken, "https://"+publicHost+voicePath+query))
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != 200 || rec.Header().Get("Content-Type") != "application/xml; charset=utf-8" {
			t.Fatalf("expected HTTP 200 XML, got %d", rec.Code)
		}
		var response struct {
			XMLName xml.Name `xml:"Response"`
			Relay   struct {
				URL                          string `xml:"url,attr"`
				Greeting                     string `xml:"welcomeGreeting,attr"`
				Interruptible                string `xml:"interruptible,attr"`
				ReportInputDuringAgentSpeech string `xml:"reportInputDuringAgentSpeech,attr"`
			} `xml:"Connect>ConversationRelay"`
		}
		if err := xml.Unmarshal(rec.Body.Bytes(), &response); err != nil {
			t.Fatal(err)
		}
		if response.Relay.Interruptible != "speech" || response.Relay.ReportInputDuringAgentSpeech != "speech" {
			t.Fatal("expected speech interruption and speech reporting during playback")
		}
		if response.Relay.URL != "wss://gateway.example.com/twilio/relay" || strings.TrimSpace(response.Relay.Greeting) == "" {
			t.Fatal("invalid relay URL or missing greeting")
		}
	}
}

func TestVoiceWebhookRejectsRequests(t *testing.T) {
	cfg := webhookConfig()
	handler := NewVoiceWebhook(cfg)
	sig := signFixture(cfg.TwilioAuthToken, "https://"+publicHost+voicePath)
	spoof := signFixture(cfg.TwilioAuthToken, "https://ignored.example.com"+voicePath)
	for _, tc := range []struct {
		name, method, query, body, contentType, signature string
		status                                            int
	}{
		{"missing", "POST", "", formBody, formType, "", 403},
		{"invalid", "POST", "", formBody, formType, "invalid", 403},
		{"spoofed host", "POST", "", formBody, formType, spoof, 403},
		{"changed query", "POST", "?extra=1", formBody, formType, sig, 403},
		{"changed body", "POST", "", formBody + "&New=value", formType, sig, 403},
		{"bad escape", "POST", "", "CallSid=%zz", formType, sig, 400},
		{"duplicate", "POST", "", formBody + "&Extra=other", formType, sig, 400},
		{"empty", "POST", "", "", formType, sig, 400},
		{"wrong encoding", "POST", "", formBody, "application/json", sig, 400},
		{"oversize", "POST", "", "Extra=" + strings.Repeat("x", 65536), formType, sig, 413},
		{"unsupported", "GET", "", "", "", "", 405},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, voicePath+tc.query, strings.NewReader(tc.body))
			req.Host = "ignored.example.com"
			req.Header.Set("X-Forwarded-Host", req.Host)
			req.Header.Set("Content-Type", tc.contentType)
			if tc.signature != "" {
				req.Header.Set("X-Twilio-Signature", tc.signature)
			}
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)
			if rec.Code != tc.status || strings.Contains(rec.Body.String(), "ConversationRelay") {
				t.Fatalf("got %d, expected %d without TwiML", rec.Code, tc.status)
			}
			if rec.Code == http.StatusMethodNotAllowed && rec.Header().Get("Allow") != "POST" {
				t.Error("missing Allow: POST")
			}
		})
	}
}
