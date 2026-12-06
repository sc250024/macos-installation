package prompt

import (
	"errors"
	"slices"
	"testing"
)

var errRead = errors.New("read failed")

// fakeReader answers each prompt with the next of its canned answers.
type fakeReader struct {
	interactive bool
	answers     []string
	err         error
	labels      []string
}

func (f *fakeReader) IsInteractive() bool {
	return f.interactive
}

func (f *fakeReader) ReadPassword(label string) (string, error) {
	f.labels = append(f.labels, label)

	if f.err != nil {
		return "", f.err
	}

	answer := f.answers[0]
	f.answers = f.answers[1:]

	return answer, nil
}

func TestPassword(t *testing.T) {
	tests := []struct {
		name       string
		reader     *fakeReader
		confirm    bool
		want       string
		wantErr    error
		wantLabels []string
	}{
		{
			name:       "without confirmation",
			reader:     &fakeReader{interactive: true, answers: []string{"secret"}},
			want:       "secret",
			wantLabels: []string{"Password: "},
		},
		{
			name:       "with matching confirmation",
			reader:     &fakeReader{interactive: true, answers: []string{"secret", "secret"}},
			confirm:    true,
			want:       "secret",
			wantLabels: []string{"Password: ", "Repeat for confirmation: "},
		},
		{
			name:       "with differing confirmation",
			reader:     &fakeReader{interactive: true, answers: []string{"secret", "typo"}},
			confirm:    true,
			wantErr:    ErrPasswordMismatch,
			wantLabels: []string{"Password: ", "Repeat for confirmation: "},
		},
		{
			name:       "empty answer is not confirmed",
			reader:     &fakeReader{interactive: true, answers: []string{""}},
			confirm:    true,
			want:       "",
			wantLabels: []string{"Password: "},
		},
		{
			name:    "not a terminal",
			reader:  &fakeReader{interactive: false},
			wantErr: ErrNotATerminal,
		},
		{
			name:       "read failure",
			reader:     &fakeReader{interactive: true, err: errRead},
			wantErr:    errRead,
			wantLabels: []string{"Password: "},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Password(tt.reader, "Password", tt.confirm)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Password error = %v, want %v", err, tt.wantErr)
			}

			if got != tt.want {
				t.Errorf("Password = %q, want %q", got, tt.want)
			}

			if !slices.Equal(tt.reader.labels, tt.wantLabels) {
				t.Errorf("labels shown = %q, want %q", tt.reader.labels, tt.wantLabels)
			}
		})
	}
}

// TestTerminal_NotInteractiveUnderTest relies on the test runner never attaching
// a terminal to standard input.
func TestTerminal_NotInteractiveUnderTest(t *testing.T) {
	terminal := Terminal{}

	if terminal.IsInteractive() {
		t.Skip("standard input is a terminal")
	}

	if _, err := Password(terminal, "Password", false); !errors.Is(err, ErrNotATerminal) {
		t.Errorf("Password error = %v, want %v", err, ErrNotATerminal)
	}
}
