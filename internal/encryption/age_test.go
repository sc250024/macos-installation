package encryption

import (
	"bytes"
	"errors"
	"testing"
)

// testWorkFactor keeps scrypt cheap, so that the tests stay fast under the race detector.
const testWorkFactor = 10

const testPassword = "open sesame"

func TestAge_EncryptDecrypt(t *testing.T) {
	cipher := Age{WorkFactor: testWorkFactor}
	plaintext := []byte("the contents of a backup archive")

	ciphertext, err := cipher.Encrypt(plaintext, testPassword)
	if err != nil {
		t.Fatalf("Encrypt returned an error: %v", err)
	}

	if bytes.Contains(ciphertext, plaintext) {
		t.Error("the ciphertext contains the plaintext")
	}

	if !cipher.IsEncrypted(ciphertext) {
		t.Error("IsEncrypted does not recognize what Encrypt produced")
	}

	decrypted, err := cipher.Decrypt(ciphertext, testPassword)
	if err != nil {
		t.Fatalf("Decrypt returned an error: %v", err)
	}

	if !bytes.Equal(decrypted, plaintext) {
		t.Errorf("Decrypt = %q, want %q", decrypted, plaintext)
	}
}

func TestAge_DecryptWrongPassword(t *testing.T) {
	cipher := Age{WorkFactor: testWorkFactor}

	ciphertext, err := cipher.Encrypt([]byte("secret"), testPassword)
	if err != nil {
		t.Fatalf("Encrypt returned an error: %v", err)
	}

	if _, err := cipher.Decrypt(ciphertext, "not the password"); !errors.Is(err, ErrIncorrectPassword) {
		t.Errorf("Decrypt error = %v, want %v", err, ErrIncorrectPassword)
	}
}

func TestAge_DecryptTamperedData(t *testing.T) {
	cipher := Age{WorkFactor: testWorkFactor}

	ciphertext, err := cipher.Encrypt([]byte("secret"), testPassword)
	if err != nil {
		t.Fatalf("Encrypt returned an error: %v", err)
	}

	// Flipping a bit in the payload must be detected rather than decrypted.
	ciphertext[len(ciphertext)-1] ^= 0x01

	if _, err := cipher.Decrypt(ciphertext, testPassword); err == nil {
		t.Error("Decrypt returned no error for tampered data")
	}
}

func TestAge_Errors(t *testing.T) {
	cipher := Age{WorkFactor: testWorkFactor}

	encrypted, err := cipher.Encrypt([]byte("secret"), testPassword)
	if err != nil {
		t.Fatalf("Encrypt returned an error: %v", err)
	}

	tests := []struct {
		name    string
		run     func() error
		wantErr error
	}{
		{
			name: "encrypt without a password",
			run: func() error {
				_, err := cipher.Encrypt([]byte("secret"), "")

				return err
			},
			wantErr: ErrEmptyPassword,
		},
		{
			name: "decrypt without a password",
			run: func() error {
				_, err := cipher.Decrypt(encrypted, "")

				return err
			},
			wantErr: ErrEmptyPassword,
		},
		{
			name: "encrypt what is already encrypted",
			run: func() error {
				_, err := cipher.Encrypt(encrypted, testPassword)

				return err
			},
			wantErr: ErrAlreadyEncrypted,
		},
		{
			name: "decrypt what is not encrypted",
			run: func() error {
				_, err := cipher.Decrypt([]byte("plain data"), testPassword)

				return err
			},
			wantErr: ErrNotEncrypted,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.run(); !errors.Is(err, tt.wantErr) {
				t.Errorf("error = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestIsEncrypted(t *testing.T) {
	tests := []struct {
		name string
		data []byte
		want bool
	}{
		{name: "age header", data: []byte("age-encryption.org/v1\n-> scrypt"), want: true},
		{name: "zip archive", data: []byte("PK\x03\x04"), want: false},
		{name: "empty", data: nil, want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsEncrypted(tt.data); got != tt.want {
				t.Errorf("IsEncrypted = %t, want %t", got, tt.want)
			}
		})
	}
}

func TestNew_UsesDefaultWorkFactor(t *testing.T) {
	if cipher := New(); cipher.WorkFactor != 0 {
		t.Errorf("New().WorkFactor = %d, want 0 so the library default applies", cipher.WorkFactor)
	}
}
