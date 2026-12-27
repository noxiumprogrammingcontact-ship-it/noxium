package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestNativePrimitiveExpressions(t *testing.T) {
	cc, err := exec.LookPath("cc")
	if err != nil {
		t.Skip("cc is not installed")
	}
	source, err := os.ReadFile("tests/native_expression.nox")
	if err != nil {
		t.Fatal(err)
	}
	program, err := Parse(string(source), "tests/native_expression.nox")
	if err != nil {
		t.Fatal(err)
	}
	binary := filepath.Join(t.TempDir(), "native-expression")
	if err := buildC(program, binary); err != nil {
		t.Fatal(err)
	}
	// buildC selects the compiler internally; this lookup makes the test
	// failure explicit if the environment changes between setup and build.
	if _, err := exec.LookPath(cc); err != nil {
		t.Fatal(err)
	}
	output, err := exec.Command(binary).CombinedOutput()
	if err != nil {
		t.Fatalf("native expression program failed: %v\n%s", err, output)
	}
	got := strings.TrimSpace(string(output))
	want := "total=\n22\ndifference=\n18"
	if got != want {
		t.Fatalf("native output mismatch: got %q want %q", got, want)
	}
}
