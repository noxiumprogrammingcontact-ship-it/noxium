package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
)

type lspMessage struct {
	ID     json.RawMessage `json:"id"`
	Method string          `json:"method"`
	Params json.RawMessage `json:"params"`
}

type lspPosition struct {
	Line      int `json:"line"`
	Character int `json:"character"`
}
type lspRange struct {
	Start lspPosition `json:"start"`
	End   lspPosition `json:"end"`
}
type lspDiagnostic struct {
	Range    lspRange `json:"range"`
	Severity int      `json:"severity"`
	Code     string   `json:"code"`
	Message  string   `json:"message"`
}

type lspDoc struct {
	uri  string
	text string
}

func runLanguageServer() {
	in := bufio.NewScanner(os.Stdin)
	// allow larger lines
	buf := make([]byte, 0, 1024*1024)
	in.Buffer(buf, 8*1024*1024)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush()
	docs := map[string]string{}

	for in.Scan() {
		var message lspMessage
		if json.Unmarshal(in.Bytes(), &message) != nil {
			continue
		}
		switch message.Method {
		case "initialize":
			writeLSP(out, message.ID, map[string]any{
				"capabilities": map[string]any{
					"textDocumentSync": 1,
					"diagnosticProvider": map[string]any{"interFileDependencies": false},
					"completionProvider": map[string]any{"triggerCharacters": []string{".", "{"}},
					"hoverProvider":      true,
					"definitionProvider":  true,
					"documentSymbolProvider": true,
					"referencesProvider": true,
					"renameProvider":     true,
					"documentFormattingProvider": true,
					"signatureHelpProvider": map[string]any{"triggerCharacters": []string{"(", ","}},
					"codeActionProvider": true,
					"semanticTokensProvider": map[string]any{
						"legend": map[string]any{
							"tokenTypes": []string{"keyword","function","variable","string","number","comment","type"},
							"tokenModifiers": []string{},
						},
						"full": true,
					},
				},
				"serverInfo": map[string]string{"name": "noxium", "version": "0.1.0"},
			})
		case "shutdown":
			writeLSP(out, message.ID, nil)
		case "exit":
			return
		case "textDocument/didOpen", "textDocument/didChange":
			var params struct {
				TextDocument struct {
					URI  string `json:"uri"`
					Text string `json:"text"`
				} `json:"textDocument"`
			}
			if json.Unmarshal(message.Params, &params) == nil {
				docs[params.TextDocument.URI] = params.TextDocument.Text
				diagnostics := diagnoseSource(params.TextDocument.Text, params.TextDocument.URI)
				writeLSPNotification(out, "textDocument/publishDiagnostics", map[string]any{
					"uri": params.TextDocument.URI, "diagnostics": diagnostics,
				})
			}
		case "textDocument/didClose":
			var params struct {
				TextDocument struct {
					URI string `json:"uri"`
				} `json:"textDocument"`
			}
			if json.Unmarshal(message.Params, &params) == nil {
				delete(docs, params.TextDocument.URI)
			}
		case "textDocument/completion":
			var params struct {
				TextDocument struct{ URI string `json:"uri"` } `json:"textDocument"`
				Position lspPosition `json:"position"`
			}
			if json.Unmarshal(message.Params, &params) == nil {
				writeLSP(out, message.ID, lspCompletions(docs[params.TextDocument.URI], params.Position))
			}
		case "textDocument/hover":
			var params struct {
				TextDocument struct{ URI string `json:"uri"` } `json:"textDocument"`
				Position lspPosition `json:"position"`
			}
			if json.Unmarshal(message.Params, &params) == nil {
				writeLSP(out, message.ID, lspHover(docs[params.TextDocument.URI], params.Position))
			}
		case "textDocument/definition":
			var params struct {
				TextDocument struct{ URI string `json:"uri"` } `json:"textDocument"`
				Position lspPosition `json:"position"`
			}
			if json.Unmarshal(message.Params, &params) == nil {
				writeLSP(out, message.ID, lspDefinition(params.TextDocument.URI, docs[params.TextDocument.URI], params.Position))
			}
		case "textDocument/documentSymbol":
			var params struct {
				TextDocument struct{ URI string `json:"uri"` } `json:"textDocument"`
			}
			if json.Unmarshal(message.Params, &params) == nil {
				writeLSP(out, message.ID, lspDocumentSymbols(docs[params.TextDocument.URI]))
			}
		case "textDocument/references":
			var params struct {
				TextDocument struct{ URI string `json:"uri"` } `json:"textDocument"`
				Position lspPosition `json:"position"`
			}
			if json.Unmarshal(message.Params, &params) == nil {
				writeLSP(out, message.ID, lspReferences(params.TextDocument.URI, docs[params.TextDocument.URI], params.Position))
			}
		case "textDocument/rename":
			var params struct {
				TextDocument struct{ URI string `json:"uri"` } `json:"textDocument"`
				Position lspPosition `json:"position"`
				NewName  string `json:"newName"`
			}
			if json.Unmarshal(message.Params, &params) == nil {
				writeLSP(out, message.ID, lspRename(params.TextDocument.URI, docs[params.TextDocument.URI], params.Position, params.NewName))
			}
		case "textDocument/formatting":
			var params struct {
				TextDocument struct{ URI string `json:"uri"` } `json:"textDocument"`
			}
			if json.Unmarshal(message.Params, &params) == nil {
				writeLSP(out, message.ID, lspFormat(docs[params.TextDocument.URI]))
			}
		case "textDocument/signatureHelp":
			var params struct {
				TextDocument struct{ URI string `json:"uri"` } `json:"textDocument"`
				Position lspPosition `json:"position"`
			}
			if json.Unmarshal(message.Params, &params) == nil {
				writeLSP(out, message.ID, lspSignatureHelp(docs[params.TextDocument.URI], params.Position))
			}
		case "textDocument/codeAction":
			var params struct {
				TextDocument struct{ URI string `json:"uri"` } `json:"textDocument"`
			}
			if json.Unmarshal(message.Params, &params) == nil {
				writeLSP(out, message.ID, []map[string]any{})
			}
		case "textDocument/semanticTokens/full":
			var params struct {
				TextDocument struct{ URI string `json:"uri"` } `json:"textDocument"`
			}
			if json.Unmarshal(message.Params, &params) == nil {
				writeLSP(out, message.ID, map[string]any{"data": lspSemanticTokens(docs[params.TextDocument.URI])})
			}
		default:
			// respond to requests we don't support
			if len(message.ID) > 0 && string(message.ID) != "null" {
				writeLSP(out, message.ID, nil)
			}
		}
	}
}

