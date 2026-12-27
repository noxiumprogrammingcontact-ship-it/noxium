package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestInterpolationUnknownNameErrors(t *testing.T) {
	e := NewEval()
	_, err := e.evalExpr(&StringLit{Text: "hi {missing_name}"}, e.Globals)
	if err == nil {
		t.Fatal("expected interpolation error for unknown name")
	}
	if !strings.Contains(err.Error(), "interpolation error") {
		t.Fatalf("expected interpolation error, got: %v", err)
	}
}

func TestInterpolationEscapedBraces(t *testing.T) {
	e := NewEval()
	v, err := e.evalExpr(&StringLit{Text: "literal {{ok}}"}, e.Globals)
	if err != nil {
		t.Fatal(err)
	}
	if sval(v) != "literal {ok}" {
		t.Fatalf("got %q", sval(v))
	}
}

func TestInterpolationRuntimeErrorPropagates(t *testing.T) {
	src := "owner main\nimport c all\nf\"main\" paras() {\n    io.print(\"hi {missing}\")\n}\nmain()\n"
	dir := t.TempDir()
	path := filepath.Join(dir, "bad.nox")
	if err := os.WriteFile(path, []byte(src), 0644); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(noxBin(), "run", path)
	out, err := cmd.CombinedOutput()
	if err == nil {
		t.Fatalf("expected run to fail, got: %s", out)
	}
	if !strings.Contains(string(out), "interpolation error") {
		t.Fatalf("expected interpolation error message, got: %s", out)
	}
}

func TestParserMalformedInputDoesNotPanic(t *testing.T) {
	inputs := []string{
		"f\"x\" paras( {",
		"var = 1",
		"if { io.print(\"x\") }",
		"for i in {",
		"\"unterminated",
		"struct {",
		"import ",
		"f\"main\" paras() { attempt { } handle err { ",
	}
	for _, src := range inputs {
		func() {
			defer func() {
				if r := recover(); r != nil {
					t.Fatalf("parser panicked on %q: %v", src, r)
				}
			}()
			_, _ = Parse(src, "<bad>")
		}()
	}
}
