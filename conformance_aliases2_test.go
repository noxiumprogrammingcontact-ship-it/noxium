package main

import (
	"strings"
	"testing"
)

func TestConformanceAliases2(t *testing.T) {
	out := mustRun(t, `owner main
import c all
f"main" paras() {
  assert(starts_with("hello","he") == true)
  assert(ends_with("hello","lo") == true)
  assert(contains("hello","ell") == true)
  assert(upper("ab") == "AB")
  assert(lower("AB") == "ab")
  assert(trim(" x ") == "x")
  assert(len(split("a,b", ",")) == 2)
  assert(join("-", ["a","b"]) == "a-b")
  assert(replace("a-b","-","_") == "a_b")
  var xs = [1]
  xs = push(xs, 2)
  assert(size(xs) == 2)
  io.print("ok")
}
main()`)
	if !strings.Contains(out, "ok") { t.Fatal(out) }
}
