package tmpl

import (
	"strings"
	"testing"
)

func TestRenderGitConfig(t *testing.T) {
	rendered, err := RenderGitConfig(GitConfigData{
		GPGPath:  "/opt/homebrew/bin/gpg",
		HomeDir:  "/Users/someone",
		SopsPath: "/opt/homebrew/bin/sops",
	})
	if err != nil {
		t.Fatalf("RenderGitConfig returned an error: %v", err)
	}

	wantLines := []string{
		"\texcludesfile = /Users/someone/.gitignore_global",
		"\ttextconv = /opt/homebrew/bin/sops -d",
		"\tprogram = /opt/homebrew/bin/gpg",
		"\ttemplateDir = /Users/someone/.git-template",
		// The shell positional parameter must survive rendering untouched.
		`git merge --ff-only \"$1\"`,
	}

	for _, want := range wantLines {
		if !strings.Contains(rendered, want) {
			t.Errorf("rendered Git configuration is missing %q", want)
		}
	}

	if strings.Contains(rendered, "{{") {
		t.Error("rendered Git configuration still contains a template action")
	}
}

func TestRenderSSHConfig(t *testing.T) {
	tests := []struct {
		name        string
		useKeychain bool
		want        string
	}{
		{
			name:        "with keychain",
			useKeychain: true,
			want: `Host *
    AddKeysToAgent yes
    ForwardAgent yes
    HashKnownHosts no
    IdentityFile /Users/someone/.ssh/id_ed25519
    IdentityFile /Users/someone/.ssh/id_ecdsa
    IdentityFile /Users/someone/.ssh/id_rsa
    StrictHostKeyChecking no
    User someone
    UseKeychain yes
`,
		},
		{
			name:        "without keychain",
			useKeychain: false,
			want: `Host *
    AddKeysToAgent yes
    ForwardAgent yes
    HashKnownHosts no
    IdentityFile /Users/someone/.ssh/id_ed25519
    IdentityFile /Users/someone/.ssh/id_ecdsa
    IdentityFile /Users/someone/.ssh/id_rsa
    StrictHostKeyChecking no
    User someone
`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := RenderSSHConfig(SSHConfigData{
				HomeDir:     "/Users/someone",
				UseKeychain: tt.useKeychain,
				User:        "someone",
			})
			if err != nil {
				t.Fatalf("RenderSSHConfig returned an error: %v", err)
			}

			if got != tt.want {
				t.Errorf("RenderSSHConfig =\n%s\nwant\n%s", got, tt.want)
			}
		})
	}
}

func TestRender_InvalidTemplate(t *testing.T) {
	if _, err := render("broken", "{{ .Unclosed", nil); err == nil {
		t.Error("render returned no error for a template that does not parse")
	}
}
