package voice

import "context"

// Responder handles one utterance per invocation. A new turn may start while
// a canceled invocation returns. Support concurrent calls and turns, honor
// cancellation promptly and never retain emit.
// Turn IDs start at 1 per call. Emit text in order, marking the final piece
// with last=true, and stop on the first error.
type Responder interface {
	Respond(ctx context.Context, turnID uint64, utterance string, emit func(text string, last bool) error) error
}

// FixedResponder acknowledges each completed utterance with a single reply.
type FixedResponder struct{}

func (FixedResponder) Respond(ctx context.Context, _ uint64, _ string, emit func(string, bool) error) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	return emit("I heard you.", true)
}
