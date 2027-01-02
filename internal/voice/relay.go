package voice

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
	"github.com/kuruash/dialdeputy/internal/config"
	"github.com/twilio/twilio-go/client"
)

// Relay tracks ownership of active call and session IDs, never their speech.
type Relay struct {
	responder Responder
	host      string
	account   string
	validator client.RequestValidator
	mu        sync.Mutex
	active    map[string]bool
	stopping  chan struct{}
	handlers  sync.WaitGroup
}

func NewRelay(cfg config.Config, responder Responder) *Relay {
	r := &Relay{responder: responder, active: make(map[string]bool), stopping: make(chan struct{})}
	if base, err := url.Parse(cfg.PublicBaseURL); err == nil && cfg.ValidateVoice() == nil {
		r.host = base.Host
		r.account = cfg.TwilioAccountSID
		r.validator = client.NewRequestValidator(cfg.TwilioAuthToken)
	}
	return r
}

func (r *Relay) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	if req.Method != http.MethodGet {
		w.Header().Set("Allow", "GET")
		http.Error(w, "method not allowed", 405)
		return
	}
	if r.host == "" || r.responder == nil {
		http.Error(w, "voice unavailable", 503)
		return
	}
	// Render terminates TLS. Bind both secure URL representations to the
	// configured authority and exact request target, including the raw query.
	target := r.host + req.URL.RequestURI()
	sig := req.Header.Values(client.SignatureHeader)
	if len(sig) != 1 || sig[0] == "" || !(r.validator.Validate("https://"+target, nil, sig[0]) || r.validator.Validate("wss://"+target, nil, sig[0])) {
		http.Error(w, "forbidden", 403)
		return
	}
	// Serialize registration with shutdown, including upgrades still in progress.
	r.mu.Lock()
	select {
	case <-r.stopping:
		r.mu.Unlock()
		http.Error(w, "shutting down", 503)
		return
	default:
		r.handlers.Add(1)
		r.mu.Unlock()
	}
	defer r.handlers.Done()
	conn, err := websocket.Accept(w, req, nil)
	if err != nil {
		return
	}
	defer conn.CloseNow()
	conn.SetReadLimit(64 << 10)
	ctx, cancel := context.WithCancel(req.Context())
	defer cancel()
	s := newRelaySession()
	var workers sync.WaitGroup
	// Only the current turn can emit. A second worker lets it start while
	// a canceled responder unwinds, without spawning unbounded goroutines.
	for range 2 {
		workers.Go(func() {
			defer cancel()
			s.respond(ctx, r.responder)
		})
	}
	workers.Go(func() {
		defer cancel()
		s.write(ctx, conn, r.stopping)
	})
	code := r.read(ctx, conn, s)
	cancel()
	workers.Wait()
	if s.call != "" {
		r.mu.Lock()
		delete(r.active, s.call)
		delete(r.active, s.id)
		r.mu.Unlock()
	}
	if code != 0 {
		_ = conn.Close(code, "invalid relay message")
	}
}

