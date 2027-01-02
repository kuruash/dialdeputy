package voice

import (
	"context"
	"crypto/hmac"
	"crypto/sha1"
	"encoding/base64"
	"encoding/xml"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
)

const relayPath = "/twilio/relay"
const finalPrompt = `{"type":"prompt","voicePrompt":"synthetic","last":true}`

func setupMessage(digit string) string {
	suffix := strings.Repeat(digit, 32)
	return `{"type":"setup","accountSid":"` + webhookConfig().TwilioAccountSID + `","sessionId":"VX` + suffix + `","callSid":"CA` + suffix + `","direction":"inbound"}`
}

func relaySignature(target string) string {
	mac := hmac.New(sha1.New, []byte(webhookConfig().TwilioAuthToken))
	mac.Write([]byte(target))
	return base64.StdEncoding.EncodeToString(mac.Sum(nil))
}

func localRelay(t *testing.T) (context.Context, *Relay, string) {
	t.Helper()
	return localRelayWithResponder(t, FixedResponder{})
}

func localRelayWithResponder(t *testing.T, responder Responder) (context.Context, *Relay, string) {
	t.Helper()
	cfg := webhookConfig()
	relay := NewRelay(cfg, responder)
	mux := http.NewServeMux()
	mux.Handle(voicePath, NewVoiceWebhook(cfg))
	mux.Handle(relayPath, relay)
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := relay.Shutdown(ctx); err != nil {
			t.Error(err)
		}
	})
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	t.Cleanup(cancel)
	return ctx, relay, server.URL
}

func dialLocal(t *testing.T, ctx context.Context, local, path, signed string, want int) *websocket.Conn {
	t.Helper()
	headers := http.Header{}
	headers.Set("X-Forwarded-Host", "spoof.example.com")
	headers.Set("X-Forwarded-Proto", "http")
	if signed != "" {
		headers.Set("X-Twilio-Signature", relaySignature(signed))
	}
	c, res, err := websocket.Dial(ctx, "ws"+strings.TrimPrefix(local, "http")+path, &websocket.DialOptions{HTTPHeader: headers})
	if c != nil {
		t.Cleanup(func() { _ = c.CloseNow() })
	}
	if res == nil || res.StatusCode != want || (err == nil) != (want == 101) {
		t.Fatalf("unexpected handshake, expected HTTP %d", want)
	}
	return c
}

func connect(t *testing.T, ctx context.Context, local string) *websocket.Conn {
	t.Helper()
	return dialLocal(t, ctx, local, relayPath, "https://"+publicHost+relayPath, 101)
}

func send(t *testing.T, ctx context.Context, c *websocket.Conn, msg string) {
	t.Helper()
	if err := c.Write(ctx, websocket.MessageText, []byte(msg)); err != nil {
		t.Fatal("write failed")
	}
}

func reply(t *testing.T, ctx context.Context, c *websocket.Conn) {
	t.Helper()
	var got map[string]any
	if err := wsjson.Read(ctx, c, &got); err != nil || len(got) != 3 || got["type"] != "text" || got["token"] != "I heard you." || got["last"] != true {
		t.Fatal("expected one final fixed response")
	}
}

func expectClose(t *testing.T, ctx context.Context, c *websocket.Conn, want websocket.StatusCode) {
	t.Helper()
	_, _, err := c.Read(ctx)
	if got := websocket.CloseStatus(err); got != want {
		t.Fatalf("close status %d, expected %d", got, want)
	}
}

