package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestNativeInterpreterCompatibility(t *testing.T) {
	sourcePath := "tests/native_modules.nox"
	source, err := os.ReadFile(sourcePath)
	if err != nil {
		t.Fatal(err)
	}
	program, err := Parse(string(source), sourcePath)
	if err != nil {
		t.Fatal(err)
	}

	dir := t.TempDir()
	binary := filepath.Join(dir, "native-modules")
	if err := buildC(program, binary); err != nil {
		t.Fatal(err)
	}
	nativeOutput, err := exec.Command(binary).CombinedOutput()
	if err != nil {
		t.Fatalf("native program failed: %v\n%s", err, nativeOutput)
	}

	interpreterOutput, err := exec.Command("go", "run", ".", "run", sourcePath).CombinedOutput()
	if err != nil {
		t.Fatalf("interpreter program failed: %v\n%s", err, interpreterOutput)
	}
	native := strings.TrimSpace(string(nativeOutput))
	interpreted := strings.TrimSpace(string(interpreterOutput))
	if native != interpreted {
		t.Fatalf("native/interpreter mismatch:\nnative:\n%s\ninterpreter:\n%s",
			native, interpreted)
	}
}
