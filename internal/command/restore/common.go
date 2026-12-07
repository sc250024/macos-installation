package restore

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"

	"github.com/sc250024/macos-installation/internal/archive"
	"github.com/sc250024/macos-installation/internal/constants"
	"github.com/sc250024/macos-installation/internal/encryption"
	"github.com/sc250024/macos-installation/internal/manifest"
	"github.com/sc250024/macos-installation/internal/progress"
	"github.com/sc250024/macos-installation/internal/prompt"
)

const (
	// passwordLabel is shown when asking for the password of an encrypted backup.
	passwordLabel = "Password"
	// tempDirPattern names the directory a backup is extracted into before its
	// contents are moved into place.
	tempDirPattern = constants.ApplicationName + "-restore-*"
)

// executable returns the location of the program name on PATH, or fallback
// when it is not installed.
func (s *Service) executable(name, fallback string) string {
	path, err := s.Executables.LookPath(name)
	if err != nil {
		return fallback
	}

	return path
}

// exists reports whether path exists.
func (s *Service) exists(path string) (bool, error) {
	_, err := s.Files.Stat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}

	if err != nil {
		return false, fmt.Errorf("check path: %w", err)
	}

	return true, nil
}

// inspect describes the opened backup file. When the file is encrypted, it
// settles the password to decrypt it with: the given one, or else one that it
// asks for.
func (s *Service) inspect(file *os.File, password string) (source, error) {
	header, err := encryption.ReadHeader(file)
	if err != nil {
		return source{}, fmt.Errorf("read backup: %w", err)
	}

	info, err := file.Stat()
	if err != nil {
		return source{}, fmt.Errorf("read backup: %w", err)
	}

	backup := source{file: file, size: info.Size()}

	if !s.Cipher.IsEncrypted(header) {
		return backup, nil
	}

	backup.password, err = s.resolvePassword(password)
	if err != nil {
		return source{}, err
	}

	return backup, nil
}

// replaceFile writes contents to path with the mode perm. Whatever is at path
// is removed first, so that a read-only file or a symbolic link the backup put
// there is replaced rather than written through.
func (s *Service) replaceFile(path, contents string, perm os.FileMode) error {
	if err := s.Files.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("replace file: %w", err)
	}

	if err := s.Files.WriteFile(path, []byte(contents), perm); err != nil {
		return fmt.Errorf("replace file: %w", err)
	}

	// The mode given to WriteFile is filtered by the umask, so it is set again.
	if err := s.Files.Chmod(path, perm); err != nil {
		return fmt.Errorf("replace file: %w", err)
	}

	return nil
}

// resolvePassword returns the password to decrypt with. When none was given and
// there is a terminal, it asks for one.
func (s *Service) resolvePassword(password string) (string, error) {
	if password != "" {
		return password, nil
	}

	if s.Prompter == nil || !s.Prompter.IsInteractive() {
		return "", ErrPasswordRequired
	}

	answer, err := prompt.Password(s.Prompter, passwordLabel, false)
	if err != nil {
		return "", fmt.Errorf("ask for the password: %w", err)
	}

	if answer == "" {
		return "", ErrPasswordRequired
	}

	return answer, nil
}

// digest returns the hex-encoded SHA-256 digest of the file at path. What it
// reads counts towards phase, and it stops when ctx is cancelled.
func digest(ctx context.Context, path string, phase *progress.Phase) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", fmt.Errorf("open %s: %w", path, err)
	}

	defer func() { _ = file.Close() }()

	hasher := sha256.New()
	if _, err := io.Copy(hasher, phase.Reader(ctx, file)); err != nil {
		return "", fmt.Errorf("hash %s: %w", path, err)
	}

	return hex.EncodeToString(hasher.Sum(nil)), nil
}

// extractAndVerify extracts the archive into tempDir, and checks every file
// against the digest the manifest recorded for it. It stops when ctx is
// cancelled.
func extractAndVerify(
	ctx context.Context,
	reader *archive.Reader,
	document *manifest.Manifest,
	tempDir string,
	reporter *progress.Reporter,
) error {
	phase := reporter.Start(progress.LabelExtracting, reader.Size())

	err := reader.ExtractAll(tempDir, func(source io.Reader) io.Reader {
		return phase.Reader(ctx, source)
	})
	if err != nil {
		return fmt.Errorf("extract backup: %w", err)
	}

	phase.Done()

	return verify(ctx, document, tempDir, reporter)
}

// measure returns the combined size in bytes of the files called names, which
// were extracted into tempDir. It refuses a name that could lead out of tempDir.
func measure(names []string, tempDir string) (int64, error) {
	var size int64

	for _, name := range names {
		if !fs.ValidPath(name) {
			return 0, fmt.Errorf("%w: unsafe file name %q", ErrInvalidManifest, name)
		}

		info, err := os.Stat(filepath.Join(tempDir, filepath.FromSlash(name)))
		if err != nil {
			return 0, fmt.Errorf("verify %s: %w", name, err)
		}

		size += info.Size()
	}

	return size, nil
}

// verify checks every file that the manifest lists, and that was extracted into
// tempDir, against the digest the manifest recorded for it. It stops when ctx
// is cancelled.
func verify(
	ctx context.Context, document *manifest.Manifest, tempDir string, reporter *progress.Reporter,
) error {
	// The files are checked in a fixed order, so that a backup with several bad
	// files always reports the same one.
	names := slices.Sorted(maps.Keys(document.Files))

	size, err := measure(names, tempDir)
	if err != nil {
		return err
	}

	phase := reporter.Start(progress.LabelVerifying, size)

	for _, name := range names {
		got, err := digest(ctx, filepath.Join(tempDir, filepath.FromSlash(name)), phase)
		if err != nil {
			return fmt.Errorf("verify %s: %w", name, err)
		}

		if got != document.Files[name] {
			return fmt.Errorf("%w: %s", ErrDigestMismatch, name)
		}
	}

	phase.Done()

	return nil
}
