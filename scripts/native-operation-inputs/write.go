package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
)

// write writes a generated file, or with --check fails where it isn't what
// the source gives.
func write(path string, value any) {
	encoded, err := json.MarshalIndent(value, "", " ")
	if err != nil {
		fail(err)
	}
	output := append(encoded, '\n')
	if slices.Contains(os.Args[1:], "--check") {
		if written, err := os.ReadFile(path); err != nil || !bytes.Equal(written, output) {
			fail(fmt.Errorf("stale generated output: %s (go run ./scripts/native-operation-inputs)", path))
		}
		return
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		fail(err)
	}
	if err := os.WriteFile(path, output, 0o644); err != nil {
		fail(err)
	}
}
