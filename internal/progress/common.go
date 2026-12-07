// Package progress draws a progress line on the terminal for each phase of a
// long-running command.
package progress

import (
	"io"
	"os"
	"time"

	pretty "github.com/jedib0t/go-pretty/v6/progress"
	"github.com/jedib0t/go-pretty/v6/text"
	"github.com/sc250024/macos-installation/internal/color"
	"golang.org/x/term"
)

// The labels of the phases that the commands report.
const (
	// LabelArchiving names the phase that adds files to a backup.
	LabelArchiving = "Archiving"
	// LabelDecrypting names the phase that decrypts a backup file.
	LabelDecrypting = "Decrypting"
	// LabelDerivingKey names the phase that turns a password into a key.
	LabelDerivingKey = "Deriving key"
	// LabelEncrypting names the phase that encrypts a backup file.
	LabelEncrypting = "Encrypting"
	// LabelExtracting names the phase that unpacks a backup.
	LabelExtracting = "Extracting"
	// LabelScanning names the phase that finds the files to back up.
	LabelScanning = "Scanning"
	// LabelVerifying names the phase that checks the unpacked files.
	LabelVerifying = "Verifying"
)

const (
	// labelWidth is the width every label is padded to, so that the lines of a
	// command align. It is the length of the longest label, LabelDerivingKey.
	labelWidth = 12
	// noPercentage stands in for the percentage of a phase that cannot be
	// measured. It is as wide as a percentage, which keeps the bars aligned.
	noPercentage = "    "
	// percentFormat prints a percentage without decimals.
	percentFormat = "%3.0f%%"
	// refreshInterval is the time between two redraws of a line.
	refreshInterval = 100 * time.Millisecond
	// separator is printed between a label and what follows it.
	separator = "  "
	// stopRetryInterval is the time between two requests to stop drawing.
	stopRetryInterval = 5 * time.Millisecond
	// timeDonePrecision rounds the duration shown on a finished line.
	timeDonePrecision = 10 * time.Millisecond
	// timeRunningPrecision rounds the duration shown on a running line.
	timeRunningPrecision = 100 * time.Millisecond
)

func (f readerFunc) Read(buffer []byte) (int, error) {
	return f(buffer)
}

// isTerminal reports whether out is a terminal.
func isTerminal(out io.Writer) bool {
	file, ok := out.(*os.File)

	return ok && term.IsTerminal(int(file.Fd()))
}

// newStyle returns the look of a line. A measured line shows a percentage, the
// amount read, the speed and the time left. A line that cannot be measured
// only shows how long it has been running.
func newStyle(measured bool) pretty.Style {
	style := pretty.StyleDefault

	style.Options.DoneString = "done"
	style.Options.ErrorString = "failed"
	style.Options.PercentFormat = percentFormat
	style.Options.PercentIndeterminate = noPercentage
	style.Options.Separator = separator
	style.Options.TimeDonePrecision = timeDonePrecision
	style.Options.TimeInProgressPrecision = timeRunningPrecision

	style.Visibility.ETA = measured
	style.Visibility.Speed = measured
	style.Visibility.Value = measured

	// The lines follow the switch that colors the rest of the output.
	if !color.Disabled() {
		style.Colors.Error = text.Colors{text.Bold, text.FgRed}
		style.Colors.Message = text.Colors{text.Bold}
		style.Colors.Tracker = text.Colors{text.FgCyan}
	}

	return style
}

// newWriter returns a writer that draws one line on out.
func newWriter(out io.Writer, measured bool) pretty.Writer {
	writer := pretty.NewWriter()

	writer.SetMessageLength(labelWidth)
	writer.SetOutputWriter(out)
	writer.SetStyle(newStyle(measured))
	writer.SetTrackerPosition(pretty.PositionRight)
	writer.SetUpdateFrequency(refreshInterval)

	return writer
}
