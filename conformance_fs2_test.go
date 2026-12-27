package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestConformanceFsExtras(t *testing.T) {
	dir := t.TempDir()
	src := `owner main
import c all
import c fs
f"main" paras() {
  var d = "` + filepath.Join(dir, "sub") + `"
  fs.mkdir(d)
  io.print(fs.is_dir(d))
  fs.write("` + filepath.Join(dir, "sub", "a.txt") + `","ok")
  var items = fs.list_dir(d)
  io.print(length_of(items))
  fs.remove("` + filepath.Join(dir, "sub", "a.txt") + `")
  io.print(fs.exists("` + filepath.Join(dir, "sub", "a.txt") + `"))
}
main()`
	out := mustRun(t, src)
	if !strings.Contains(out, "true") || !strings.Contains(out, "1") || !strings.Contains(out, "false") { t.Fatal(out) }
	_ = os.Args
}
