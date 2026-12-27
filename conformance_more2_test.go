package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestConformanceStdlibBasics(t *testing.T) {
	out := mustRun(t, `owner main
import c all
f"main" paras() {
  assert(len("abc") == 3)
  assert(str(5) == "5")
  assert(int("9") == 9)
  assert(typeof(true) == "bool")
  assert(contains_item([1,2,3], 2) == true)
  assert(has_key({"a":1}, "a") == true)
  var xs = [1,2]
  xs = append_to_list(xs, 3)
  assert(length_of(xs) == 3)
  io.print("ok")
}
main()
`)
	if !strings.Contains(out, "ok") { t.Fatal(out) }
}

func TestConformanceFileJsonNoxmap(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "a.json")
	src := `owner main
import c all
import c fs
import c json
import c noxmap
f"main" paras() {
  var m = noxmap.make("name","nox")
  noxmap.set(m, "v", 1)
  assert(noxmap.get(m,"name") == "nox")
  assert(noxmap.has(m,"v") == true)
  fs.write("` + p + `", json.encode(m))
  var m2 = json.decode(fs.read("` + p + `"))
  assert(m2["name"] == "nox")
  io.print("ok")
}
main()`
	out := mustRun(t, src)
	if !strings.Contains(out, "ok") { t.Fatal(out) }
}

func TestConformanceErrorsAndTypes(t *testing.T) {
	bad := mustFail(t, `owner main
import c all
f"add" paras(a int, b int) return[int] { return a + b }
f"main" paras() { add("x", 2) }
main()`)
	if !strings.Contains(strings.ToLower(bad), "type") { t.Fatal(bad) }
}

func TestConformanceRunCheckFmt(t *testing.T) {
	dir := t.TempDir()
	f := filepath.Join(dir, "main.nox")
	src := "owner main\nimport c all\nf\"main\" paras() { io.print(\"hi\") }\nmain()\n"
	if err := os.WriteFile(f, []byte(src), 0644); err != nil { t.Fatal(err) }
	for _, args := range [][]string{{"check", f}, {"fmt", f}, {"run", f}} {
		cmd := exec.Command("go", append([]string{"run", "."}, args...)...)
		out, err := cmd.CombinedOutput()
		if err != nil { t.Fatalf("%v %s", err, out) }
	}
}
