package tmpl

// GitConfigData holds the values substituted into the Git configuration template.
type GitConfigData struct {
	// GPGPath is the gpg binary Git signs commits with.
	GPGPath string
	// HomeDir is the home directory of the user the file is written for.
	HomeDir string
	// SopsPath is the sops binary Git uses to diff encrypted files.
	SopsPath string
}

// SSHConfigData holds the values substituted into the SSH client configuration template.
type SSHConfigData struct {
	// HomeDir is the home directory of the user the file is written for.
	HomeDir string
	// UseKeychain adds the macOS-only option that stores key passphrases in the keychain.
	UseKeychain bool
	// User is the default remote user name.
	User string
}
