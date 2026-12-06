package locations

import (
	"github.com/jedib0t/go-pretty/v6/table"
	"github.com/sc250024/macos-installation/internal/constants"
)

const (
	// existsMark is shown for a location that exists.
	existsMark = "✅"
	// missingMark is shown for a location that does not exist.
	missingMark = "❌"
)

// tableStyles maps the name of each table format that is drawn as a table to
// the style it is drawn with. The Markdown and CSV formats are rendered
// differently altogether, so they have no entry.
var tableStyles = map[string]table.Style{
	constants.DefaultTableFormat: table.StyleDefault,
	"bold":                       table.StyleBold,
	"colored-bright":             table.StyleColoredBright,
	"colored-dark":               table.StyleColoredDark,
	"double":                     table.StyleDouble,
	"light":                      table.StyleLight,
	"rounded":                    table.StyleRounded,
}

// isSupported reports whether format names a table format that render understands.
func isSupported(format string) bool {
	if format == constants.TableFormatCSV || format == constants.TableFormatMarkdown {
		return true
	}

	_, found := tableStyles[format]

	return found
}

// mark returns the symbol for a location that does, or does not, exist.
func mark(exists bool) string {
	if exists {
		return existsMark
	}

	return missingMark
}

// render returns the rows of writer in the given format.
func render(writer table.Writer, format string) string {
	switch format {
	case constants.TableFormatCSV:
		return writer.RenderCSV()
	case constants.TableFormatMarkdown:
		return writer.RenderMarkdown()
	default:
		writer.SetStyle(tableStyles[format])

		return writer.Render()
	}
}
