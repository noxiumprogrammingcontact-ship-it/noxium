package main

import (
	"bufio"
	"encoding/json"
	"os/exec"
	"strings"
	"testing"
)

func TestLSPFeatures(t *testing.T) {
	cmd := exec.Command(noxBin(), "lsp")
	stdin, _ := cmd.StdinPipe()
	stdout, _ := cmd.StdoutPipe()
	if err := cmd.Start(); err != nil { t.Fatal(err) }
	defer cmd.Process.Kill()
	r := bufio.NewReader(stdout)
	send := func(v any) { b, _ := json.Marshal(v); stdin.Write(append(b, '\n')) }
	read := func() map[string]any { line, _ := r.ReadBytes('\n'); var m map[string]any; _ = json.Unmarshal(line, &m); return m }

	send(map[string]any{"jsonrpc":"2.0","id":1,"method":"initialize","params":map[string]any{}})
	init := read()
	caps := init["result"].(map[string]any)["capabilities"].(map[string]any)
	if caps["hoverProvider"] != true { t.Fatalf("hoverProvider missing") }
	if caps["definitionProvider"] != true { t.Fatalf("definitionProvider missing") }

	send(map[string]any{"jsonrpc":"2.0","method":"textDocument/didOpen","params":map[string]any{"textDocument":map[string]any{"uri":"file:///tmp/a.nox","text":"owner main\nf\"main\" paras() {\n    io.print(\"hi\")\n}\nmain()\n"}}})
	_ = read() // publishDiagnostics

	send(map[string]any{"jsonrpc":"2.0","id":2,"method":"textDocument/documentSymbol","params":map[string]any{"textDocument":map[string]any{"uri":"file:///tmp/a.nox"}}})
	syms := read()
	res := syms["result"].([]any)
	if len(res) == 0 { t.Fatalf("expected symbols") }

	send(map[string]any{"jsonrpc":"2.0","id":3,"method":"textDocument/formatting","params":map[string]any{"textDocument":map[string]any{"uri":"file:///tmp/a.nox"}}})
	fmtRes := read()
	_ = fmtRes
	_ = strings.TrimSpace
}
