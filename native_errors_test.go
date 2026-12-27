package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestNativeErrorsAndConversions(t *testing.T) {
	source, err := os.ReadFile("tests/native_errors.nox")
	if err != nil {
		t.Fatal(err)
	}
	program, err := Parse(string(source), "tests/native_errors.nox")
	if err != nil {
		t.Fatal(err)
	}
	binary := filepath.Join(t.TempDir(), "native-errors")
	if err := buildC(program, binary); err != nil {
		t.Fatal(err)
	}
	output, err := exec.Command(binary).CombinedOutput()
	if err != nil {
		t.Fatalf("native error program failed: %v\n%s", err, output)
	}
	if got := strings.TrimSpace(string(output)); got != "conversion caught\nthrow caught" {
		t.Fatalf("native output mismatch: got %q", got)
	}
}
