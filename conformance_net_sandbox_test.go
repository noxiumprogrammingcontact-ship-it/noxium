package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestConformanceNetSandbox(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "main.nox")
	src := "owner main\nimport c all\nimport c net\nf\"main\" paras() { var s = http_server(\"127.0.0.1\", 18089) http_start(s) }\nmain()\n"
	if err := os.WriteFile(file, []byte(src), 0644); err != nil { t.Fatal(err) }
	cmd := exec.Command("go", "run", ".", "run", file)
	cmd.Env = append(os.Environ(), "NOX_ALLOW_NET=0")
	out, err := cmd.CombinedOutput()
	if err == nil { t.Fatalf("expected error, got: %s", out) }
	if !strings.Contains(strings.ToLower(string(out)), "disabled") { t.Fatalf("unexpected: %s", out) }
}
