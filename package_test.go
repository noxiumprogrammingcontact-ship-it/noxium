package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestParseManifest(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nox.toml")
	content := `[package]
name = "signal-app"
version = "1.2.3"
entry = "src/main.nox"

[dependencies]
telemetry = "^2.0"
`
	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
	manifest, err := ParseManifest(path)
	if err != nil {
		t.Fatal(err)
	}
	if manifest.Name != "signal-app" || manifest.Version != "1.2.3" ||
		manifest.Entry != "src/main.nox" ||
		manifest.Dependencies["telemetry"] != "^2.0" {
		t.Fatalf("unexpected manifest: %#v", manifest)
	}
}
