package color

import (
	"strings"
	"sync"
	"testing"

	"github.com/fatih/color"
)

func TestStripEscapes(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "empty input",
			input: "",
			want:  "",
		},
		{
			name:  "plain text is untouched",
			input: "  Enabled:             true\n",
			want:  "  Enabled:             true\n",
		},
		{
			name:  "multi attribute sequence",
			input: "\x1b[1;32m✓ OK\x1b[0m",
			want:  "✓ OK",
		},
		{
			name:  "reset only",
			input: "done\x1b[0m",
			want:  "done",
		},
		{
			name:  "surrounding text is preserved exactly",
			input: "  \x1b[32m✓\x1b[0m \x1b[1maws\x1b[0m: \x1b[1;32mOK\x1b[0m\n",
			want:  "  ✓ aws: OK\n",
		},
		{
			name:  "specific reset attributes",
			input: "\x1b[1m\x1b[34mScheduler\x1b[22m\x1b[39m",
			want:  "Scheduler",
		},
		{
			name:  "non styling control sequence",
			input: "before\x1b[2Kafter",
			want:  "beforeafter",
		},
		{
			name:  "text without an introducer is left alone",
			input: "cost: [1;32m per hour",
			want:  "cost: [1;32m per hour",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := string(StripEscapes([]byte(tt.input))); got != tt.want {
				t.Errorf("StripEscapes(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

// TestStripEscapes_RemovesRenderedOutput proves the helper handles what
// fatih/color actually emits, rather than only hand-written sequences. It renders
// through a local instance with color forced on, so the result depends on neither
// the terminal, nor NO_COLOR, nor the process-global switch.
func TestStripEscapes_RemovesRenderedOutput(t *testing.T) {
	t.Parallel()

	styled := color.New(color.Bold, color.FgGreen)
	styled.EnableColor()

	var builder strings.Builder

	_, _ = styled.Fprintln(&builder, "✓ Health Check Passed!")
	_, _ = styled.Fprintf(&builder, "Scheduler (%s)\n", "launchd")

	rendered := builder.String()
	if !strings.Contains(rendered, "\x1b[") {
		t.Fatalf("expected the renderer to emit escape sequences, got %q", rendered)
	}

	stripped := string(StripEscapes([]byte(rendered)))
	if strings.Contains(stripped, "\x1b[") {
		t.Errorf("stripped output still contains escape sequences: %q", stripped)
	}

	want := "✓ Health Check Passed!\nScheduler (launchd)\n"
	if stripped != want {
		t.Errorf("stripped output = %q, want %q", stripped, want)
	}
}

// TestSetDisabled_ConcurrentAccess exercises the lock guarding the global color
// switch, and reports a failure under the race detector if it is removed. It
// deliberately does not render anything alongside the toggle, because
// fatih/color reads the switch outside this package's lock.
func TestSetDisabled_ConcurrentAccess(t *testing.T) {
	const goroutines = 8

	previous := Disabled()

	t.Cleanup(func() { SetDisabled(previous) })

	var waitGroup sync.WaitGroup

	for i := range goroutines {
		waitGroup.Add(1)

		go func(disabled bool) {
			defer waitGroup.Done()

			for range 100 {
				SetDisabled(disabled)

				_ = Disabled()
			}
		}(i%2 == 0)
	}

	waitGroup.Wait()
}