func TestRelayAuthentication(t *testing.T) {
	ctx, _, local := localRelay(t)
	for _, target := range []string{"", "https://spoof.example.com" + relayPath, "https://" + publicHost + voicePath, "https://" + publicHost + relayPath + "?altered=1"} {
		dialLocal(t, ctx, local, relayPath, target, 403)
	}
	path := relayPath + "?b=%2B&a=1"
	dialLocal(t, ctx, local, path, "https://"+publicHost+path, 101)
	res, err := http.Post(local+relayPath, formType, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != 405 || res.Header.Get("Allow") != "GET" {
		t.Fatal("expected GET only")
	}
}

func TestSignedVoiceToRelay(t *testing.T) {
	ctx, _, local := localRelay(t)
	req, err := http.NewRequestWithContext(ctx, "POST", local+voicePath, strings.NewReader(formBody))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", formType)
	req.Header.Set("X-Twilio-Signature", signFixture(webhookConfig().TwilioAuthToken, "https://"+publicHost+voicePath))
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	var response voiceResponse
	if res.StatusCode != 200 || xml.NewDecoder(res.Body).Decode(&response) != nil {
		t.Fatal("expected TwiML")
	}
	target, err := url.Parse(response.Relay.URL)
	if err != nil || target.String() != "wss://"+publicHost+relayPath {
		t.Fatal("incorrect relay URL")
	}
	c := dialLocal(t, ctx, local, target.RequestURI(), target.String(), 101)
	send(t, ctx, c, setupMessage("1"))
	for range 2 {
		send(t, ctx, c, finalPrompt)
		reply(t, ctx, c)
	}
	send(t, ctx, c, `{"type":"interrupt"}`)
	send(t, ctx, c, `{"type":"error","description":"synthetic"}`)
	send(t, ctx, c, finalPrompt)
	reply(t, ctx, c)
	send(t, ctx, c, `{"type":"prompt","voicePrompt":"synthetic","last":false}`)
	send(t, ctx, c, `{"type":"prompt","voicePrompt":" ","last":true}`)
	// An invalid frame is a barrier: no partial or blank prompt may reply first.
	send(t, ctx, c, "{")
	expectClose(t, ctx, c, websocket.StatusInvalidFramePayloadData)
}

func TestRelayInvalidEvents(t *testing.T) {
	for _, tc := range []struct {
		name  string
		setup bool
		msg   string
		code  websocket.StatusCode
	}{
		{"before setup", false, finalPrompt, 1008},
		{"missing IDs", false, `{"type":"setup"}`, 1008},
		{"wrong account", false, strings.Replace(setupMessage("1"), "AC", "AB", 1), 1008},
		{"duplicate setup", true, setupMessage("1"), 1008},
		{"wrong session", true, `{"type":"interrupt","sessionId":"other"}`, 1008},
		{"invalid JSON", true, "{", 1007},
		{"invalid field", true, `{"type":"prompt","last":"yes"}`, 1007},
		{"too large", true, strings.Repeat("x", 65537), 1009},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, _, local := localRelay(t)
			c := connect(t, ctx, local)
			if tc.setup {
				send(t, ctx, c, setupMessage("1"))
			}
			send(t, ctx, c, tc.msg)
			expectClose(t, ctx, c, tc.code)
		})
	}
}

func TestRelayIndependentSessions(t *testing.T) {
	ctx, r, local := localRelay(t)
	a, b := connect(t, ctx, local), connect(t, ctx, local)
	send(t, ctx, a, setupMessage("1"))
	send(t, ctx, b, setupMessage("2"))
	send(t, ctx, a, finalPrompt)
	send(t, ctx, b, finalPrompt)
	reply(t, ctx, a)
	reply(t, ctx, b)
	duplicate := connect(t, ctx, local)
	send(t, ctx, duplicate, setupMessage("1"))
	expectClose(t, ctx, duplicate, 1008)
	send(t, ctx, a, `{"type":"interrupt"}`)
	if err := a.CloseNow(); err != nil {
		t.Fatal(err)
	}
	for {
		r.mu.Lock()
		active := len(r.active)
		r.mu.Unlock()
		if active == 2 {
			break
		}
		select {
		case <-ctx.Done():
			t.Fatal("disconnected call still registered")
		case <-time.After(time.Millisecond):
		}
	}
	send(t, ctx, b, finalPrompt)
	reply(t, ctx, b)
	done := make(chan error, 1)
	go func() { done <- r.Shutdown(ctx) }()
	expectClose(t, ctx, b, websocket.StatusGoingAway)
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	dialLocal(t, ctx, local, relayPath, "https://"+publicHost+relayPath, 503)
}

// Hold the writer until both turns are queued, so interruption coverage
// does not depend on winning a scheduling race against a localhost write.
func TestRelayInterruptDropsQueuedReply(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	release := make(chan struct{})
	close(release)
	queued := make(chan uint64, 2)
	stream := fakeStream{"old", release, []string{" stale", " final"}}
	r := NewRelay(webhookConfig(), testResponder(func(ctx context.Context, id uint64, text string, emit func(string, bool) error) error {
		var err error
		if id == 1 {
			err = stream.Respond(ctx, id, text, emit)
		} else {
			err = emit("fresh", true)
		}
		if err == nil {
			queued <- id
		}
		return err
	}))
	s := newRelaySession()
	start := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		c, err := websocket.Accept(w, req, nil)
		if err != nil {
			return
		}
		defer c.CloseNow()
		done := make(chan struct{})
		go func() {
			defer close(done)
			select {
			case <-ctx.Done():
				return
			case <-start:
			}
			s.write(ctx, c, r.stopping)
		}()
		go s.respond(ctx, r.responder)
		r.read(ctx, c, s)
		cancel()
		<-done
	}))
	defer server.Close()
	c := connect(t, ctx, server.URL)
	defer c.CloseNow()
	send(t, ctx, c, setupMessage("1"))
	send(t, ctx, c, finalPrompt)
	waitQueued := func(want uint64) {
		t.Helper()
		select {
		case id := <-queued:
			if id != want {
				t.Fatal("unexpected queued turn")
			}
		case <-ctx.Done():
			t.Fatal("timed out waiting for queued reply")
		}
	}
	waitQueued(1)
	send(t, ctx, c, interruptEvent)
	send(t, ctx, c, finalPrompt)
	waitQueued(2)
	if len(s.pending) != 4 {
		t.Fatal("expected three stale fragments and one fresh reply")
	}
	close(start)
	expectFragment(t, ctx, c, "fresh", true)
	close(r.stopping)
	expectClose(t, ctx, c, websocket.StatusGoingAway)
}
