package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDependencyCommands(t *testing.T) {
	dir := t.TempDir()
	manifestPath := filepath.Join(dir, "nox.toml")
	lockPath := filepath.Join(dir, "nox.lock")
	if err := os.WriteFile(manifestPath, []byte(`[package]
name = "demo"
version = "0.1.0"
entry = "main.nox"

[dependencies]
`), 0600); err != nil {
		t.Fatal(err)
	}
	if err := addDependency(manifestPath, "telemetry", "^2.0"); err != nil {
		t.Fatal(err)
	}
	manifest, err := ParseManifest(manifestPath)
	if err != nil || manifest.Dependencies["telemetry"] != "^2.0" {
		t.Fatalf("dependency was not added: %#v %v", manifest, err)
	}
	if err := writeLockfile(manifestPath, lockPath, false); err != nil {
		t.Fatal(err)
	}
	if err := verifyLockfile(manifestPath, lockPath); err != nil {
		t.Fatal(err)
	}
	lock, err := os.ReadFile(lockPath)
	if err != nil || !strings.Contains(string(lock), `telemetry = "^2.0"`) {
		t.Fatalf("lockfile was not written: %s %v", lock, err)
	}
	if err := removeDependency(manifestPath, "telemetry"); err != nil {
		t.Fatal(err)
	}
	manifest, err = ParseManifest(manifestPath)
	if err != nil || len(manifest.Dependencies) != 0 {
		t.Fatalf("dependency was not removed: %#v %v", manifest, err)
	}
}

func TestDependencyConstraintValidation(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "nox.toml")
	if err := os.WriteFile(path, []byte(`[package]
name = "demo"
version = "0.1.0"

[dependencies]
good = "^2.1"
`), 0600); err != nil {
		t.Fatal(err)
	}
	if err := validateDependencies(path); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	data = append(data, []byte("bad = \"latest\"\n")...)
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	if err := validateDependencies(path); err == nil {
		t.Fatal("invalid dependency constraint was accepted")
	}
}

func TestPackageNameSandbox(t *testing.T) {
	for _, name := range []string{"../escape", "a/b", `a\b`, ""} {
		if err := validatePackageName(name); err == nil {
			t.Fatalf("unsafe package name accepted: %q", name)
		}
	}
	if err := validatePackageName("safe-package_1"); err != nil {
		t.Fatal(err)
	}
}
