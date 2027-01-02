package voice

import (
	"context"
	"errors"
	"testing"
)

const interruptEvent = `{"type":"interrupt","utteranceUntilInterrupt":"synthetic","durationUntilInterruptMs":10}`

func TestInterruptMidStream(t *testing.T) {
	for _, explicit := range []bool{true, false} {
		name := "new prompt only"
		if explicit {
			name = "repeated interrupts"
		}
		t.Run(name, func(t *testing.T) {
			canceled := make(chan error, 1)
			late := make(chan error, 1)
			release := make(chan struct{})
			// Keep the first invocation alive until the client gets the next reply.
			// This forces an overlap without relying on scheduling or sleeps.
			unblock := make(chan struct{})
			defer close(unblock)
			first := fakeStream{"old", make(chan struct{}), []string{" obsolete"}}
			responder := testResponder(func(ctx context.Context, id uint64, text string, emit func(string, bool) error) error {
				switch id {
				case 1:
					err := first.Respond(ctx, id, text, emit)
					canceled <- err
					select {
					case <-release:
					case <-unblock:
						return err
					}
					late <- emit("too late", true)
					return err
				case 2:
					return emit("replacement", true)
				case 3:
					return emit("still connected", true)
				default:
					return errors.New("unexpected turn")
				}
			})
			ctx, _, local := localRelayWithResponder(t, responder)
			c := connect(t, ctx, local)
			send(t, ctx, c, setupMessage("1"))
			if explicit {
				send(t, ctx, c, interruptEvent)
			}
			send(t, ctx, c, finalPrompt)
			expectFragment(t, ctx, c, "old", false)
			if explicit {
				send(t, ctx, c, interruptEvent)
				send(t, ctx, c, interruptEvent)
			} else {
				send(t, ctx, c, finalPrompt)
			}
			select {
			case err := <-canceled:
				if !errors.Is(err, context.Canceled) {
					t.Fatal("active stream was not canceled")
				}
			case <-ctx.Done():
				t.Fatal("timed out waiting for turn cancellation")
			}
			if explicit {
				send(t, ctx, c, finalPrompt)
			}
			expectFragment(t, ctx, c, "replacement", true)
			close(release)
			select {
			case err := <-late:
				if !errors.Is(err, context.Canceled) {
					t.Fatal("late fragment was accepted")
				}
			case <-ctx.Done():
				t.Fatal("late emit blocked")
			}
			send(t, ctx, c, finalPrompt)
			expectFragment(t, ctx, c, "still connected", true)
		})
	}
}

func TestInterruptCallerIsolation(t *testing.T) {
	release := make(chan struct{})
	aStream := fakeStream{"A", make(chan struct{}), []string{" obsolete"}}
	bStream := fakeStream{"B", release, []string{" complete"}}
	responder := testResponder(func(ctx context.Context, id uint64, text string, emit func(string, bool) error) error {
		if text == "other" {
			return bStream.Respond(ctx, id, text, emit)
		}
		if id == 1 {
			return aStream.Respond(ctx, id, text, emit)
		}
		return emit("A resumed", true)
	})
	ctx, _, local := localRelayWithResponder(t, responder)
	a, b := connect(t, ctx, local), connect(t, ctx, local)
	send(t, ctx, a, setupMessage("1"))
	send(t, ctx, b, setupMessage("2"))
	send(t, ctx, a, finalPrompt)
	send(t, ctx, b, `{"type":"prompt","last":true,"voicePrompt":"other"}`)
	expectFragment(t, ctx, a, "A", false)
	expectFragment(t, ctx, b, "B", false)
	send(t, ctx, a, interruptEvent)
	send(t, ctx, a, finalPrompt)
	expectFragment(t, ctx, a, "A resumed", true)
	close(release)
	expectFragment(t, ctx, b, " complete", true)
}

func TestInterruptDisconnect(t *testing.T) {
	canceled := make(chan error, 1)
	cleanup := make(chan struct{})
	defer close(cleanup)
	stream := fakeStream{"start", make(chan struct{}), []string{" obsolete"}}
	responder := testResponder(func(ctx context.Context, id uint64, text string, emit func(string, bool) error) error {
		err := stream.Respond(ctx, id, text, emit)
		canceled <- err
		<-cleanup
		return err
	})
	ctx, r, local := localRelayWithResponder(t, responder)
	c := connect(t, ctx, local)
	send(t, ctx, c, setupMessage("1"))
	send(t, ctx, c, finalPrompt)
	expectFragment(t, ctx, c, "start", false)
	send(t, ctx, c, interruptEvent)
	select {
	case err := <-canceled:
		if !errors.Is(err, context.Canceled) {
			t.Fatal("interrupt did not cancel stream")
		}
	case <-ctx.Done():
		t.Fatal("stream did not stop")
	}
	if err := c.CloseNow(); err != nil {
		t.Fatal(err)
	}
	select {
	case cleanup <- struct{}{}:
	case <-ctx.Done():
		t.Fatal("cleanup timed out")
	}
	if err := r.Shutdown(ctx); err != nil {
		t.Fatal(err)
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.active) != 0 {
		t.Fatal("disconnected session still registered")
	}
}
