package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func runNox(t *testing.T, src string) (string, error) {
	t.Helper()
	dir := t.TempDir()
	file := filepath.Join(dir, "main.nox")
	if err := os.WriteFile(file, []byte(src), 0644); err != nil { t.Fatal(err) }
	cmd := exec.Command("go", "run", ".", "run", file)
	out, err := cmd.CombinedOutput()
	return string(out), err
}

func mustRun(t *testing.T, src string) string {
	t.Helper()
	out, err := runNox(t, src)
	if err != nil { t.Fatalf("unexpected error: %v\n%s", err, out) }
	return out
}

func mustFail(t *testing.T, src string) string {
	t.Helper()
	out, err := runNox(t, src)
	if err == nil { t.Fatalf("expected error, got success:\n%s", out) }
	return out
}

func TestConformanceInterpolation(t *testing.T) {
	out := mustRun(t, "owner main\nimport c all\nf\"main\" paras(){ var name=\"Nova\"; io.print(\"hi {name}\") }\nmain()\n")
	if !strings.Contains(out, "hi Nova") { t.Fatal(out) }
	out = mustRun(t, "owner main\nimport c all\nf\"main\" paras(){ io.print(\"{{ok}}\") }\nmain()\n")
	if !strings.Contains(out, "{ok}") { t.Fatal(out) }
	bad := mustFail(t, "owner main\nimport c all\nf\"main\" paras(){ io.print(\"{missing}\") }\nmain()\n")
	if !strings.Contains(strings.ToLower(bad), "interpolation") { t.Fatal(bad) }
}

func TestConformanceControlFlow(t *testing.T) {
	src := `owner main
import c all
f"main" paras() {
  var x = 0
  if false { x = 1 } elif true { x = 2 } else { x = 3 }
  io.print(x)
  var i = 0
  var sum = 0
  while i < 3 { sum = sum + i  i = i + 1 }
  io.print(sum)
  for n in [1,2,3] { if n == 2 { continue } if n == 3 { break } io.print(n) }
}
main()
`
	out := mustRun(t, src)
	if !strings.Contains(out, "2") || !strings.Contains(out, "3") || !strings.Contains(out, "1") { t.Fatal(out) }
}

func TestConformanceFunctionsAndStructs(t *testing.T) {
	src := `owner main
import c all
struct Person { name age }
f"greet" paras(p) return[string] { return "hi {p.name}" }
f"main" paras() {
  var p = Person{name:"Nova", age:21}
  io.print(greet(p))
  p.age = 22
  io.print(p.age)
}
main()
`
	out := mustRun(t, src)
	if !strings.Contains(out, "hi Nova") || !strings.Contains(out, "22") { t.Fatal(out) }
}

func TestConformanceMapsAndLists(t *testing.T) {
	src := `owner main
import c all
f"main" paras() {
  var xs = [1,2,3]
  io.print(length_of(xs))
  io.print(xs[0])
  var m = {"a": 1}
  m["b"] = 2
  io.print(m["b"])
  io.print(has_key(m, "a"))
}
main()
`
	out := mustRun(t, src)
	for _, want := range []string{"3", "1", "2", "true"} {
		if !strings.Contains(out, want) { t.Fatalf("missing %s in %s", want, out) }
	}
}

func TestConformanceErrors(t *testing.T) {
	src := `owner main
import c all
f"main" paras() {
  attempt { throw "boom" } handle err { io.print(err) }
}
main()
`
	out := mustRun(t, src)
	if !strings.Contains(out, "boom") { t.Fatal(out) }
}

func TestConformanceTypes(t *testing.T) {
	bad := mustFail(t, "owner main\nimport c all\nf\"main\" paras() const[x int] { x = 1  x = \"oops\" }\nmain()\n")
	if !strings.Contains(strings.ToLower(bad), "type") { t.Fatal(bad) }
}
