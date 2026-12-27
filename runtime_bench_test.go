package main

import "testing"

func BenchmarkInterpreterLoop(b *testing.B) {
	src := `owner main
import c all
f"sum" paras(n) return[int] {
    var i = 0
    var total = 0
    while i < n {
        total = total + i
        i = i + 1
    }
    return total
}
f"main" paras() {
    var x = sum(1000)
}
main()
`
	prog, err := Parse(src, "bench.nox")
	if err != nil {
		b.Fatal(err)
	}
	for i := 0; i < b.N; i++ {
		e := NewEval()
		if err := e.Run(prog); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkBytecodeStraightLine(b *testing.B) {
	src := `owner main
f"add" paras(a,b) return[int] { return a + b }
f"main" paras() {
    var i = 0
    var x = 0
    while i < 1000 {
        x = add(x, 1)
        i = i + 1
    }
}
main()
`
	prog, err := Parse(src, "bench2.nox")
	if err != nil {
		b.Fatal(err)
	}
	for i := 0; i < b.N; i++ {
		e := NewEval()
		if err := e.Run(prog); err != nil {
			b.Fatal(err)
		}
	}
}