// Shutdown drains upgraded connections, which http.Server.Shutdown skips.
func (r *Relay) Shutdown(ctx context.Context) error {
	r.mu.Lock()
	select {
	case <-r.stopping:
	default:
		close(r.stopping)
	}
	r.mu.Unlock()
	done := make(chan struct{})
	go func() { r.handlers.Wait(); close(done) }()
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// Decode only the fields needed for this fixed-response protocol.
type relayEvent struct {
	Type        string `json:"type"`
	SessionID   string `json:"sessionId"`
	CallSID     string `json:"callSid"`
	AccountSID  string `json:"accountSid"`
	Direction   string `json:"direction"`
	VoicePrompt string `json:"voicePrompt"`
	Last        bool   `json:"last"`
}
type relayText struct {
	Type  string `json:"type"`
	Token string `json:"token"`
	Last  bool   `json:"last"`
}

type relaySession struct {
	call, id   string
	turnID     uint64
	cancelTurn context.CancelFunc
	turns      chan turn
	pending    chan replyPart
}

func newRelaySession() *relaySession {
	return &relaySession{turns: make(chan turn, 1), pending: make(chan replyPart, 8)}
}

type turn struct {
	ctx       context.Context
	id        uint64
	utterance string
}

type replyPart struct {
	ctx     context.Context
	message relayText
}

var (
	callSID   = regexp.MustCompile("^CA[0-9a-fA-F]{32}$")
	sessionID = regexp.MustCompile("^VX[0-9a-fA-F]{32}$")
)

func (r *Relay) setup(s *relaySession, e relayEvent) bool {
	if s.call != "" || !callSID.MatchString(e.CallSID) || !sessionID.MatchString(e.SessionID) || e.AccountSID != r.account || (e.Direction != "" && e.Direction != "inbound") {
		return false
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.active[e.CallSID] || r.active[e.SessionID] {
		return false
	}
	s.call, s.id = e.CallSID, e.SessionID
	r.active[s.call], r.active[s.id] = true, true
	return true
}

// The reader alone owns cancelTurn and turnID. Canceling a turn also
// invalidates its queued fragments, even after Respond has returned.
func (s *relaySession) interrupt() {
	if s.cancelTurn != nil {
		s.cancelTurn()
		s.cancelTurn = nil
	}
}

func (s *relaySession) startTurn(ctx context.Context, utterance string) {
	s.interrupt()
	// Only the newest prompt can still be valid. The reader is the sole
	// sender, so removing a pending turn guarantees room for its replacement.
	select {
	case <-s.turns:
	default:
	}
	s.turnID++
	var turnCtx context.Context
	turnCtx, s.cancelTurn = context.WithCancel(ctx)
	select {
	case s.turns <- turn{ctx: turnCtx, id: s.turnID, utterance: utterance}:
	case <-ctx.Done():
	}
}

func (r *Relay) read(ctx context.Context, c *websocket.Conn, s *relaySession) websocket.StatusCode {
	readCtx, stop := context.WithTimeout(ctx, 10*time.Second)
	defer stop()
	defer s.interrupt()
	for {
		kind, data, err := c.Read(readCtx)
		if err != nil {
			return 0
		}
		if kind != websocket.MessageText {
			return websocket.StatusUnsupportedData
		}
		var e relayEvent
		if !utf8.Valid(data) || json.Unmarshal(data, &e) != nil || e.Type == "" {
			return websocket.StatusInvalidFramePayloadData
		}
		if e.Type == "setup" {
			if !r.setup(s, e) {
				return websocket.StatusPolicyViolation
			}
			readCtx = ctx
			stop()
			continue
		}
		if s.call == "" || (e.CallSID != "" && e.CallSID != s.call) || (e.SessionID != "" && e.SessionID != s.id) || (e.AccountSID != "" && e.AccountSID != r.account) {
			return websocket.StatusPolicyViolation
		}
		switch e.Type {
		case "prompt":
			if !e.Last || strings.TrimSpace(e.VoicePrompt) == "" {
				continue
			}
			s.startTurn(ctx, e.VoicePrompt)
		case "interrupt":
			s.interrupt()
		case "error":
			// Provider rejections can be nonfatal. Never echo or log their descriptions.
			continue
		default:
			// Ignore optional events such as DTMF and future provider extensions.
			continue
		}
	}
}

// A canceled responder may still be returning when the next turn starts.
func (s *relaySession) respond(ctx context.Context, responder Responder) {
	for {
		select {
		case <-ctx.Done():
			return
		case t := <-s.turns:
			if t.ctx.Err() != nil {
				continue
			}
			turnCtx, cancel := context.WithCancel(t.ctx)
			err := responder.Respond(turnCtx, t.id, t.utterance, func(text string, last bool) error {
				if err := turnCtx.Err(); err != nil {
					return err
				}
				// Queued text survives successful completion, but not interruption.
				part := replyPart{ctx: t.ctx, message: relayText{Type: "text", Token: text, Last: last}}
				select {
				case s.pending <- part:
					return nil
				case <-turnCtx.Done():
					return turnCtx.Err()
				}
			})
			cancel()
			if err != nil && t.ctx.Err() == nil {
				// End the session without exposing provider errors.
				return
			}
		}
	}
}

func (s *relaySession) write(ctx context.Context, c *websocket.Conn, stopping <-chan struct{}) {
	for {
		select {
		case <-ctx.Done():
			return
		case <-stopping:
			_ = c.Close(websocket.StatusGoingAway, "gateway shutting down")
			return
		case part := <-s.pending:
			// Interrupts invalidate queued replies. Twilio stops audio already sent.
			if ctx.Err() != nil || part.ctx.Err() != nil {
				continue
			}
			writeCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
			err := wsjson.Write(writeCtx, c, part.message)
			cancel()
			if err != nil {
				return
			}
		}
	}
}