func diagnoseSource(source, file string) []lspDiagnostic {
	if _, err := Parse(source, file); err == nil {
		return []lspDiagnostic{}
	} else {
		line, col := 0, 0
		message := err.Error()
		parts := strings.SplitN(message, ":", 4)
		if len(parts) >= 3 {
			line, _ = strconv.Atoi(parts[1])
			col, _ = strconv.Atoi(parts[2])
			message = strings.TrimSpace(parts[3])
			line--
			col--
		}
		return []lspDiagnostic{{
			Range: lspRange{Start: lspPosition{Line: maxInt(line, 0), Character: maxInt(col, 0)}, End: lspPosition{Line: maxInt(line, 0), Character: maxInt(col+1, 1)}},
			Severity: 1, Code: "N001", Message: message,
		}}
	}
}

func lspCompletions(source string, pos lspPosition) []map[string]any {
	prefix := wordAt(source, pos)
	items := []map[string]any{}
	seen := map[string]bool{}
	add := func(label, kind, detail string) {
		if seen[label] { return }
		if prefix != "" && !strings.HasPrefix(strings.ToLower(label), strings.ToLower(prefix)) { return }
		seen[label] = true
		items = append(items, map[string]any{"label": label, "kind": kind, "detail": detail})
	}
	for _, k := range []string{"owner","import","use","bring","struct","function","f","fn","fnc","paras","params","return","returns","var","let","set","to","if","elif","else","for","each","in","while","attempt","try","handle","catch","throw","fail","true","false","nil","and","or","not","break","continue","const","types"} { add(k, "keyword", "Noxium keyword") }
	for _, b := range []string{"io.print","print","printf","show","ask","read_line","read_text_file","write_text_file","file_exists","length_of","len","append_to_list","keys_of","values_of","has_key","remove_key","range_from_to","to_text","to_whole_number","to_number","change_to","type_of","typeof","str","int","float","assert","panic","starts_with","ends_with","contains","upper","lower","trim","split","join","replace","push","pop","keys","values","size","count","now","exists","make_json","read_json","json.encode","json.decode","json.pretty","fs.read","fs.write","fs.exists","fs.append","fs.is_file","fs.is_dir","fs.mkdir","fs.remove","fs.delete","fs.list_dir","fs.read_dir","fs.size","fs.modified","fs.abs","fs.name","exit","env.get","env.set","env.cwd","env.args","process.run","process.cwd","process.args","process.env_get","process.env_set","path.join","path.dir","path.base","path.ext","path.abs","path.name","noxmap.make","noxmap.get","noxmap.set","noxmap.has","noxmap.delete","noxmap.merge","noxmap.keys","noxmap.values","noxmap.len","load_csv","save_csv","count_rows","keep_rows_where","sort_rows_by","first_rows","last_rows","pick_columns","column_values","sum_column","average_column","group_sum","make_bar_chart","make_line_chart","make_pie_chart","make_scatter_chart","noxchart.load_csv","noxchart.count_rows","noxchart.keep_rows_where","noxchart.sort_rows_by","noxchart.first_rows","noxchart.group_sum","noxchart.make_bar_chart","noxchart.make_line_chart","noxchart.make_pie_chart","json_text","json_read","json_body","json_reply","make_api","start_api","stop_api","api_get","api_post","api_put","api_delete","add_get_route","add_post_route","make_service","start_service","service_get","service_post","service_put","service_delete","make_web_app","web_page","web_api_get","web_api_post","web_api_put","web_api_delete","start_web_app","webforge.make_web_app","webforge.web_page","webforge.web_api_get","webforge.start_web_app","use_domain","web_link","domain_info","add_domain_host","make_public_domain_config","domain.use_domain","domain.web_link","domain.make_public_domain_config"} { add(b, "function", "Noxium builtin") }
	for _, sym := range lspSymbols(source) { add(sym.Name, sym.Kind, sym.Signature) }
	sort.Slice(items, func(i,j int) bool { return fmt.Sprint(items[i]["label"]) < fmt.Sprint(items[j]["label"]) })
	return items
}

