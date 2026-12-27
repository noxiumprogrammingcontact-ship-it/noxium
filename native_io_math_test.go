package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestNativeIOMath(t *testing.T) {
	source, err := os.ReadFile("tests/native_io_math.nox")
	if err != nil {
		t.Fatal(err)
	}
	program, err := Parse(string(source), "tests/native_io_math.nox")
	if err != nil {
		t.Fatal(err)
	}
	binary := filepath.Join(t.TempDir(), "native-io-math")
	if err := buildC(program, binary); err != nil {
		t.Fatal(err)
	}
	output, err := exec.Command(binary).CombinedOutput()
	if err != nil {
		t.Fatalf("native io/math program failed: %v\n%s", err, output)
	}
	got := strings.TrimSpace(string(output))
	want := "io: ready\n9\n256\n7\n4\n5\n3\n8"
	if got != want {
		t.Fatalf("native output mismatch: got %q want %q", got, want)
	}
}
