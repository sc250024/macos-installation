package cmd

import (
	"context"

	"github.com/sc250024/macos-installation/internal/command/backup"
	"github.com/sc250024/macos-installation/internal/command/decrypt"
	"github.com/sc250024/macos-installation/internal/command/encrypt"
	"github.com/sc250024/macos-installation/internal/command/locations"
	"github.com/sc250024/macos-installation/internal/command/restore"
)

// globalOptions holds the values of the flags that every command inherits.
type globalOptions struct {
	// debug enables debug logging.
	debug bool
	// dryRun makes a command describe its changes instead of making them.
	dryRun bool
	// noProgress keeps a command from drawing progress bars.
	noProgress bool
}

// runners holds the function that carries out each command. The commands only
// turn flags into options and hand them to one of these, which keeps the command
// line free of logic and lets the tests record what a command was asked to do.
type runners struct {
	backup    func(ctx context.Context, opts backup.Options) error
	decrypt   func(ctx context.Context, opts decrypt.Options) error
	encrypt   func(ctx context.Context, opts encrypt.Options) error
	locations func(ctx context.Context, opts locations.Options) error
	restore   func(ctx context.Context, opts restore.Options) error
}