type lspSymbol struct { Name, Kind, Signature string; Line, Col, EndLine, EndCol int }

func lspSymbols(source string) []lspSymbol {
	syms := []lspSymbol{}
	lines := strings.Split(source, "\n")
	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "struct ") {
			name := strings.TrimSpace(strings.TrimPrefix(trimmed, "struct "))
			name = strings.TrimSuffix(name, "{")
			name = strings.TrimSpace(name)
			if name != "" {
				col := strings.Index(line, name)
				syms = append(syms, lspSymbol{Name: name, Kind: "struct", Signature: "struct " + name, Line: i, Col: maxInt(col,0), EndLine: i, EndCol: maxInt(col,0)+len(name)})
			}
		}
		// f"name" / fnc"name" / fn"name" / function name
		for _, prefix := range []string{"function ", "fnc\"", "fn\"", "f\""} {
			idx := strings.Index(trimmed, prefix)
			if idx != 0 { continue }
			name := ""
			if strings.Contains(prefix, "\"") {
				rest := trimmed[len(prefix):]
				end := strings.Index(rest, "\"")
				if end >= 0 { name = rest[:end] }
			} else {
				rest := strings.TrimSpace(trimmed[len(prefix):])
				fields := strings.FieldsFunc(rest, func(r rune) bool { return r=='(' || r==' ' || r=='{' || r=='\t' })
				if len(fields) > 0 { name = fields[0] }
			}
			if name != "" {
				col := strings.Index(line, name)
				syms = append(syms, lspSymbol{Name: name, Kind: "function", Signature: trimmed, Line: i, Col: maxInt(col,0), EndLine: i, EndCol: maxInt(col,0)+len(name)})
				break
			}
		}
	}
	return syms
}

func lspDocumentSymbols(source string) []map[string]any {
	out := []map[string]any{}
	for _, s := range lspSymbols(source) {
		out = append(out, map[string]any{
			"name": s.Name, "kind": s.Kind, "detail": s.Signature,
			"range": map[string]any{"start": map[string]any{"line": s.Line, "character": s.Col}, "end": map[string]any{"line": s.EndLine, "character": s.EndCol}},
			"selectionRange": map[string]any{"start": map[string]any{"line": s.Line, "character": s.Col}, "end": map[string]any{"line": s.EndLine, "character": s.EndCol}},
		})
	}
	return out
}

