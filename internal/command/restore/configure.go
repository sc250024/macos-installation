package restore

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/sc250024/macos-installation/internal/color"
	"github.com/sc250024/macos-installation/internal/constants"
	"github.com/sc250024/macos-installation/internal/filesys"
	"github.com/sc250024/macos-installation/internal/tmpl"
)

// configureGit writes the Git configuration for the current user, replacing the
// one the backup restored. Paths inside it depend on the home directory and on
// where gpg and sops are installed, both of which differ between machines.
func (s *Service) configureGit(dryRun bool) error {
	homeDir := s.Env.HomeDir()
	configPath := filepath.Join(homeDir, constants.GitConfigFileName)

	if dryRun {
		color.FprintYellowf(s.writer(), "%sWriting Git configuration to '%s'\n", constants.DryRunPrefix, configPath)

		return nil
	}

	contents, err := tmpl.RenderGitConfig(tmpl.GitConfigData{
		GPGPath:  s.executable(constants.GPGBinary, constants.FallbackGPGPath),
		HomeDir:  homeDir,
		SopsPath: s.executable(constants.SopsBinary, constants.FallbackSopsPath),
	})
	if err != nil {
		return fmt.Errorf("render Git configuration: %w", err)
	}

	if err := s.replaceFile(configPath, contents, constants.GitConfigPerm); err != nil {
		return err
	}

	color.FprintGreenf(s.writer(), "Git configuration written to '%s'\n", configPath)

	return nil
}

// configureSSH writes the SSH client configuration for the current user, and
// restricts the SSH directory and the keys in it to their owner.
func (s *Service) configureSSH(dryRun bool) error {
	homeDir := s.Env.HomeDir()
	sshDir := filepath.Join(homeDir, constants.SSHDirName)
	configPath := filepath.Join(sshDir, constants.SSHConfigFileName)

	if dryRun {
		color.FprintYellowf(s.writer(), "%sWriting SSH configuration to '%s'\n", constants.DryRunPrefix, configPath)

		return nil
	}

	if err := s.Files.MkdirAll(sshDir, constants.SSHDirPerm); err != nil {
		return fmt.Errorf("create SSH directory: %w", err)
	}

	contents, err := tmpl.RenderSSHConfig(tmpl.SSHConfigData{
		HomeDir:     homeDir,
		UseKeychain: s.Env.OperatingSystem() == constants.OSDarwin,
		User:        s.Env.User(),
	})
	if err != nil {
		return fmt.Errorf("render SSH configuration: %w", err)
	}

	if err := s.replaceFile(configPath, contents, constants.SSHConfigPerm); err != nil {
		return err
	}

	if err := s.Files.Chmod(sshDir, constants.SSHDirPerm); err != nil {
		return fmt.Errorf("restrict SSH directory: %w", err)
	}

	if err := s.protectSSHKeys(sshDir); err != nil {
		return err
	}

	color.FprintGreenf(s.writer(), "SSH configuration written to '%s'\n", configPath)

	return nil
}

// protectSSHKeys makes every SSH key beneath sshDir readable by its owner only.
// The SSH client refuses to use a private key that anyone else can read.
func (s *Service) protectSSHKeys(sshDir string) error {
	files, err := filesys.RecursiveFileList([]string{sshDir})
	if err != nil {
		return fmt.Errorf("list SSH keys: %w", err)
	}

	for _, file := range files {
		if !strings.Contains(filepath.Base(file), constants.SSHKeyMarker) {
			continue
		}

		if err := s.Files.Chmod(file, constants.SSHKeyPerm); err != nil {
			return fmt.Errorf("restrict SSH key: %w", err)
		}
	}

	return nil
}
