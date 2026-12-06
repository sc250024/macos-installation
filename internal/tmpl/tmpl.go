// Package tmpl renders the configuration files that restore writes into the home directory.
package tmpl

import (
	_ "embed"
)

//go:embed templates/gitconfig.tmpl
var gitConfigTemplate string

//go:embed templates/ssh_config.tmpl
var sshConfigTemplate string

// RenderGitConfig returns the contents of the Git configuration file.
func RenderGitConfig(data GitConfigData) (string, error) {
	return render("gitconfig", gitConfigTemplate, data)
}

// RenderSSHConfig returns the contents of the SSH client configuration file.
func RenderSSHConfig(data SSHConfigData) (string, error) {
	return render("ssh_config", sshConfigTemplate, data)
}
