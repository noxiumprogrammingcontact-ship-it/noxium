package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestNativeControlFlow(t *testing.T) {
	source, err := os.ReadFile("tests/native_control.nox")
	if err != nil {
		t.Fatal(err)
	}
	program, err := Parse(string(source), "tests/native_control.nox")
	if err != nil {
		t.Fatal(err)
	}
	binary := filepath.Join(t.TempDir(), "native-control")
	if err := buildC(program, binary); err != nil {
		t.Fatal(err)
	}
	output, err := exec.Command(binary).CombinedOutput()
	if err != nil {
		t.Fatalf("native control program failed: %v\n%s", err, output)
	}
	if got := strings.TrimSpace(string(output)); got != "7" {
		t.Fatalf("native output mismatch: got %q want %q", got, "7")
	}
}
