package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestConformanceImportsAndModules(t *testing.T) {
	out := mustRun(t, `owner main
import c all
import c noxmap
f"main" paras() {
  var m = noxmap.make("a", 1)
  io.print(noxmap.get(m, "a"))
}
main()
`)
	if !strings.Contains(out, "1") { t.Fatal(out) }
}

func TestConformanceUnknownNameErrors(t *testing.T) {
	bad := mustFail(t, "owner main\nimport c all\nf\"main\" paras(){ io.print(nope) }\nmain()\n")
	if strings.TrimSpace(bad) == "" { t.Fatal("expected error output") }
}

func TestConformanceFmtAndCheck(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "main.nox")
	src := "owner main  \nimport c all  \nf\"main\" paras() { io.print(\"hi\") }  \nmain()  \n"
	if err := os.WriteFile(file, []byte(src), 0644); err != nil { t.Fatal(err) }
	cmd := exec.Command("go", "run", ".", "fmt", file)
	if out, err := cmd.CombinedOutput(); err != nil { t.Fatalf("%v\n%s", err, out) }
	b, _ := os.ReadFile(file)
	if strings.Contains(string(b), "  \n") { t.Fatalf("not formatted: %q", string(b)) }
	cmd = exec.Command("go", "run", ".", "check", file)
	if out, err := cmd.CombinedOutput(); err != nil { t.Fatalf("%v\n%s", err, out) }
}

func TestConformanceNoxmapAndJson(t *testing.T) {
	out := mustRun(t, `owner main
import c all
import c noxmap
f"main" paras() {
  var m = noxmap.make("name", "Nova")
  io.print(json.encode(m))
}
main()
`)
	if !strings.Contains(out, "Nova") { t.Fatal(out) }
}
