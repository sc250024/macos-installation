package progress

import (
	"io"

	pretty "github.com/jedib0t/go-pretty/v6/progress"
)

// Config holds the settings of a Reporter.
type Config struct {
	// Disabled turns the progress lines off, whatever Out is.
	Disabled bool
	// Force draws the progress lines even when Out is not a terminal. Tests set
	// it to capture what a terminal would be sent.
	Force bool
	// Out receives the progress lines. They are only drawn when it is a terminal.
	Out io.Writer
}

// Reporter draws a progress line for each phase of a command. The phases of a
// command follow one another, so a Reporter has at most one of them running.
//
// A Reporter that draws nothing, because it is disabled or its output is not a
// terminal, still hands out phases. Their readers keep honouring cancellation,
// so a command does not have to tell the two apart.
type Reporter struct {
	// current is the phase that was started last.
	current *Phase
	// out receives the progress lines. It is nil when nothing is drawn.
	out io.Writer
}

// Phase is one step of a command, such as deriving a key or archiving files.
type Phase struct {
	// finished records that the line was given its final state.
	finished bool
	// rendered is closed once the line has been drawn for the last time.
	rendered chan struct{}
	// total is the number of bytes the phase expects, or zero when unknown.
	total int64
	// tracker holds the state of the line. It is nil when nothing is drawn.
	tracker *pretty.Tracker
	// writer draws the line.
	writer pretty.Writer
}

// readerFunc adapts a function to an io.Reader.
type readerFunc func(buffer []byte) (int, error)
