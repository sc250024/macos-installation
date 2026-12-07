package encryption

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"strings"
	"testing"
)

// testWorkFactor keeps scrypt cheap, so that the tests stay fast under the race detector.
const testWorkFactor = 10

const testPassword = "open sesame"

// decryptFunc decrypts ciphertext in one of the two ways Age offers.
type decryptFunc func(cipher Age, ciphertext []byte, password string) ([]byte, error)

// decryptFuncs holds both ways of decrypting, which have to behave alike.
var decryptFuncs = map[string]decryptFunc{
	"Decrypt":   decryptStream,
	"DecryptAt": decryptAt,
}

// encrypt returns plaintext encrypted with testPassword.
func encrypt(t *testing.T, cipher Age, plaintext []byte) []byte {
	t.Helper()

	var ciphertext bytes.Buffer

	writer, err := cipher.Encrypt(&ciphertext, testPassword)
	if err != nil {
		t.Fatalf("Encrypt returned an error: %v", err)
	}

	if _, err := writer.Write(plaintext); err != nil {
		t.Fatalf("write plaintext: %v", err)
	}

	if err := writer.Close(); err != nil {
		t.Fatalf("finish ciphertext: %v", err)
	}

	return ciphertext.Bytes()
}

// decryptStream decrypts ciphertext front to back.
func decryptStream(cipher Age, ciphertext []byte, password string) ([]byte, error) {
	reader, err := cipher.Decrypt(bytes.NewReader(ciphertext), password)
	if err != nil {
		return nil, err
	}

	return readAll(reader)
}

// decryptAt decrypts ciphertext through the reader that allows reading out of order.
func decryptAt(cipher Age, ciphertext []byte, password string) ([]byte, error) {
	reader, size, err := cipher.DecryptAt(bytes.NewReader(ciphertext), int64(len(ciphertext)), password)
	if err != nil {
		return nil, err
	}

	return readAll(io.NewSectionReader(reader, 0, size))
}

// readAll returns everything that reader yields.
func readAll(reader io.Reader) ([]byte, error) {
	data, err := io.ReadAll(reader)
	if err != nil {
		return nil, fmt.Errorf("read plaintext: %w", err)
	}

	return data, nil
}

func TestAge_EncryptDecrypt(t *testing.T) {
	cipher := Age{WorkFactor: testWorkFactor}

	plaintexts := map[string][]byte{
		"empty": {},
		"short": []byte("the contents of a backup archive"),
		// age encrypts in chunks of 64 KiB, so this spans several of them.
		"several chunks": []byte(strings.Repeat("0123456789abcdef", 12_500)),
	}

	for name, plaintext := range plaintexts {
		ciphertext := encrypt(t, cipher, plaintext)

		if len(plaintext) > 0 && bytes.Contains(ciphertext, plaintext[:16]) {
			t.Errorf("%s: the ciphertext contains the plaintext", name)
		}

		if !cipher.IsEncrypted(ciphertext) {
			t.Errorf("%s: IsEncrypted does not recognize what Encrypt produced", name)
		}

		for how, decrypt := range decryptFuncs {
			decrypted, err := decrypt(cipher, ciphertext, testPassword)
			if err != nil {
				t.Fatalf("%s: %s returned an error: %v", name, how, err)
			}

			if !bytes.Equal(decrypted, plaintext) {
				t.Errorf("%s: %s returned %d bytes that differ from the %d that were encrypted",
					name, how, len(decrypted), len(plaintext))
			}
		}
	}
}

func TestAge_DecryptAtReadsOutOfOrder(t *testing.T) {
	cipher := Age{WorkFactor: testWorkFactor}
	plaintext := []byte(strings.Repeat("0123456789abcdef", 12_500))

	ciphertext := encrypt(t, cipher, plaintext)

	reader, size, err := cipher.DecryptAt(bytes.NewReader(ciphertext), int64(len(ciphertext)), testPassword)
	if err != nil {
		t.Fatalf("DecryptAt returned an error: %v", err)
	}

	if size != int64(len(plaintext)) {
		t.Errorf("DecryptAt size = %d, want %d", size, len(plaintext))
	}

	// The second read lies in an earlier chunk than the first.
	for _, offset := range []int64{150_000, 10} {
		got := make([]byte, 32)
		if _, err := reader.ReadAt(got, offset); err != nil {
			t.Fatalf("ReadAt(%d) returned an error: %v", offset, err)
		}

		if want := plaintext[offset : offset+32]; !bytes.Equal(got, want) {
			t.Errorf("ReadAt(%d) = %q, want %q", offset, got, want)
		}
	}
}