func lspHover(source string, pos lspPosition) any {
	word := wordAt(source, pos)
	if word == "" { return nil }
	for _, s := range lspSymbols(source) {
		if s.Name == word {
			return map[string]any{"contents": map[string]any{"kind": "plaintext", "value": s.Signature}}
		}
	}
	// keywords/builtins
	builtins := map[string]string{"io.print":"Print values to output","noxmap.get":"Get a map value by key (optional fallback)","noxmap.set":"Set a map key","length_of":"Length of list/map/text","has_key":"Check if map contains key","fs.read":"Read a text file","fs.write":"Write a text file","fs.exists":"Check if file exists","json.encode":"Encode value as JSON","json.decode":"Decode JSON text","env.get":"Get environment variable","env.set":"Set environment variable","process.run":"Run a shell command and return output","process.cwd":"Get current working directory"}
	if d, ok := builtins[word]; ok {
		return map[string]any{"contents": map[string]any{"kind":"plaintext","value": word + "\n" + d}}
	}
	return nil
}

func lspDefinition(uri, source string, pos lspPosition) any {
	word := wordAt(source, pos)
	if word == "" { return nil }
	for _, s := range lspSymbols(source) {
		if s.Name == word {
			return map[string]any{"uri": uri, "range": map[string]any{"start": map[string]any{"line": s.Line, "character": s.Col}, "end": map[string]any{"line": s.EndLine, "character": s.EndCol}}}
		}
	}
	return nil
}

func lspReferences(uri, source string, pos lspPosition) []map[string]any {
	word := wordAt(source, pos)
	if word == "" { return []map[string]any{} }
	out := []map[string]any{}
	lines := strings.Split(source, "\n")
	for i, line := range lines {
		idx := 0
		for {
			j := strings.Index(line[idx:], word)
			if j < 0 { break }
			j += idx
			before := j == 0 || !isIdentChar(rune(line[j-1]))
			after := j+len(word) >= len(line) || !isIdentChar(rune(line[j+len(word)]))
			if before && after {
				out = append(out, map[string]any{"uri": uri, "range": map[string]any{"start": map[string]any{"line": i, "character": j}, "end": map[string]any{"line": i, "character": j+len(word)}}})
			}
			idx = j + len(word)
		}
	}
	return out
}

func lspRename(uri, source string, pos lspPosition, newName string) any {
	refs := lspReferences(uri, source, pos)
	edits := []map[string]any{}
	for _, r := range refs {
		rng := r["range"]
		edits = append(edits, map[string]any{"range": rng, "newText": newName})
	}
	return map[string]any{"changes": map[string]any{uri: edits}}
}

func lspFormat(source string) []map[string]any {
	// Simple formatter: trim trailing spaces, ensure final newline.
	lines := strings.Split(strings.ReplaceAll(source, "\r\n", "\n"), "\n")
	for i, line := range lines { lines[i] = strings.TrimRight(line, " \t") }
	formatted := strings.Join(lines, "\n")
	if formatted != "" && !strings.HasSuffix(formatted, "\n") { formatted += "\n" }
	if formatted == source { return []map[string]any{} }
	lineCount := len(strings.Split(source, "\n"))
	return []map[string]any{{"range": map[string]any{"start": map[string]any{"line": 0, "character": 0}, "end": map[string]any{"line": lineCount, "character": 0}}, "newText": formatted}}
}

func wordAt(source string, pos lspPosition) string {
	lines := strings.Split(source, "\n")
	if pos.Line < 0 || pos.Line >= len(lines) { return "" }
	line := lines[pos.Line]
	if pos.Character < 0 { pos.Character = 0 }
	if pos.Character > len(line) { pos.Character = len(line) }
	start, end := pos.Character, pos.Character
	for start > 0 && isIdentChar(rune(line[start-1])) { start-- }
	for end < len(line) && isIdentChar(rune(line[end])) { end++ }
	if end <= start { return "" }
	return line[start:end]
}

