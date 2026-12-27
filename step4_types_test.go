package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestTypedCollections(t *testing.T) {
	if err := checkType([]Value{int64(1), int64(2)}, "list[int]"); err != nil {
		t.Fatal(err)
	}
	if err := checkType([]Value{"a", "b"}, "list of text"); err != nil {
		t.Fatal(err)
	}
	if err := checkType([]Value{int64(1)}, "list of text"); err == nil {
		t.Fatal("expected error")
	}
	m := map[string]Value{"a": int64(1)}
	if err := checkType(m, "map[string,int]"); err != nil {
		t.Fatal(err)
	}
	if err := checkType(m, "table of text to whole number"); err != nil {
		t.Fatal(err)
	}
}

func TestTypedLocalReassignmentEnforced(t *testing.T) {
	src := `owner main
import c all
f"main" paras() const[x int] {
    x = 1
    x = "oops"
}
main()
`
	dir := t.TempDir()
	path := filepath.Join(dir, "bad.nox")
	if err := os.WriteFile(path, []byte(src), 0644); err != nil { t.Fatal(err) }
	out, err := exec.Command(noxBin(), "run", path).CombinedOutput()
	if err == nil { t.Fatalf("expected error, got: %s", out) }
	if !strings.Contains(strings.ToLower(string(out)), "type") { t.Fatalf("expected type error, got: %s", out) }
}