func TestAge_DecryptWrongPassword(t *testing.T) {
	cipher := Age{WorkFactor: testWorkFactor}
	ciphertext := encrypt(t, cipher, []byte("secret"))

	for how, decrypt := range decryptFuncs {
		if _, err := decrypt(cipher, ciphertext, "not the password"); !errors.Is(err, ErrIncorrectPassword) {
			t.Errorf("%s error = %v, want %v", how, err, ErrIncorrectPassword)
		}
	}
}

func TestAge_DecryptTamperedData(t *testing.T) {
	cipher := Age{WorkFactor: testWorkFactor}
	plaintext := []byte(strings.Repeat("0123456789abcdef", 12_500))

	// Flipping a bit in the payload must be detected rather than decrypted,
	// whether it is in the last chunk or in one before it.
	for _, fromEnd := range []int{1, 100_000} {
		ciphertext := encrypt(t, cipher, plaintext)
		ciphertext[len(ciphertext)-fromEnd] ^= 0x01

		for how, decrypt := range decryptFuncs {
			if _, err := decrypt(cipher, ciphertext, testPassword); err == nil {
				t.Errorf("%s returned no error for data tampered with %d bytes from its end", how, fromEnd)
			}
		}
	}
}

func TestAge_DecryptTruncatedData(t *testing.T) {
	cipher := Age{WorkFactor: testWorkFactor}

	ciphertext := encrypt(t, cipher, []byte(strings.Repeat("0123456789abcdef", 12_500)))
	ciphertext = ciphertext[:len(ciphertext)-70_000]

	for how, decrypt := range decryptFuncs {
		if _, err := decrypt(cipher, ciphertext, testPassword); err == nil {
			t.Errorf("%s returned no error for data that was cut short", how)
		}
	}
}

func TestAge_Errors(t *testing.T) {
	cipher := Age{WorkFactor: testWorkFactor}
	encrypted := encrypt(t, cipher, []byte("secret"))

	t.Run("encrypt without a password", func(t *testing.T) {
		if _, err := cipher.Encrypt(io.Discard, ""); !errors.Is(err, ErrEmptyPassword) {
			t.Errorf("Encrypt error = %v, want %v", err, ErrEmptyPassword)
		}
	})

	tests := []struct {
		name       string
		ciphertext []byte
		password   string
		wantErr    error
	}{
		{name: "decrypt without a password", ciphertext: encrypted, password: "", wantErr: ErrEmptyPassword},
		{
			name:       "decrypt what is not encrypted",
			ciphertext: []byte("plain data"),
			password:   testPassword,
			wantErr:    ErrNotEncrypted,
		},
		{
			name:       "decrypt what is shorter than a header",
			ciphertext: []byte("age"),
			password:   testPassword,
			wantErr:    ErrNotEncrypted,
		},
		{name: "decrypt nothing", ciphertext: nil, password: testPassword, wantErr: ErrNotEncrypted},
	}

	for _, tt := range tests {
		for how, decrypt := range decryptFuncs {
			t.Run(tt.name+" with "+how, func(t *testing.T) {
				if _, err := decrypt(cipher, tt.ciphertext, tt.password); !errors.Is(err, tt.wantErr) {
					t.Errorf("error = %v, want %v", err, tt.wantErr)
				}
			})
		}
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

func TestReadHeader(t *testing.T) {
	encrypted := encrypt(t, Age{WorkFactor: testWorkFactor}, []byte("secret"))

	tests := []struct {
		name          string
		data          []byte
		wantLength    int
		wantEncrypted bool
	}{
		{name: "encrypted file", data: encrypted, wantLength: HeaderLength, wantEncrypted: true},
		{name: "zip archive", data: []byte("PK\x03\x04 and the rest of a long archive"), wantLength: HeaderLength},
		{name: "shorter than a header", data: []byte("PK"), wantLength: 2},
		{name: "empty", data: nil, wantLength: 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			header, err := ReadHeader(bytes.NewReader(tt.data))
			if err != nil {
				t.Fatalf("ReadHeader returned an error: %v", err)
			}

			if len(header) != tt.wantLength {
				t.Errorf("ReadHeader returned %d bytes, want %d", len(header), tt.wantLength)
			}

			if got := IsEncrypted(header); got != tt.wantEncrypted {
				t.Errorf("IsEncrypted = %t, want %t", got, tt.wantEncrypted)
			}
		})
	}
}

func TestNew_UsesDefaultWorkFactor(t *testing.T) {
	if cipher := New(); cipher.WorkFactor != 0 {
		t.Errorf("New().WorkFactor = %d, want 0 so the library default applies", cipher.WorkFactor)
	}
}
