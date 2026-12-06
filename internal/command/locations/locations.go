// Package locations lists the files and directories that every backup includes.
package locations

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"strings"

	"github.com/jedib0t/go-pretty/v6/table"
	"github.com/sc250024/macos-installation/internal/color"
	"github.com/sc250024/macos-installation/internal/constants"
	"github.com/sc250024/macos-installation/internal/filesys"
)

// Run prints a table of the default backup locations, saying for each one what
// it is and whether it exists.
func (s *Service) Run(ctx context.Context, opts Options) error {
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("listing interrupted: %w", err)
	}

	format := opts.Format
	if format == "" {
		format = constants.DefaultTableFormat
	}

	if !isSupported(format) {
		return fmt.Errorf(
			"%w: %q (supported: %s)", ErrUnknownFormat, format, strings.Join(constants.TableFormats, ", "),
		)
	}

	writer := table.NewWriter()
	writer.AppendHeader(table.Row{"Location", "Path Type", "Exists"})

	for _, location := range constants.DefaultBackupLocations(s.Env.HomeDir()) {
		info, err := s.Files.Stat(location)
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return fmt.Errorf("check location: %w", err)
		}

		writer.AppendRow(table.Row{location, filesys.PathType(info), mark(err == nil)})
	}

	// CSV is meant for other programs to read, so nothing else is printed with it.
	if format != constants.TableFormatCSV {
		color.FprintGreenf(s.writer(), "==> Printing backup files / folders for user '%s'\n", s.Env.User())
	}

	if _, err := fmt.Fprintln(s.writer(), render(writer, format)); err != nil {
		return fmt.Errorf("print locations: %w", err)
	}

	return nil
}
