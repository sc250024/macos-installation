// Package interrupt lets a command stop cleanly when its user interrupts it.
package interrupt

import (
	"context"
	"os"
	"os/signal"
	"syscall"
)

// Context returns a copy of parent that is cancelled when the process is told
// to stop, by Ctrl-C or by a termination signal. A command that watches it can
// clean up after itself and return, instead of being killed half way.
//
// Only the first signal is caught. Once it has arrived the process dies on a
// signal again, so that a second Ctrl-C ends a command that does not stop. The
// returned function has the same effect, and is to be called when the command
// is done.
func Context(parent context.Context) (context.Context, context.CancelFunc) {
	ctx, stop := signal.NotifyContext(parent, os.Interrupt, syscall.SIGTERM)

	context.AfterFunc(ctx, stop)

	return ctx, stop
}
