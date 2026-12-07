package progress

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sc250024/macos-installation/internal/color"
)

var errSource = errors.New("the disk went away")

// failingReader fails every read.
type failingReader struct{}

func (failingReader) Read(_ []byte) (int, error) {
	return 0, errSource
}

// drawn returns what was written to out, without the escape sequences that
// move the cursor and color the text.
func drawn(out *bytes.Buffer) string {
	return string(color.StripEscapes(out.Bytes()))
}

// line returns the start of the line of a phase that ended in state.
func line(label, state string) string {
	return fmt.Sprintf("%-*s%s%s", labelWidth, label, separator, state)
}

// assertDrawn fails the test when the lines in out lack one of wants.
func assertDrawn(t *testing.T, out *bytes.Buffer, wants ...string) {
	t.Helper()

	for _, want := range wants {
		if !strings.Contains(drawn(out), want) {
			t.Errorf("the progress lines are missing %q:\n%s", want, drawn(out))
		}
	}
}

func TestReporter_DrawsEveryPhase(t *testing.T) {
	out := &bytes.Buffer{}
	reporter := New(Config{Out: out, Force: true})

	step := reporter.Start(LabelDerivingKey, 0)
	step.Done()

	contents := strings.Repeat("x", 2048)
	phase := reporter.Start(LabelArchiving, int64(len(contents)))

	read, err := io.ReadAll(phase.Reader(t.Context(), strings.NewReader(contents)))
	if err != nil {
		t.Fatalf("read through the phase: %v", err)
	}

	if string(read) != contents {
		t.Errorf("the phase reader changed what was read: got %d bytes, want %d", len(read), len(contents))
	}

	phase.Done()
	reporter.Stop()

	assertDrawn(t, out, line(LabelDerivingKey, "done ["), line(LabelArchiving, "done [2.05KB in "))

	if strings.Contains(drawn(out), "failed") {
		t.Errorf("a phase that was done is drawn as failed:\n%s", drawn(out))
	}
}

func TestReporter_DrawsNothing(t *testing.T) {
	file, err := os.Create(filepath.Join(t.TempDir(), "redirected"))
	if err != nil {
		t.Fatalf("create file: %v", err)
	}

	defer func() { _ = file.Close() }()

	buffer := &bytes.Buffer{}

	tests := []struct {
		name string
		cfg  Config
	}{
		{name: "output that is not a terminal", cfg: Config{Out: buffer}},
		{name: "output redirected to a file", cfg: Config{Out: file}},
		{name: "disabled", cfg: Config{Out: buffer, Force: true, Disabled: true}},
		{name: "no output", cfg: Config{Force: true}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reporter := New(tt.cfg)

			phase := reporter.Start(LabelEncrypting, 4)

			read, err := io.ReadAll(phase.Reader(t.Context(), strings.NewReader("data")))
			if err != nil || string(read) != "data" {
				t.Errorf("read through the phase = %q, %v, want %q", read, err, "data")
			}

			phase.Done()
			reporter.Stop()

			if buffer.Len() != 0 {
				t.Errorf("progress lines were drawn:\n%s", buffer.String())
			}

			info, err := file.Stat()
			if err != nil {
				t.Fatalf("stat file: %v", err)
			}

			if info.Size() != 0 {
				t.Errorf("%d bytes of progress lines were written to the file", info.Size())
			}
		})
	}
}

func TestReporter_StopFailsARunningPhase(t *testing.T) {
	out := &bytes.Buffer{}
	reporter := New(Config{Out: out, Force: true})

	phase := reporter.Start(LabelExtracting, 100)
	reporter.Stop()

	assertDrawn(t, out, line(LabelExtracting, "failed"))

	// Neither of these may wait for a line that has already been finished.
	phase.Done()
	reporter.Stop()
}

func TestReporter_StartFinishesTheRunningPhase(t *testing.T) {
	out := &bytes.Buffer{}
	reporter := New(Config{Out: out, Force: true})

	reporter.Start(LabelExtracting, 100)
	reporter.Start(LabelVerifying, 100).Done()

	assertDrawn(t, out, line(LabelExtracting, "failed"), line(LabelVerifying, "done"))
}

func TestPhase_ReaderKeepsToTheTotalOfAGrowingSource(t *testing.T) {
	out := &bytes.Buffer{}
	reporter := New(Config{Out: out, Force: true})

	phase := reporter.Start(LabelArchiving, 10)

	if _, err := io.Copy(io.Discard, phase.Reader(t.Context(), strings.NewReader(strings.Repeat("x", 3000)))); err != nil {
		t.Fatalf("read through the phase: %v", err)
	}

	if got := phase.tracker.PercentDone(); got > 100 {
		t.Errorf("the phase is %.0f%% done, want at most 100%%", got)
	}

	phase.Done()

	assertDrawn(t, out, line(LabelArchiving, "done [3.00KB in "))
}

func TestPhase_ReaderStopsOnCancellation(t *testing.T) {
	for _, cfg := range []Config{{}, {Out: &bytes.Buffer{}, Force: true}} {
		reporter := New(cfg)
		phase := reporter.Start(LabelDecrypting, 8)

		ctx, cancel := context.WithCancel(t.Context())
		reader := phase.Reader(ctx, strings.NewReader("contents"))

		buffer := make([]byte, 4)
		if count, err := reader.Read(buffer); count != 4 || err != nil {
			t.Fatalf("Read before cancellation = %d, %v, want 4 bytes", count, err)
		}

		cancel()

		if count, err := reader.Read(buffer); count != 0 || !errors.Is(err, context.Canceled) {
			t.Errorf("Read after cancellation = %d, %v, want %v", count, err, context.Canceled)
		}

		reporter.Stop()
	}
}

func TestPhase_ReaderReturnsTheErrorOfItsSource(t *testing.T) {
	phase := New(Config{}).Start(LabelVerifying, 8)

	if _, err := io.ReadAll(phase.Reader(t.Context(), failingReader{})); !errors.Is(err, errSource) {
		t.Errorf("Read error = %v, want %v", err, errSource)
	}
}

func TestPhase_ReaderEndsOnlyOnABareEndOfFile(t *testing.T) {
	phase := New(Config{}).Start(LabelVerifying, 8)

	// The end of a source is passed on as it is, which is what callers compare against.
	data, err := io.ReadAll(phase.Reader(t.Context(), strings.NewReader("contents")))
	if err != nil || string(data) != "contents" {
		t.Errorf("reading to the end = %q, %v, want %q and no error", data, err, "contents")
	}

	// A source that failed on something which wraps the end has not ended.
	// Were it taken for the end, a file cut short would pass for a whole one.
	cutShort := readerFunc(func(_ []byte) (int, error) {
		return 0, fmt.Errorf("the stream was cut short: %w", io.EOF)
	})

	if _, err := io.ReadAll(phase.Reader(t.Context(), cutShort)); err == nil {
		t.Error("a source that was cut short was read as if it had ended")
	}
}
