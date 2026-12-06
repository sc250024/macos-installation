// Package color provides styled terminal output helpers used across the CLI.
package color

import (
	"io"
	"regexp"
	"sync"

	"github.com/fatih/color"
)

// ansiEscape matches ANSI CSI sequences, the form terminal styling uses:
// parameter bytes 0x30-0x3F, intermediate bytes 0x20-0x2F, final byte 0x40-0x7E.
var ansiEscape = regexp.MustCompile(`\x1b\[[0-?]*[ -/]*[@-~]`)

// noColorMu serializes access to the process-global color switch that Disabled
// and SetDisabled read and write. The print helpers below are deliberately left
// unlocked: fatih/color reads the switch directly from every .Sprint call site,
// so locking only this package's helpers would add contention on every line of
// output without making those reads safe.
var noColorMu sync.RWMutex

var (
	// Bold prints bold text.
	Bold = color.New(color.Bold)
	// Red prints red text.
	Red = color.New(color.FgRed)
	// Green prints green text.
	Green = color.New(color.FgGreen)
	// Yellow prints yellow text.
	Yellow = color.New(color.FgYellow)
	// Cyan prints cyan text.
	Cyan = color.New(color.FgCyan)

	// BoldRed prints bold red text.
	BoldRed = color.New(color.Bold, color.FgRed)
	// BoldGreen prints bold green text.
	BoldGreen = color.New(color.Bold, color.FgGreen)
	// BoldYellow prints bold yellow text.
	BoldYellow = color.New(color.Bold, color.FgYellow)
	// BoldBlue prints bold blue text.
	BoldBlue = color.New(color.Bold, color.FgBlue)
	// BoldCyan prints bold cyan text.
	BoldCyan = color.New(color.Bold, color.FgCyan)
)

func colorFprintln(writer io.Writer, c *color.Color, a ...any) {
	_, err := c.Fprintln(writer, a...)
	if err != nil {
		return
	}
}

func colorFprintf(writer io.Writer, c *color.Color, format string, a ...any) {
	_, err := c.Fprintf(writer, format, a...)
	if err != nil {
		return
	}
}

// StripEscapes removes terminal styling from data, so rendered output can be
// stored as plain text. Prefer this over SetDisabled when capturing output,
// because it leaves the process-global color switch untouched.
func StripEscapes(data []byte) []byte {
	return ansiEscape.ReplaceAll(data, nil)
}

// Disabled reports whether escape sequences are currently suppressed.
func Disabled() bool {
	noColorMu.RLock()
	defer noColorMu.RUnlock()

	return color.NoColor
}

// SetDisabled suppresses or restores escape sequences for every helper in this
// package and returns the previous setting, so a caller can put it back
// afterwards.
//
// The switch is process-global. This function serializes its own callers, but
// the lock cannot cover fatih/color's reads of the same variable while it
// renders, so toggling it around output from other goroutines still races. Use
// StripEscapes to capture plain text instead.
func SetDisabled(disabled bool) bool {
	noColorMu.Lock()
	defer noColorMu.Unlock()

	previous := color.NoColor
	color.NoColor = disabled

	return previous
}

// FprintBold writes bold text to writer followed by a newline.
func FprintBold(writer io.Writer, a ...any) { colorFprintln(writer, Bold, a...) }

// FprintRed writes bold red text to writer followed by a newline.
func FprintRed(writer io.Writer, a ...any) { colorFprintln(writer, BoldRed, a...) }

// FprintRedf writes bold red formatted text to writer.
func FprintRedf(writer io.Writer, format string, a ...any) {
	colorFprintf(writer, BoldRed, format, a...)
}

// FprintBlue writes bold blue text to writer followed by a newline.
func FprintBlue(writer io.Writer, a ...any) { colorFprintln(writer, BoldBlue, a...) }

// FprintBluef writes bold blue formatted text to writer.
func FprintBluef(writer io.Writer, format string, a ...any) {
	colorFprintf(writer, BoldBlue, format, a...)
}

// FprintGreen writes bold green text to writer followed by a newline.
func FprintGreen(writer io.Writer, a ...any) { colorFprintln(writer, BoldGreen, a...) }

// FprintGreenf writes bold green formatted text to writer.
func FprintGreenf(writer io.Writer, format string, a ...any) {
	colorFprintf(writer, BoldGreen, format, a...)
}

// FprintCyan writes bold cyan text to writer followed by a newline.
func FprintCyan(writer io.Writer, a ...any) { colorFprintln(writer, BoldCyan, a...) }

// FprintCyanf writes bold cyan formatted text to writer.
func FprintCyanf(writer io.Writer, format string, a ...any) {
	colorFprintf(writer, BoldCyan, format, a...)
}

// FprintYellow writes bold yellow text to writer followed by a newline.
func FprintYellow(writer io.Writer, a ...any) { colorFprintln(writer, BoldYellow, a...) }

// FprintYellowf writes bold yellow formatted text to writer.
func FprintYellowf(writer io.Writer, format string, a ...any) {
	colorFprintf(writer, BoldYellow, format, a...)
}

// PrintBold prints bold text followed by a newline.
func PrintBold(a ...any) { FprintBold(color.Output, a...) }

// PrintRed prints bold red text followed by a newline.
func PrintRed(a ...any) { FprintRed(color.Output, a...) }

// PrintRedf prints bold red formatted text.
func PrintRedf(format string, a ...any) { FprintRedf(color.Output, format, a...) }

// PrintBlue prints bold blue text followed by a newline.
func PrintBlue(a ...any) { FprintBlue(color.Output, a...) }

// PrintBluef prints bold blue formatted text.
func PrintBluef(format string, a ...any) { FprintBluef(color.Output, format, a...) }

// PrintGreen prints bold green text followed by a newline.
func PrintGreen(a ...any) { FprintGreen(color.Output, a...) }

// PrintGreenf prints bold green formatted text.
func PrintGreenf(format string, a ...any) { FprintGreenf(color.Output, format, a...) }

// PrintCyan prints bold cyan text followed by a newline.
func PrintCyan(a ...any) { FprintCyan(color.Output, a...) }

// PrintCyanf prints bold cyan formatted text.
func PrintCyanf(format string, a ...any) { FprintCyanf(color.Output, format, a...) }

// PrintYellow prints bold yellow text followed by a newline.
func PrintYellow(a ...any) { FprintYellow(color.Output, a...) }

// PrintYellowf prints bold yellow formatted text.
func PrintYellowf(format string, a ...any) { FprintYellowf(color.Output, format, a...) }
