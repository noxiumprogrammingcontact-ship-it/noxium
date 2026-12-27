package main

import (
	"strings"
	"testing"
)

func TestConformanceAssertAndAliases(t *testing.T) {
	out := mustRun(t, `owner main
import c all
f"main" paras() {
  assert(true)
  io.print(len([1,2,3]))
  io.print(typeof("hi"))
  io.print(int("42") + 1)
}
main()
`)
	for _, want := range []string{"3", "string", "43"} {
		if !strings.Contains(out, want) { t.Fatalf("missing %q in %s", want, out) }
	}
	bad := mustFail(t, `owner main
import c all
f"main" paras() { assert(false, "nope") }
main()
`)
	if !strings.Contains(bad, "nope") { t.Fatal(bad) }
}

func TestConformanceProcessRun(t *testing.T) {
	out := mustRun(t, `owner main
import c all
import c process
f"main" paras() {
  var out = process.run("echo hello")
  io.print(trim_text(out))
}
main()
`)
	if !strings.Contains(out, "hello") { t.Fatal(out) }
}
