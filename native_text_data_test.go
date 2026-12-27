package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestNativeTextAndData(t *testing.T) {
	source, err := os.ReadFile("tests/native_text_data.nox")
	if err != nil {
		t.Fatal(err)
	}
	program, err := Parse(string(source), "tests/native_text_data.nox")
	if err != nil {
		t.Fatal(err)
	}
	binary := filepath.Join(t.TempDir(), "native-text-data")
	if err := buildC(program, binary); err != nil {
		t.Fatal(err)
	}
	output, err := exec.Command(binary).CombinedOutput()
	if err != nil {
		t.Fatalf("native text/data program failed: %v\n%s", err, output)
	}
	got := strings.TrimSpace(string(output))
	want := "3\nNOXIUM\n6\n2\nready"
	if got != want {
		t.Fatalf("native output mismatch: got %q want %q", got, want)
	}
}
