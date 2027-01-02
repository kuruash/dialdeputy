package voice

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"

	"github.com/coder/websocket/wsjson"
)

func TestFixedResponder(t *testing.T) {
	var fixed FixedResponder
	failed := errors.New("output rejected")
	calls := 0
	emit := func(text string, last bool) error {
		calls++
		if text != "I heard you." || !last {
			t.Error("expected a single final acknowledgement")
		}
		return failed
	}
	if err := fixed.Respond(t.Context(), 1, "synthetic", emit); !errors.Is(err, failed) {
		t.Fatal("expected output failure")
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if err := fixed.Respond(ctx, 2, "synthetic", emit); !errors.Is(err, context.Canceled) {
		t.Fatal("expected cancellation")
	}
	if calls != 1 {
		t.Fatal("unexpected output count")
	}
}

type testResponder func(context.Context, uint64, string, func(string, bool) error) error

func (f testResponder) Respond(ctx context.Context, id uint64, text string, emit func(string, bool) error) error {
	return f(ctx, id, text, emit)
}

func TestRelayResponderInputs(t *testing.T) {
	var calls atomic.Uint64
	responder := testResponder(func(ctx context.Context, id uint64, text string, emit func(string, bool) error) error {
		n := calls.Add(1)
		if id != n || n > 2 || text != "  synthetic, café!\t" {
			t.Error("unexpected turn number or changed utterance")
		}
		return emit("accepted", true)
	})
	ctx, _, local := localRelayWithResponder(t, responder)
	c := connect(t, ctx, local)
	send(t, ctx, c, setupMessage("1"))
	send(t, ctx, c, `{"type":"prompt","last":false,"voicePrompt":"synthetic"}`)
	send(t, ctx, c, `{"type":"prompt","last":true,"voicePrompt":"  \t "}`)
	for range 2 {
		send(t, ctx, c, `{"type":"prompt","last":true,"voicePrompt":"  synthetic, café!\t"}`)
		// Finish each turn here. Overlapping prompts supersede earlier replies.
		var msg relayText
		if wsjson.Read(ctx, c, &msg) != nil || msg != (relayText{Type: "text", Token: "accepted", Last: true}) {
			t.Fatal("expected injected response")
		}
	}
	if calls.Load() != 2 {
		t.Fatal("expected one invocation per final prompt")
	}
}

func TestRelayResponderIsolationAndCancellation(t *testing.T) {
	started := make(chan struct{})
	canceled := make(chan struct{})
	responder := testResponder(func(ctx context.Context, id uint64, text string, emit func(string, bool) error) error {
		switch text {
		case "wait":
			if id != 1 {
				t.Error("expected first turn")
			}
			close(started)
			<-ctx.Done()
			close(canceled)
			return ctx.Err()
		case "other":
			if id != 1 {
				t.Error("second call did not start at turn one")
			}
			return emit("second", true)
		default:
			if id != 2 {
				t.Error("expected next turn after interruption")
			}
			return emit("first", true)
		}
	})
	ctx, _, local := localRelayWithResponder(t, responder)
	a, b := connect(t, ctx, local), connect(t, ctx, local)
	send(t, ctx, a, setupMessage("1"))
	send(t, ctx, b, setupMessage("2"))
	send(t, ctx, a, `{"type":"prompt","last":true,"voicePrompt":"wait"}`)
	select {
	case <-started:
	case <-ctx.Done():
		t.Fatal("responder never started")
	}
	send(t, ctx, b, `{"type":"prompt","last":true,"voicePrompt":"other"}`)
	var msg relayText
	if wsjson.Read(ctx, b, &msg) != nil || msg.Token != "second" {
		t.Fatal("independent call blocked or received wrong response")
	}
	send(t, ctx, a, `{"type":"interrupt"}`)
	select {
	case <-canceled:
	case <-ctx.Done():
		t.Fatal("reader could not interrupt active generation")
	}
	send(t, ctx, a, finalPrompt)
	if wsjson.Read(ctx, a, &msg) != nil || msg.Token != "first" {
		t.Fatal("interrupted call failed to resume")
	}
}

func TestRelayShutdownCancelsResponder(t *testing.T) {
	started := make(chan struct{})
	stopped := make(chan struct{})
	responder := testResponder(func(ctx context.Context, _ uint64, _ string, _ func(string, bool) error) error {
		close(started)
		<-ctx.Done()
		close(stopped)
		return ctx.Err()
	})
	ctx, r, local := localRelayWithResponder(t, responder)
	c := connect(t, ctx, local)
	send(t, ctx, c, setupMessage("1"))
	send(t, ctx, c, finalPrompt)
	select {
	case <-started:
	case <-ctx.Done():
		t.Fatal("responder never started")
	}
	done := make(chan error, 1)
	go func() { done <- r.Shutdown(ctx) }()
	expectClose(t, ctx, c, 1001)
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	select {
	case <-stopped:
	default:
		t.Fatal("shutdown did not wait for responder")
	}
}
