package main

import (
	"crypto/sha1"
	"time"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func printHelp() {
	fmt.Println("Noxium")
	fmt.Println("")
	fmt.Println("usage:")
	fmt.Println("  noxium run <file.nox>           Run a Noxium program")
	fmt.Println("  noxium check <file.nox>         Parse/check a Noxium program")
	fmt.Println("  noxium fmt <file.nox>           Format a Noxium source file")
	fmt.Println("  noxium doc                      Show modules/syntax quick reference")
	fmt.Println("  noxium bench [file.nox]         Run a benchmark program and print elapsed time")
	fmt.Println("  noxium publish --dry-run        Validate package for publishing")
	fmt.Println("  noxium build <file.nox> -o out  Build native binary (C backend subset)")
	fmt.Println("  noxium test [dir]              Run test_*.nox files")
	fmt.Println("  noxium manifest [nox.toml]    Validate a package manifest")
	fmt.Println("  noxium add <name> <version>   Add a dependency")
	fmt.Println("  noxium remove <name>          Remove a dependency")
	fmt.Println("  noxium install                Generate/update nox.lock")
	fmt.Println("  noxium update                 Refresh nox.lock constraints")
	fmt.Println("  noxium verify                 Verify nox.lock checksums")
	fmt.Println("  noxium registry verify ...    Verify signed registry metadata")
	fmt.Println("  noxium resolve                Validate dependency constraints")
	fmt.Println("  noxium lsp                    Start the language server")
	fmt.Println("  noxium init [name|project]     Create a starter .nox file or project")
	fmt.Println("  noxium repl                    Start REPL")
	fmt.Println("  noxium version                 Show version")
	fmt.Println("  noxium help                    Show this help")
}

func printDocs() {
	fmt.Println("Noxium v1 modules (import c <name>):")
	fmt.Println("  io        print/show/read_line/file read/write/exists/format")
	fmt.Println("  text      length/join/split/trim/find/replace/case/contains")
	fmt.Println("  math      sqrt/power/abs/floor/ceil/min/max/random")
	fmt.Println("  data      list/map helpers, range, json helpers")
	fmt.Println("  noxmap    make/get/set/put/has/delete/remove/keys/values/len/merge")
	fmt.Println("  noxchart  load_csv/save_csv/count_rows/keep_rows_where/sort_rows_by/first_rows/group_sum/make_bar_chart/make_line_chart/make_pie_chart")
	fmt.Println("  fs        read/write/append/exists/is_file/size/modified/abs/name")
	fmt.Println("  json      encode/decode/pretty/read/make/parse")
	fmt.Println("  env       get/set/cwd/args")
	fmt.Println("  process   run/cwd/args/env_get/env_set")
	fmt.Println("  time      now/sleep/unix")
	fmt.Println("  net       http_* helpers")
	fmt.Println("  microservices quantum sentinel forge nexus pulse vault cosmos vision neural genesis types")
	fmt.Println("")
	fmt.Println("Core syntax:")
	fmt.Println("  io.print(\"hello {name}\")  // interpolation")
	fmt.Println("  f\"name\" paras(x) return[int] { ... }")
	fmt.Println("  struct Person { name age }")
	fmt.Println("  attempt { ... } handle err { ... }")
}

func formatNoxSource(source string) string {
	lines := strings.Split(strings.ReplaceAll(source, "\r\n", "\n"), "\n")
	out := make([]string, 0, len(lines))
	indent := 0
	inBlockComment := false
	for _, raw := range lines {
		line := strings.TrimRight(raw, " \t")
		trimmed := strings.TrimSpace(line)
		if trimmed == "" { out = append(out, ""); continue }
		// strip strings/comments for brace counting
		clean := trimmed
		if idx := strings.Index(clean, "//"); idx >= 0 { clean = clean[:idx] }
		// remove quoted strings naively
		var b strings.Builder
		inStr := false
		for i := 0; i < len(clean); i++ {
			ch := clean[i]
			if ch == '"' {
				if inStr && i > 0 && clean[i-1] == '\\' { b.WriteByte(' '); continue }
				inStr = !inStr
				b.WriteByte(' ')
				continue
			}
			if inStr { b.WriteByte(' '); continue }
			b.WriteByte(ch)
		}
		clean = b.String()
		_ = inBlockComment

		isDedent := strings.HasPrefix(trimmed, "}") || strings.HasPrefix(trimmed, "]") || strings.HasPrefix(trimmed, ")") || trimmed == "end" || strings.HasPrefix(trimmed, "end ") || strings.HasPrefix(trimmed, "elif ") || strings.HasPrefix(trimmed, "elif{") || trimmed == "else" || strings.HasPrefix(trimmed, "else ") || strings.HasPrefix(trimmed, "else{") || strings.HasPrefix(trimmed, "handle ") || strings.HasPrefix(trimmed, "handle{") || strings.HasPrefix(trimmed, "catch ") || strings.HasPrefix(trimmed, "catch{") || strings.HasPrefix(trimmed, "rescue ") || strings.HasPrefix(trimmed, "rescue{")
		if isDedent && indent > 0 { indent-- }
		out = append(out, strings.Repeat("    ", indent)+trimmed)
		opens := strings.Count(clean, "{") + strings.Count(clean, "[") + strings.Count(clean, "(")
		closes := strings.Count(clean, "}") + strings.Count(clean, "]") + strings.Count(clean, ")")
		delta := opens - closes
		if isDedent { delta = opens - (closes - 1) }
		if delta > 0 { indent += delta }
		if indent < 0 { indent = 0 }
	}
	formatted := strings.Join(out, "\n")
	formatted = strings.TrimRight(formatted, "\n") + "\n"
	return formatted
}

func printErrWithSource(src, filename string, err error) {
	msg := err.Error()
	fmt.Fprintln(os.Stderr, msg)
	// try to extract line:col like filename:line:col:
	prefix := filename + ":"
	if strings.HasPrefix(msg, prefix) {
		rest := msg[len(prefix):]
		parts := strings.SplitN(rest, ":", 3)
		if len(parts) >= 2 {
			line := 0
			col := 0
			fmt.Sscanf(parts[0], "%d", &line)
			fmt.Sscanf(parts[1], "%d", &col)
			lines := strings.Split(src, "\n")
			if line >= 1 && line <= len(lines) {
				fmt.Fprintln(os.Stderr, "  "+lines[line-1])
				if col < 1 {
					col = 1
				}
				pad := col - 1
				if pad > len(lines[line-1]) {
					pad = len(lines[line-1])
				}
				fmt.Fprintln(os.Stderr, "  "+strings.Repeat(" ", pad)+"^")
			}
		}
	}
}

func sha1Like(s string) string { h := sha1.Sum([]byte(s)); return fmt.Sprintf("%x", h[:]) }

func main() {
	if len(os.Args) < 2 {
		printHelp()
		return
	}
	switch os.Args[1] {
	case "run":
		if len(os.Args) < 3 {
			fmt.Fprintln(os.Stderr, "usage: noxium run [--native] [--safe] [--allow-run] [--allow-fs] [--allow-net] <file.nox>")
			os.Exit(1)
		}
		native := false
		fileArg := ""
		for i := 2; i < len(os.Args); i++ {
			switch os.Args[i] {
			case "--native":
				native = true
			case "--safe":
				os.Setenv("NOX_SAFE", "1")
			case "--allow-run":
				os.Setenv("NOX_ALLOW_RUN", "1")
			case "--no-run":
				os.Setenv("NOX_ALLOW_RUN", "0")
			case "--allow-fs":
				os.Setenv("NOX_ALLOW_FS", "1")
			case "--no-fs":
				os.Setenv("NOX_ALLOW_FS", "0")
			case "--allow-net":
				os.Setenv("NOX_ALLOW_NET", "1")
			case "--no-net":
				os.Setenv("NOX_ALLOW_NET", "0")
			default:
				if strings.HasPrefix(os.Args[i], "-") { fmt.Fprintln(os.Stderr, "unknown flag:", os.Args[i]); os.Exit(1) }
				fileArg = os.Args[i]
			}
		}
		if fileArg == "" { fmt.Fprintln(os.Stderr, "missing file"); os.Exit(1) }
		src, err := os.ReadFile(fileArg)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		prog, err := Parse(string(src), fileArg)
		if err != nil {
			printErrWithSource(string(src), fileArg, err)
			os.Exit(1)
		}
		if native {
			cacheDir := filepath.Join(os.Getenv("HOME"), ".cache", "noxium", "build")
			_ = os.MkdirAll(cacheDir, 0755)
			abs, _ := filepath.Abs(fileArg)
			st, _ := os.Stat(fileArg)
			key := fmt.Sprintf("%x", sha1Like(abs+fmt.Sprint(st.Size())+fmt.Sprint(st.ModTime().UnixNano())))
			out := filepath.Join(cacheDir, key)
			if _, err := os.Stat(out); err != nil {
				if err := buildC(prog, out); err != nil {
					fmt.Fprintln(os.Stderr, err)
					fmt.Fprintln(os.Stderr, "hint: --native supports a subset; use `noxium run` for full language support")
					os.Exit(1)
				}
			}
			cmd := exec.Command(out)
			cmd.Stdout = os.Stdout; cmd.Stderr = os.Stderr; cmd.Stdin = os.Stdin
			if err := cmd.Run(); err != nil { os.Exit(1) }
			return
		}
		ev := NewEval()
		ev.File = fileArg
		if err := ev.Run(prog); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	case "check":
		if len(os.Args) < 3 {
			fmt.Fprintln(os.Stderr, "usage: noxium check <file.nox>")
			os.Exit(1)
		}
		src, err := os.ReadFile(os.Args[2])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		prog, err := Parse(string(src), os.Args[2])
		if err != nil {
			printErrWithSource(string(src), os.Args[2], err)
			os.Exit(1)
		}
		if err := TypeCheck(prog); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Println(os.Args[2] + ": ok")
	case "build":
		if len(os.Args) < 3 {
			fmt.Fprintln(os.Stderr, "usage: noxium build <file.nox> [-o out]")
			os.Exit(1)
		}
		src, err := os.ReadFile(os.Args[2])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		prog, err := Parse(string(src), os.Args[2])
		if err != nil {
			printErrWithSource(string(src), os.Args[2], err)
			os.Exit(1)
		}
		out := "a.out"
		emitC := ""
		for i := 3; i < len(os.Args); i++ {
			if os.Args[i] == "-o" && i+1 < len(os.Args) {
				out = os.Args[i+1]; i++
			} else if os.Args[i] == "--emit-c" && i+1 < len(os.Args) {
				emitC = os.Args[i+1]; i++
			}
		}
		if emitC != "" { os.Setenv("NOXIUM_EMIT_C", emitC) }
		if err := buildC(prog, out); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Println("built:", out)
	case "repl":
		runRepl()
	case "fmt":
		if len(os.Args) < 3 {
			fmt.Fprintln(os.Stderr, "usage: noxium fmt <file.nox>")
			os.Exit(1)
		}
		b, err := os.ReadFile(os.Args[2])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		formatted := formatNoxSource(string(b))
		if err := os.WriteFile(os.Args[2], []byte(formatted), 0644); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Println("formatted:", os.Args[2])
	case "doc":
		printDocs()
	case "bench":
		if len(os.Args) < 3 { fmt.Fprintln(os.Stderr, "usage: noxium bench <file.nox>"); os.Exit(1) }
		file := os.Args[2]
		src, err := os.ReadFile(file)
		if err != nil { fmt.Fprintln(os.Stderr, err); os.Exit(1) }
		prog, err := Parse(string(src), file)
		if err != nil { printErrWithSource(string(src), file, err); os.Exit(1) }
		ev := NewEval(); ev.File = file
		start := time.Now()
		if err := ev.Run(prog); err != nil { fmt.Fprintln(os.Stderr, err); os.Exit(1) }
		fmt.Println("elapsed_ms:", time.Since(start).Milliseconds())
	case "publish":
		if len(os.Args) > 2 && os.Args[2] == "--dry-run" {
			path := "nox.toml"
			if len(os.Args) > 3 { path = os.Args[3] }
			m, err := ParseManifest(path)
			if err != nil { fmt.Fprintln(os.Stderr, err); os.Exit(1) }
			fmt.Println("publish dry-run ok:", m.Name, m.Version)
		} else {
			fmt.Fprintln(os.Stderr, "usage: noxium publish --dry-run [nox.toml] (registry publishing requires configured registry)")
			os.Exit(1)
		}
	case "version", "--version", "-v":
		fmt.Println("noxium 0.1.0")
	case "help", "--help", "-h":
		printHelp()
	case "init":
		name := "main.nox"
		if len(os.Args) > 2 {
			name = os.Args[2]
		}
		if name == "." || name == "project" {
			// init in current dir
			if err := os.WriteFile("main.nox", []byte("owner main\n\nimport c all\n\nf\"main\" paras() const[msg string] {\n    msg = \"hello from noxium\"\n    io.print(msg)\n}\n\nmain()\n"), 0644); err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
			os.MkdirAll("tests", 0755)
			os.MkdirAll("std", 0755)
			if _, err := os.Stat("nox.toml"); os.IsNotExist(err) {
				_ = os.WriteFile("nox.toml", []byte(manifestTemplate(filepath.Base(mustWorkingDir()))), 0644)
			}
			_ = os.WriteFile("tests/test_main.nox", []byte("import c io\nf\"main\" paras(){ io.print(\"ok\") }\nmain()\n"), 0644)
			_ = os.WriteFile("tests/test_main.out", []byte("ok\n"), 0644)
			fmt.Println("initialized noxium project in current directory")
			return
		}
		if !strings.HasSuffix(name, ".nox") {
			name = name + ".nox"
		}
		if _, err := os.Stat(name); err == nil {
			fmt.Fprintln(os.Stderr, "file exists:", name)
			os.Exit(1)
		}
		tpl := "owner main\n\nimport c all\n\nf\"main\" paras() const[msg string] {\n    msg = \"hello from noxium\"\n    io.print(msg)\n}\n\nmain()\n"
		if err := os.WriteFile(name, []byte(tpl), 0644); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Println("created:", name)
	case "manifest":
		path := "nox.toml"
		if len(os.Args) > 2 {
			path = os.Args[2]
		}
		manifest, err := ParseManifest(path)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Printf("%s %s (entry: %s, dependencies: %d)\n",
			manifest.Name, manifest.Version, manifest.Entry, len(manifest.Dependencies))
	case "add":
		if len(os.Args) < 4 {
			fmt.Fprintln(os.Stderr, "usage: noxium add <name> <version>")
			os.Exit(1)
		}
		if err := addDependency("nox.toml", os.Args[2], os.Args[3]); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Println("added:", os.Args[2])
	case "remove":
		if len(os.Args) < 3 {
			fmt.Fprintln(os.Stderr, "usage: noxium remove <name>")
			os.Exit(1)
		}
		if err := removeDependency("nox.toml", os.Args[2]); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Println("removed:", os.Args[2])
	case "install", "update":
		if _, err := os.Stat("nox.toml"); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		if err := writeLockfile("nox.toml", "nox.lock", os.Args[1] == "update"); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Println(os.Args[1] + ": wrote nox.lock")
	case "verify":
		if err := verifyLockfile("nox.toml", "nox.lock"); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Println("nox.lock: verified")
	case "registry":
		if len(os.Args) < 6 || os.Args[2] != "verify" {
			fmt.Fprintln(os.Stderr, "usage: noxium registry verify <index> <signature-base64> <public-key-base64>")
			os.Exit(1)
		}
		if err := verifyRegistrySignature(os.Args[3], os.Args[4], os.Args[5]); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Println("registry: signature verified")
	case "resolve":
		if err := validateDependencies("nox.toml"); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Println("dependencies: resolved")
	case "lsp":
		runLanguageServer()
	case "test":
		dir := "."
		if len(os.Args) > 2 {
			dir = os.Args[2]
		}
		entries, err := os.ReadDir(dir)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		total, passed, failed := 0, 0, 0
		for _, e := range entries {
			name := e.Name()
			if e.IsDir() || !strings.HasPrefix(name, "test_") || !strings.HasSuffix(name, ".nox") {
				continue
			}
			total++
			path := filepath.Join(dir, name)
			cmd := exec.Command(os.Args[0], "run", path)
			out, err := cmd.CombinedOutput()
			if err != nil {
				failed++
				fmt.Printf("FAIL %s\n%s\n", path, string(out))
				continue
			}
			expectedPath := strings.TrimSuffix(path, ".nox") + ".out"
			if exp, e2 := os.ReadFile(expectedPath); e2 == nil {
				if string(out) != string(exp) {
					failed++
					fmt.Printf("FAIL %s (output mismatch)\n--- expected ---\n%s--- got ---\n%s\n", path, string(exp), string(out))
					continue
				}
			}
			passed++
			fmt.Printf("PASS %s\n", path)
		}
		fmt.Printf("tests: %d  passed: %d  failed: %d\n", total, passed, failed)
		if failed > 0 {
			os.Exit(1)
		}
	default:
		// default: run
		src, err := os.ReadFile(os.Args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		prog, err := Parse(string(src), os.Args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		ev := NewEval()
		ev.File = os.Args[1]
		if err := ev.Run(prog); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}
}
