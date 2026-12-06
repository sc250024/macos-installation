// Package manifest reads and writes the document that describes a backup archive.
package manifest

import (
	"encoding/json"
	"fmt"

	"github.com/sc250024/macos-installation/internal/constants"
)

// Marshal encodes the manifest as indented JSON. Map keys are written in sorted
// order, so the same manifest always produces the same bytes.
func Marshal(document *Manifest) ([]byte, error) {
	data, err := json.MarshalIndent(document, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("encode manifest: %w", err)
	}

	return append(data, '\n'), nil
}

// Parse decodes a manifest and checks that this version can restore from it.
func Parse(data []byte) (*Manifest, error) {
	var document Manifest

	if err := json.Unmarshal(data, &document); err != nil {
		return nil, fmt.Errorf("decode manifest: %w", err)
	}

	if document.SchemaVersion != constants.ManifestSchemaVersion {
		return nil, fmt.Errorf(
			"%w: got %d, want %d",
			ErrUnsupportedSchemaVersion, document.SchemaVersion, constants.ManifestSchemaVersion,
		)
	}

	for _, location := range document.Locations {
		if err := location.Validate(); err != nil {
			return nil, err
		}
	}

	return &document, nil
}
