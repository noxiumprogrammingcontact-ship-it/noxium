package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestNativeFunctionsAndReturns(t *testing.T) {
	source, err := os.ReadFile("tests/native_functions.nox")
	if err != nil {
		t.Fatal(err)
	}
	program, err := Parse(string(source), "tests/native_functions.nox")
	if err != nil {
		t.Fatal(err)
	}
	binary := filepath.Join(t.TempDir(), "native-functions")
	if err := buildC(program, binary); err != nil {
		t.Fatal(err)
	}
	output, err := exec.Command(binary).CombinedOutput()
	if err != nil {
		t.Fatalf("native function program failed: %v\n%s", err, output)
	}
	got := strings.TrimSpace(string(output))
	want := "21\nabove limit"
	if got != want {
		t.Fatalf("native output mismatch: got %q want %q", got, want)
	}
}
