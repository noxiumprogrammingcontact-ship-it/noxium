package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestFsAndJsonModules(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "main.nox")
	code := `owner main
import c all
f"main" paras() {
    var p = "` + filepath.Join(dir, "a.txt") + `"
    fs.write(p, "hi")
    io.print(fs.exists(p))
    io.print(fs.read(p))
    var j = json.encode({"a": 1})
    io.print(text_contains(j, "\"a\""))
}
main()
`
	if err := os.WriteFile(src, []byte(code), 0644); err != nil { t.Fatal(err) }
	out, err := exec.Command(noxBin(), "run", src).CombinedOutput()
	if err != nil { t.Fatalf("%v\n%s", err, out) }
	got := strings.TrimSpace(string(out))
	if !strings.Contains(got, "true") || !strings.Contains(got, "hi") {
		t.Fatalf("unexpected output: %s", got)
	}
}
