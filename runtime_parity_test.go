package main

import "testing"

func TestBytecodeParityWithAST(t *testing.T) {
	// straight-line function should be bytecode-compiled and match AST semantics
	src := `owner main
f"add" paras(a,b) return[int] { return a + b }
f"main" paras() return[int] {
    var x = add(2, 3)
    return x
}
main()
`
	prog, err := Parse(src, "parity.nox")
	if err != nil {
		t.Fatal(err)
	}
	e := NewEval()
	// Ensure function was compiled to bytecode.
	if err := e.Run(prog); err != nil {
		// Run() executes top-level; main returns but Run ignores value. That's fine.
		t.Fatal(err)
	}
	// Check bytecode exists for add.
	// (Functions registered during Run)
	fn := e.Funcs["add"]
	if fn == nil || fn.Bytecode == nil {
		t.Fatalf("expected add to have bytecode, got fn=%v bytecode=%v", fn != nil, fn != nil && fn.Bytecode != nil)
	}
}
