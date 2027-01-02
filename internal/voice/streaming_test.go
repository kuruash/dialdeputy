package voice

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
)

// The client controls when generation can continue after the first fragment.
type fakeStream struct {
	first   string
	release <-chan struct{}
	rest    []string
}

func (f fakeStream) Respond(ctx context.Context, _ uint64, _ string, emit func(string, bool) error) error {
	if err := emit(f.first, false); err != nil {
		return err
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-f.release:
	}
	for i, text := range f.rest {
		if err := emit(text, i == len(f.rest)-1); err != nil {
			return err
		}
	}
	return nil
}

func expectFragment(t *testing.T, ctx context.Context, c *websocket.Conn, text string, last bool) {
	t.Helper()
	// Require an explicit last field even when its expected value is false.
	var got map[string]any
	if err := wsjson.Read(ctx, c, &got); err != nil {
		t.Fatalf("reading fragment: %v", err)
	}
	if got["type"] != "text" || got["token"] != text || got["last"] != last {
		t.Fatalf("unexpected fragment content, order or final flag (expected last=%t)", last)
	}
}

func TestStreamingProgressiveTurns(t *testing.T) {
	release := make(chan struct{})
	first := fakeStream{"How many", release, []string{" people?"}}
	second := fakeStream{"Okay,", release, []string{"  two", " — ", "confirmed!", "\n"}}
	responder := testResponder(func(ctx context.Context, id uint64, text string, emit func(string, bool) error) error {
		switch id {
		case 1:
			return first.Respond(ctx, id, text, emit)
		case 2:
			return second.Respond(ctx, id, text, emit)
		default:
			// A distinct next-turn marker exposes a duplicate final from turn two.
			return emit("next", true)
		}
	})
	ctx, _, local := localRelayWithResponder(t, responder)
	c := connect(t, ctx, local)
	send(t, ctx, c, setupMessage("1"))
	send(t, ctx, c, finalPrompt)
	// Buffering until Respond returns would time out here, before release.
	expectFragment(t, ctx, c, "How many", false)
	close(release)
	expectFragment(t, ctx, c, " people?", true)

	send(t, ctx, c, finalPrompt)
	expectFragment(t, ctx, c, "Okay,", false)
	expectFragment(t, ctx, c, "  two", false)
	expectFragment(t, ctx, c, " — ", false)
	expectFragment(t, ctx, c, "confirmed!", false)
	expectFragment(t, ctx, c, "\n", true)
	send(t, ctx, c, finalPrompt)
	expectFragment(t, ctx, c, "next", true)
}

func TestStreamingConcurrentCalls(t *testing.T) {
	releaseA, releaseB := make(chan struct{}), make(chan struct{})
	responder := testResponder(func(ctx context.Context, id uint64, text string, emit func(string, bool) error) error {
		stream := fakeStream{"First", releaseA, []string{" caller."}}
		if text == "other" {
			stream = fakeStream{"Second", releaseB, []string{" caller!"}}
		}
		return stream.Respond(ctx, id, text, emit)
	})
	ctx, _, local := localRelayWithResponder(t, responder)
	a, b := connect(t, ctx, local), connect(t, ctx, local)
	send(t, ctx, a, setupMessage("1"))
	send(t, ctx, b, setupMessage("2"))
	send(t, ctx, a, finalPrompt)
	send(t, ctx, b, `{"type":"prompt","last":true,"voicePrompt":"other"}`)
	expectFragment(t, ctx, a, "First", false)
	expectFragment(t, ctx, b, "Second", false)
	// Complete B while A is still blocked inside Respond.
	close(releaseB)
	expectFragment(t, ctx, b, " caller!", true)
	close(releaseA)
	expectFragment(t, ctx, a, " caller.", true)
}

func TestStreamingDisconnect(t *testing.T) {
	stopped := make(chan error, 1)
	stream := fakeStream{"First", make(chan struct{}), []string{" never released"}}
	responder := testResponder(func(ctx context.Context, id uint64, text string, emit func(string, bool) error) error {
		err := stream.Respond(ctx, id, text, emit)
		stopped <- err
		return err
	})
	ctx, r, local := localRelayWithResponder(t, responder)
	c := connect(t, ctx, local)
	send(t, ctx, c, setupMessage("1"))
	send(t, ctx, c, finalPrompt)
	expectFragment(t, ctx, c, "First", false)
	if err := c.CloseNow(); err != nil {
		t.Fatal(err)
	}
	// Observe cancellation before initiating any server-side shutdown.
	select {
	case err := <-stopped:
		if !errors.Is(err, context.Canceled) {
			t.Fatal("disconnect did not cancel generation")
		}
	case <-ctx.Done():
		t.Fatal("responder still running after disconnect")
	}
	if err := r.Shutdown(ctx); err != nil {
		t.Fatal(err)
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.active) != 0 {
		t.Fatal("call or session ID remained registered")
	}
}

func TestStreamingCancelFullQueue(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, stop := context.WithTimeout(t.Context(), 5*time.Second)
		defer stop()
		generation, cancel := context.WithCancel(ctx)
		defer cancel()
		s := newRelaySession()
		// With no writer, the last emit must wait for capacity or cancellation.
		result := make(chan error, 1)
		responder := testResponder(func(_ context.Context, _ uint64, _ string, emit func(string, bool) error) error {
			for range cap(s.pending) {
				if err := emit("part", false); err != nil {
					return err
				}
			}
			err := emit("end", true)
			result <- err
			return err
		})
		done := make(chan struct{})
		s.turns <- turn{ctx: generation, id: 1, utterance: "synthetic"}
		go func() { defer close(done); s.respond(ctx, responder) }()
		synctest.Wait()
		if len(s.pending) != cap(s.pending) || len(result) != 0 {
			t.Fatal("emit did not block on the full queue")
		}
		cancel()
		select {
		case err := <-result:
			if !errors.Is(err, context.Canceled) {
				t.Fatal("blocked emit did not return cancellation")
			}
		case <-ctx.Done():
			t.Fatal("emit remained blocked after turn cancellation")
		}
		stop()
		select {
		case <-done:
		case <-time.After(time.Second):
			t.Fatal("response worker did not exit")
		}
	})
}
