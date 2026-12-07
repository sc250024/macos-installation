package progress

import (
	"context"
	"fmt"
	"io"
	"time"

	pretty "github.com/jedib0t/go-pretty/v6/progress"
)

// New returns a Reporter that draws on cfg.Out when it is a terminal, and
// draws nothing otherwise.
func New(cfg Config) *Reporter {
	if cfg.Disabled || cfg.Out == nil || (!cfg.Force && !isTerminal(cfg.Out)) {
		return &Reporter{}
	}

	return &Reporter{out: cfg.Out}
}

// Start begins the phase called label, which expects to read total bytes. A
// total of zero is a phase whose work cannot be measured: its line shows that
// it is running, and for how long.
//
// A phase that is still running is stopped first, as Stop does.
func (r *Reporter) Start(label string, total int64) *Phase {
	r.Stop()

	phase := &Phase{total: total}
	r.current = phase

	if r.out == nil {
		return phase
	}

	// Each phase gets a writer of its own, because the look of a line is a
	// setting of the writer and the two kinds of phase differ in it.
	phase.rendered = make(chan struct{})
	phase.writer = newWriter(r.out, total > 0)
	phase.tracker = &pretty.Tracker{
		// Only Done and Fail finish the line. Reading the last byte does not,
		// because a phase may still have work to do after it.
		AutoStopDisabled: true,
		Message:          label,
		Total:            total,
		Units:            pretty.UnitsBytes,
	}

	phase.writer.AppendTracker(phase.tracker)

	go func() {
		defer close(phase.rendered)

		phase.writer.Render()
	}()

	return phase
}

// Stop finishes the phase that is still running, and marks it as failed. A
// command defers it, so that returning early on an error leaves a finished line
// behind, and calls it before it prints anything else on the terminal.
func (r *Reporter) Stop() {
	if r.current != nil {
		r.current.Fail()
	}
}

// Done finishes the line of the phase as completed. It returns once the line
// has been drawn for the last time.
func (p *Phase) Done() {
	if p.tracker != nil {
		p.finish(p.tracker.MarkAsDone)
	}
}

// Fail finishes the line of the phase as failed. It returns once the line has
// been drawn for the last time, and does nothing to a phase that is finished.
func (p *Phase) Fail() {
	if p.tracker != nil {
		p.finish(p.tracker.MarkAsErrored)
	}
}

// Reader returns a reader of source that adds what is read to the phase, and
// that fails with the error of ctx once it is cancelled.
func (p *Phase) Reader(ctx context.Context, source io.Reader) io.Reader {
	return readerFunc(func(buffer []byte) (int, error) {
		if err := ctx.Err(); err != nil {
			return 0, fmt.Errorf("interrupted: %w", err)
		}

		count, err := source.Read(buffer)
		p.add(int64(count))

		switch err {
		case nil:
			return count, nil
		case io.EOF:
			// The end of a reader is reported as is, never wrapped. Only the
			// bare value counts as the end: an error that merely wraps it is a
			// failure, and passing it off as the end would cut the data short
			// unnoticed.
			return count, io.EOF
		default:
			return count, fmt.Errorf("read: %w", err)
		}
	})
}

// add counts bytes that the phase has read.
func (p *Phase) add(count int64) {
	if p.tracker == nil || count <= 0 {
		return
	}

	p.tracker.Increment(count)

	// A file that grew after it was measured would take the line past 100%.
	if value := p.tracker.Value(); p.total > 0 && value > p.total {
		p.total = value
		p.tracker.UpdateTotal(value)
	}
}

// finish gives the line its final state with mark, and waits until it has been
// drawn.
func (p *Phase) finish(mark func()) {
	if p.finished {
		return
	}

	p.finished = true

	mark()

	// A request to stop is ignored until the writer has set up its drawing
	// loop, which a short phase can be ahead of. Asking until the loop has
	// ended closes that gap.
	for {
		p.writer.Stop()

		select {
		case <-p.rendered:
			return
		case <-time.After(stopRetryInterval):
		}
	}
}
