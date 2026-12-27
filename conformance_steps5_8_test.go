package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestConformanceRuntimeSemantics(t *testing.T) {
	out := mustRun(t, `owner main
import c all
f"main" paras() {
  if 0 { io.print("bad") } else { io.print("zero-false") }
  if "" { io.print("bad") } else { io.print("empty-false") }
  if 1 { io.print("one-true") }
  var a = [1,2]
  var b = append_to_list(a, 3)
  io.print(length_of(a))
  io.print(length_of(b))
}
main()
`)
	for _, want := range []string{"zero-false", "empty-false", "one-true", "2", "3"} {
		if !strings.Contains(out, want) { t.Fatalf("missing %q in %s", want, out) }
	}
}

func TestConformanceModulesEnvFsJson(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "main.nox")
	p := filepath.Join(dir, "x.txt")
	src := `owner main
import c all
import c env
import c process
import c fs
import c json
import c noxmap
f"main" paras() {
  env.set("NOX_TEST", "ok")
  io.print(env.get("NOX_TEST"))
  fs.write("` + p + `", "hi")
  io.print(fs.exists("` + p + `"))
  var m = noxmap.make("a", 1)
  io.print(json.encode(m))
  io.print(process.cwd() != "")
}
main()
`
	if err := os.WriteFile(file, []byte(src), 0644); err != nil { t.Fatal(err) }
	cmd := exec.Command("go", "run", ".", "run", file)
	outBytes, err := cmd.CombinedOutput()
	out := string(outBytes)
	if err != nil { t.Fatalf("%v\n%s", err, out) }
	for _, want := range []string{"ok", "true", "\"a\""} {
		if !strings.Contains(out, want) { t.Fatalf("missing %q in %s", want, out) }
	}
}
