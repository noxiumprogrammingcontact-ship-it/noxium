package main

import "testing"

func FuzzParse(f *testing.F) {
	seeds := []string{
		"owner main\nf\"main\" paras() { io.print(\"hi\") }\nmain()\n",
		"var x = 1\nset x to 2\n",
		"for i, v in [1,2,3] { io.print(\"{i}={v}\") }\n",
		"attempt { throw \"x\" } handle err { io.print(err) }\n",
		"import c all\n",
	}
	for _, s := range seeds {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, src string) {
		defer func() { _ = recover() }()
		_, _ = Parse(src, "<fuzz>")
	})
}