func lspSemanticTokens(source string) []int {
	// Minimal tokenization: mark keywords and function names.
	data := []int{}
	prevLine, prevCol := 0, 0
	lines := strings.Split(source, "\n")
	keywords := map[string]bool{"owner":true,"import":true,"use":true,"bring":true,"struct":true,"function":true,"f":true,"fn":true,"fnc":true,"paras":true,"return":true,"var":true,"let":true,"set":true,"to":true,"if":true,"elif":true,"else":true,"for":true,"in":true,"while":true,"attempt":true,"handle":true,"throw":true,"true":true,"false":true,"nil":true,"and":true,"or":true,"not":true,"break":true,"continue":true}
	for lineNo, line := range lines {
		col := 0
		for col < len(line) {
			r := rune(line[col])
			if r == '/' && col+1 < len(line) && line[col+1] == '/' {
				length := len(line)-col
				deltaLine := lineNo - prevLine
				deltaCol := col
				if deltaLine == 0 { deltaCol = col - prevCol }
				data = append(data, deltaLine, deltaCol, length, 5, 0)
				prevLine, prevCol = lineNo, col
				break
			}
			if r == '"' {
				end := col+1
				for end < len(line) { if line[end] == '"' && line[end-1] != '\\' { end++; break }; end++ }
				length := end-col
				deltaLine := lineNo - prevLine; deltaCol := col; if deltaLine==0 { deltaCol = col-prevCol }
				data = append(data, deltaLine, deltaCol, length, 3, 0)
				prevLine, prevCol = lineNo, col
				col = end
				continue
			}
			if (r>='a'&&r<='z') || (r>='A'&&r<='Z') || r=='_' {
				start := col
				for col < len(line) {
					rr := rune(line[col])
					if (rr>='a'&&rr<='z')||(rr>='A'&&rr<='Z')||(rr>='0'&&rr<='9')||rr=='_' { col++; continue }
					break
				}
				word := line[start:col]
				tokType := -1
				if keywords[word] { tokType = 0 }
				if tokType >= 0 {
					deltaLine := lineNo - prevLine; deltaCol := start; if deltaLine==0 { deltaCol = start-prevCol }
					data = append(data, deltaLine, deltaCol, len(word), tokType, 0)
					prevLine, prevCol = lineNo, start
				}
				continue
			}
			col++
		}
	}
	return data
}

func lspSignatureHelp(source string, pos lspPosition) any {
	word := wordAt(source, pos)
	if word == "" { return nil }
	sigs := map[string]string{
		"print":"print(value, ...)",
		"io.print":"io.print(value, ...)",
		"noxmap.get":"noxmap.get(map, key, fallback?)",
		"noxmap.set":"noxmap.set(map, key, value)",
		"noxmap.make":"noxmap.make(key, value, ...)",
		"noxmap.has":"noxmap.has(map, key)",
		"noxmap.delete":"noxmap.delete(map, key)",
		"noxmap.keys":"noxmap.keys(map)",
		"noxmap.values":"noxmap.values(map)",
		"noxmap.len":"noxmap.len(map)",
		"load_csv":"load_csv(path)",
		"keep_rows_where":"keep_rows_where(rows, column, value)",
		"sort_rows_by":"sort_rows_by(rows, column, \"up|down\")",
		"first_rows":"first_rows(rows, n)",
		"group_sum":"group_sum(rows, group_column, value_column)",
		"make_bar_chart":"make_bar_chart(rows, x_col, y_col, title, out_file)",
		"make_line_chart":"make_line_chart(rows, x_col, y_col, title, out_file)",
		"make_pie_chart":"make_pie_chart(rows, label_col, value_col, title, out_file)",
		"noxmap.merge":"noxmap.merge(mapA, mapB)",
		"env.get":"env.get(name)",
		"env.set":"env.set(name, value)",
		"env.cwd":"env.cwd()",
		"env.args":"env.args()",
		"process.run":"process.run(command)",
		"process.cwd":"process.cwd()",
		"process.args":"process.args()",
		"process.env_get":"process.env_get(name)",
		"process.env_set":"process.env_set(name, value)",
		"fs.read":"fs.read(path)",
		"fs.write":"fs.write(path, text)",
		"fs.exists":"fs.exists(path)",
		"fs.append":"fs.append(path, text)",
		"json.encode":"json.encode(value)",
		"json.decode":"json.decode(text)",
		"length_of":"length_of(value)",
		"append_to_list":"append_to_list(list, value)",
		"has_key":"has_key(map, key)",
	}
	if sig, ok := sigs[word]; ok {
		return map[string]any{"signatures":[]map[string]any{{"label":sig}}}
	}
	for _, s := range lspSymbols(source) {
		if s.Name == word && s.Kind == "function" {
			return map[string]any{"signatures":[]map[string]any{{"label":s.Signature}}}
		}
	}
	return nil
}

func isIdentChar(r rune) bool { return (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '_' || r == '.' }

func writeLSP(out *bufio.Writer, id json.RawMessage, result any) {
	payload, _ := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": json.RawMessage(id), "result": result})
	fmt.Fprintf(out, "%s\n", payload)
	out.Flush()
}

func writeLSPNotification(out *bufio.Writer, method string, params any) {
	payload, _ := json.Marshal(map[string]any{"jsonrpc": "2.0", "method": method, "params": params})
	fmt.Fprintf(out, "%s\n", payload)
	out.Flush()
}

func maxInt(left, right int) int { if left > right { return left }; return right }
