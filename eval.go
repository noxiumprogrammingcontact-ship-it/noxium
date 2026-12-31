package main

import (
	"encoding/csv"
	"sort"
	"strconv"
	"os/exec"
	"bufio"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"math/rand"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"
	"unicode"
)

type Value any
type StructVal struct {
	Name   string
	Fields map[string]Value
}
type ListVal = []Value
type BuiltinFn struct {
	Name string
	Fn   func(*Eval, []Value) (Value, error)
}
type FuncVal struct{ Def *FuncDef }
type NoxiumHTTPRoute struct {
	Method  string
	Handler Value
}
type NoxiumHTTPServer struct {
	Addr   string
	Mux    *http.ServeMux
	Eval   *Eval
	Lock   sync.Mutex
	Server *http.Server
	Routes map[string][]NoxiumHTTPRoute
}

type ReturnSignal struct{ V Value }

type Eval struct {
	Globals map[string]Value
	Structs map[string]*StructDef
	Funcs   map[string]*FuncDef
	stack   []string
	File    string
	Loaded  map[string]bool
}

func NewEval() *Eval {
	e := &Eval{Globals: map[string]Value{}, Structs: map[string]*StructDef{}, Funcs: map[string]*FuncDef{}, Loaded: map[string]bool{}}
	e.installBuiltins()
	e.installCBuiltins()
	e.installNetBuiltins()
	e.installMicroservicesBuiltins()
	e.installWebforgeBuiltins()
	e.installDomainBuiltins()
	e.installAdvancedModules()
	e.installAliases()
	return e
}

func (e *Eval) installAliases() {
	e.Globals["assert"] = &BuiltinFn{Name: "assert", Fn: func(ev *Eval, args []Value) (Value, error) {
		if len(args) < 1 { return nil, fmt.Errorf("assert expects condition") }
		if !truthy(args[0]) {
			msg := "assertion failed"
			if len(args) > 1 { msg = sval(args[1]) }
			return nil, fmt.Errorf("%s", msg)
		}
		return true, nil
	}}
	e.Globals["panic"] = &BuiltinFn{Name: "panic", Fn: func(ev *Eval, args []Value) (Value, error) {
		msg := "panic"
		if len(args) > 0 { msg = sval(args[0]) }
		return nil, fmt.Errorf("%s", msg)
	}}
	if v, ok := e.Globals["length_of"]; ok { e.Globals["len"] = v }
	if v, ok := e.Globals["type_of"]; ok { e.Globals["typeof"] = v }
	if v, ok := e.Globals["to_text"]; ok { e.Globals["str"] = v }
	if v, ok := e.Globals["to_whole_number"]; ok { e.Globals["int"] = v }
	if v, ok := e.Globals["to_number"]; ok { e.Globals["float"] = v }
	// common aliases
	if v, ok := e.Globals["sentinel_hash"]; ok { e.Globals["safe_hash"] = v }
	if v, ok := e.Globals["sentinel_equal"]; ok { e.Globals["constant_time_equal"] = v; e.Globals["safe_equal"] = v }
	if v, ok := e.Globals["sentinel_safe_path"]; ok { e.Globals["safe_path"] = v }
	if v, ok := e.Globals["text_starts_with"]; ok { e.Globals["starts_with"] = v }
	if v, ok := e.Globals["text_ends_with"]; ok { e.Globals["ends_with"] = v }
	if v, ok := e.Globals["text_contains"]; ok { e.Globals["contains"] = v }
	if v, ok := e.Globals["make_uppercase"]; ok { e.Globals["upper"] = v }
	if v, ok := e.Globals["make_lowercase"]; ok { e.Globals["lower"] = v }
	if v, ok := e.Globals["trim_text"]; ok { e.Globals["trim"] = v }
	if v, ok := e.Globals["split_text"]; ok { e.Globals["split"] = v }
	if v, ok := e.Globals["join_text"]; ok { e.Globals["join"] = v }
	if v, ok := e.Globals["replace_text"]; ok { e.Globals["replace"] = v }
	if v, ok := e.Globals["append_to_list"]; ok { e.Globals["push"] = v }
	if v, ok := e.Globals["remove_last"]; ok { e.Globals["pop"] = v }
	if v, ok := e.Globals["keys_of"]; ok { e.Globals["keys"] = v }
	if v, ok := e.Globals["values_of"]; ok { e.Globals["values"] = v }
	if v, ok := e.Globals["length_of"]; ok { e.Globals["size"] = v; e.Globals["count"] = v }
	if v, ok := e.Globals["current_timestamp"]; ok { e.Globals["now"] = v }
	if v, ok := e.Globals["read_line"]; ok { e.Globals["input_line"] = v }
	if v, ok := e.Globals["file_exists"]; ok { e.Globals["exists"] = v }
	e.Globals["exit"] = &BuiltinFn{Name: "exit", Fn: func(ev *Eval, args []Value) (Value, error) {
		code := 0
		if len(args) > 0 { code = int(toInt(args[0])) }
		os.Exit(code)
		return nil, nil
	}}
	e.Globals["path_join"] = &BuiltinFn{Name: "path_join", Fn: func(ev *Eval, args []Value) (Value, error) {
		parts := []string{}
		for _, a := range args { parts = append(parts, sval(a)) }
		return filepath.Join(parts...), nil
	}}
	e.Globals["path_dir"] = &BuiltinFn{Name: "path_dir", Fn: func(ev *Eval, args []Value) (Value, error) {
		if len(args) < 1 { return "", nil }; return filepath.Dir(sval(args[0])), nil
	}}
	e.Globals["path_base"] = &BuiltinFn{Name: "path_base", Fn: func(ev *Eval, args []Value) (Value, error) {
		if len(args) < 1 { return "", nil }; return filepath.Base(sval(args[0])), nil
	}}
	e.Globals["path_ext"] = &BuiltinFn{Name: "path_ext", Fn: func(ev *Eval, args []Value) (Value, error) {
		if len(args) < 1 { return "", nil }; return filepath.Ext(sval(args[0])), nil
	}}
}

func (e *Eval) pushFrame(name string) { e.stack = append(e.stack, name) }
func (e *Eval) popFrame() {
	if len(e.stack) > 0 {
		e.stack = e.stack[:len(e.stack)-1]
	}
}
func (e *Eval) wrapErr(err error) error {
	if err == nil {
		return nil
	}
	if strings.Contains(err.Error(), "\nstack:") {
		return err
	}
	if len(e.stack) == 0 {
		return err
	}
	trace := ""
	for i := len(e.stack) - 1; i >= 0; i-- {
		trace += "\n  at " + e.stack[i]
	}
	return fmt.Errorf("%s\nstack:%s", err.Error(), trace)
}

func (e *Eval) installBuiltins() {
	// printing/formatting
	printf := &BuiltinFn{Name: "printf", Fn: func(ev *Eval, args []Value) (Value, error) {
		if len(args) == 0 {
			fmt.Println()
			return nil, nil
		}
		s := ev.formatString(sval(args[0]), args[1:]...)
		fmt.Println(s)
		return nil, nil
	}}
	printFn := &BuiltinFn{Name: "print", Fn: func(ev *Eval, args []Value) (Value, error) {
		parts := []string{}
		for _, a := range args {
			parts = append(parts, sval(a))
		}
		fmt.Println(strings.Join(parts, " "))
		return nil, nil
	}}
	e.Globals["printf"] = printf
	e.Globals["print"] = printFn
	e.Globals["println"] = printFn
	e.Globals["sprintf"] = &BuiltinFn{Name: "sprintf", Fn: func(ev *Eval, args []Value) (Value, error) {
		if len(args) == 0 {
			return "", nil
		}
		return ev.formatString(sval(args[0]), args[1:]...), nil
	}}
	e.Globals["format"] = e.Globals["sprintf"]

	// errors
	e.Globals["error"] = &BuiltinFn{Name: "error", Fn: func(ev *Eval, args []Value) (Value, error) {
		msg := ""
		if len(args) > 0 {
			msg = sval(args[0])
		}
		return map[string]Value{"__error__": true, "message": msg}, nil
	}}
	e.Globals["panic"] = &BuiltinFn{Name: "panic", Fn: func(ev *Eval, args []Value) (Value, error) {
		msg := "panic"
		if len(args) > 0 {
			msg = sval(args[0])
		}
		return nil, fmt.Errorf(msg)
	}}

	// json
	e.Globals["json_encode"] = &BuiltinFn{Name: "json_encode", Fn: func(ev *Eval, args []Value) (Value, error) {
		if len(args) == 0 {
			return "null", nil
		}
		b, err := json.Marshal(toJSON(args[0]))
		if err != nil {
			return "", err
		}
		return string(b), nil
	}}
	e.Globals["json_decode"] = &BuiltinFn{Name: "json_decode", Fn: func(ev *Eval, args []Value) (Value, error) {
		if len(args) == 0 {
			return nil, nil
		}
		var v any
		if err := json.Unmarshal([]byte(sval(args[0])), &v); err != nil {
			return nil, err
		}
		return fromJSON(v), nil
	}}
	// english json helpers
	e.Globals["make_json"] = e.Globals["json_encode"]
	e.Globals["turn_into_json"] = e.Globals["json_encode"]
	e.Globals["json_text"] = e.Globals["json_encode"]
	e.Globals["value_to_json"] = e.Globals["json_encode"]
	e.Globals["read_json"] = e.Globals["json_decode"]
	e.Globals["json_from_text"] = e.Globals["json_decode"]
	e.Globals["text_to_json"] = e.Globals["json_decode"]
	e.Globals["make_pretty_json"] = &BuiltinFn{Name: "make_pretty_json", Fn: func(ev *Eval, args []Value) (Value, error) {
		if len(args) == 0 {
			return "null", nil
		}
		b, err := json.MarshalIndent(toJSON(args[0]), "", "    ")
		if err != nil {
			return "", err
		}
		return string(b), nil
	}}
	e.Globals["pretty_json"] = e.Globals["make_pretty_json"]
	e.Globals["make_object"] = &BuiltinFn{Name: "make_object", Fn: func(ev *Eval, args []Value) (Value, error) {
		m := map[string]Value{}
		for i := 0; i+1 < len(args); i += 2 {
			m[sval(args[i])] = args[i+1]
		}
		return m, nil
	}}
	e.Globals["make_list"] = &BuiltinFn{Name: "make_list", Fn: func(ev *Eval, args []Value) (Value, error) {
		out := []Value{}
		for _, a := range args {
			out = append(out, a)
		}
		return out, nil
	}}

	// time
	e.Globals["time_now"] = &BuiltinFn{Name: "time_now", Fn: func(ev *Eval, args []Value) (Value, error) { return time.Now().Format("2006-01-02 15:04:05"), nil }}
	e.Globals["time_sleep"] = &BuiltinFn{Name: "time_sleep", Fn: func(ev *Eval, args []Value) (Value, error) {
		if len(args) > 0 {
			time.Sleep(time.Duration(toInt(args[0])) * time.Millisecond)
		}
		return nil, nil
	}}
	e.Globals["time_unix"] = &BuiltinFn{Name: "time_unix", Fn: func(ev *Eval, args []Value) (Value, error) { return int64(time.Now().Unix()), nil }}

	// english convenience
	e.Globals["say"] = &BuiltinFn{Name: "say", Fn: func(ev *Eval, args []Value) (Value, error) {
		parts := []string{}
		for _, a := range args {
			parts = append(parts, sval(a))
		}
		fmt.Println(strings.Join(parts, " "))
		return nil, nil
	}}
	e.Globals["show"] = e.Globals["say"]
	e.Globals["ask"] = &BuiltinFn{Name: "ask", Fn: func(ev *Eval, args []Value) (Value, error) {
		if len(args) > 0 {
			fmt.Print(sval(args[0]))
		}
		reader := bufio.NewReader(os.Stdin)
		line, _ := reader.ReadString('\n')
		return strings.TrimRight(line, "\r\n"), nil
	}}
	// size_of alias set after c builtins are installed
	// misc
	e.Globals["len"] = &BuiltinFn{Name: "len", Fn: func(ev *Eval, args []Value) (Value, error) {
		if len(args) == 0 {
			return int64(0), nil
		}
		switch v := args[0].(type) {
		case []Value:
			return int64(len(v)), nil
		case string:
			return int64(len([]rune(v))), nil
		case *StructVal:
			return int64(len(v.Fields)), nil
		case map[string]Value:
			return int64(len(v)), nil
		default:
			return int64(0), nil
		}
	}}
	e.Globals["str"] = &BuiltinFn{Name: "str", Fn: func(ev *Eval, args []Value) (Value, error) {
		if len(args) == 0 {
			return "", nil
		}
		return sval(args[0]), nil
	}}
	e.Globals["int"] = &BuiltinFn{Name: "int", Fn: func(ev *Eval, args []Value) (Value, error) {
		if len(args) == 0 {
			return int64(0), nil
		}
		return toInt(args[0]), nil
	}}
	e.Globals["input"] = &BuiltinFn{Name: "input", Fn: func(ev *Eval, args []Value) (Value, error) {
		if len(args) > 0 {
			fmt.Print(sval(args[0]))
		}
		sc := bufio.NewScanner(os.Stdin)
		if sc.Scan() {
			return strings.TrimRight(sc.Text(), "\r"), nil
		}
		return "", nil
	}}
	e.Globals["push"] = &BuiltinFn{Name: "push", Fn: func(ev *Eval, args []Value) (Value, error) {
		if len(args) < 2 {
			return nil, nil
		}
		if arr, ok := args[0].([]Value); ok {
			return append(arr, args[1]), nil
		}
		return args[0], nil
	}}
	e.Globals["append"] = e.Globals["push"]
	e.Globals["range"] = &BuiltinFn{Name: "range", Fn: func(ev *Eval, args []Value) (Value, error) {
		start, end, step := int64(0), int64(0), int64(1)
		if len(args) == 1 {
			end = toInt(args[0])
		}
		if len(args) >= 2 {
			start = toInt(args[0])
			end = toInt(args[1])
		}
		if len(args) >= 3 {
			step = toInt(args[2])
			if step == 0 {
				step = 1
			}
		}
		var out []Value
		if step > 0 {
			for i := start; i < end; i += step {
				out = append(out, i)
			}
		} else {
			for i := start; i > end; i += step {
				out = append(out, i)
			}
		}
		return out, nil
	}}

	// os/files
	e.Globals["file_read"] = &BuiltinFn{Name: "file_read", Fn: func(ev *Eval, args []Value) (Value, error) {
		if len(args) < 1 {
			return "", fmt.Errorf("file_read expects path")
		}
		b, err := os.ReadFile(sval(args[0]))
		if err != nil {
			return nil, err
		}
		return string(b), nil
	}}
	e.Globals["file_write"] = &BuiltinFn{Name: "file_write", Fn: func(ev *Eval, args []Value) (Value, error) {
		if len(args) < 2 {
			return nil, fmt.Errorf("file_write expects path,data")
		}
		if os.Getenv("NOX_SAFE") == "1" || os.Getenv("NOX_ALLOW_FS") == "0" {
			return nil, fmt.Errorf("file write disabled by NOX_SAFE/NOX_ALLOW_FS")
		}
		err := os.WriteFile(sval(args[0]), []byte(sval(args[1])), 0644)
		if err != nil {
			return nil, err
		}
		return true, nil
	}}
	e.Globals["file_exists"] = &BuiltinFn{Name: "file_exists", Fn: func(ev *Eval, args []Value) (Value, error) {
		if len(args) < 1 {
			return false, nil
		}
		_, err := os.Stat(sval(args[0]))
		return err == nil, nil
	}}
	e.Globals["file_is_dir"] = &BuiltinFn{Name: "file_is_dir", Fn: func(ev *Eval, args []Value) (Value, error) {
		if len(args) < 1 { return false, nil }
		st, err := os.Stat(sval(args[0]))
		if err != nil { return false, nil }
		return st.IsDir(), nil
	}}
	e.Globals["file_mkdir"] = &BuiltinFn{Name: "file_mkdir", Fn: func(ev *Eval, args []Value) (Value, error) {
		if len(args) < 1 { return nil, fmt.Errorf("file_mkdir expects path") }
		if os.Getenv("NOX_SAFE") == "1" || os.Getenv("NOX_ALLOW_FS") == "0" { return nil, fmt.Errorf("file mkdir disabled by NOX_SAFE/NOX_ALLOW_FS") }
		return true, os.MkdirAll(sval(args[0]), 0755)
	}}
	e.Globals["file_remove"] = &BuiltinFn{Name: "file_remove", Fn: func(ev *Eval, args []Value) (Value, error) {
		if len(args) < 1 { return nil, fmt.Errorf("file_remove expects path") }
		if os.Getenv("NOX_SAFE") == "1" || os.Getenv("NOX_ALLOW_FS") == "0" { return nil, fmt.Errorf("file remove disabled by NOX_SAFE/NOX_ALLOW_FS") }
		return true, os.Remove(sval(args[0]))
	}}
	e.Globals["file_list_dir"] = &BuiltinFn{Name: "file_list_dir", Fn: func(ev *Eval, args []Value) (Value, error) {
		path := "."
		if len(args) > 0 { path = sval(args[0]) }
		entries, err := os.ReadDir(path)
		if err != nil { return nil, err }
		out := []Value{}
		for _, e := range entries { out = append(out, e.Name()) }
		return out, nil
	}}
	e.Globals["file_is_regular"] = &BuiltinFn{Name: "file_is_regular", Fn: func(ev *Eval, args []Value) (Value, error) {
		if len(args) < 1 {
			return false, nil
		}
		info, err := os.Stat(sval(args[0]))
		if err != nil {
			return false, nil
		}
		return info.Mode().IsRegular(), nil
	}}
	e.Globals["file_name"] = &BuiltinFn{Name: "file_name", Fn: func(ev *Eval, args []Value) (Value, error) {
		if len(args) < 1 {
			return "", nil
		}
		p := sval(args[0])
		i := strings.LastIndexAny(p, "/\\")
		if i >= 0 {
			return p[i+1:], nil
		}
		return p, nil
	}}
	e.Globals["list_dir"] = &BuiltinFn{Name: "list_dir", Fn: func(ev *Eval, args []Value) (Value, error) {
		if len(args) < 1 {
			return []Value{}, nil
		}
		entries, err := os.ReadDir(sval(args[0]))
		if err != nil {
			return nil, err
		}
		out := []Value{}
		for _, en := range entries {
			out = append(out, en.Name())
		}
		return out, nil
	}}
	e.Globals["walk_dir"] = &BuiltinFn{Name: "walk_dir", Fn: func(ev *Eval, args []Value) (Value, error) {
		if len(args) < 1 {
			return []Value{}, nil
		}
		root := sval(args[0])
		out := []Value{}
		err := filepath.WalkDir(root, func(path string, d os.DirEntry, walkErr error) error {
			if walkErr != nil {
				return walkErr
			}
			if d.IsDir() {
				return nil
			}
			out = append(out, path)
			return nil
		})
		if err != nil {
			return nil, err
		}
		return out, nil
	}}
	e.Globals["path_join"] = &BuiltinFn{Name: "path_join", Fn: func(ev *Eval, args []Value) (Value, error) {
		parts := []string{}
		for _, a := range args {
			parts = append(parts, sval(a))
		}
		return filepath.Join(parts...), nil
	}}
	e.Globals["path_rel"] = &BuiltinFn{Name: "path_rel", Fn: func(ev *Eval, args []Value) (Value, error) {
		if len(args) < 2 {
			return "", nil
		}
		r, err := filepath.Rel(sval(args[0]), sval(args[1]))
		if err != nil {
			return "", err
		}
		return r, nil
	}}
	e.Globals["file_size"] = &BuiltinFn{Name: "file_size", Fn: func(ev *Eval, args []Value) (Value, error) {
		if len(args) < 1 {
			return int64(0), nil
		}
		info, err := os.Stat(sval(args[0]))
		if err != nil {
			return int64(0), err
		}
		return int64(info.Size()), nil
	}}
	e.Globals["file_modified"] = &BuiltinFn{Name: "file_modified", Fn: func(ev *Eval, args []Value) (Value, error) {
		if len(args) < 1 {
			return "", nil
		}
		info, err := os.Stat(sval(args[0]))
		if err != nil {
			return "", err
		}
		return info.ModTime().Format(time.RFC3339), nil
	}}
	e.Globals["is_directory"] = &BuiltinFn{Name: "is_directory", Fn: func(ev *Eval, args []Value) (Value, error) {
		if len(args) < 1 {
			return false, nil
		}
		info, err := os.Stat(sval(args[0]))
		if err != nil {
			return false, nil
		}
		return info.IsDir(), nil
	}}
	e.Globals["make_dir"] = &BuiltinFn{Name: "make_dir", Fn: func(ev *Eval, args []Value) (Value, error) {
		if len(args) < 1 {
			return false, nil
		}
		err := os.MkdirAll(sval(args[0]), 0755)
		if err != nil {
			return false, err
		}
		return true, nil
	}}
	e.Globals["file_abs"] = &BuiltinFn{Name: "file_abs", Fn: func(ev *Eval, args []Value) (Value, error) {
		if len(args) < 1 {
			return "", nil
		}
		p, err := filepathAbs(sval(args[0]))
		if err != nil {
			return sval(args[0]), nil
		}
		return p, nil
	}}
	e.Globals["path_abs"] = e.Globals["file_abs"]
	e.Globals["files_abs"] = e.Globals["file_abs"]
	e.Globals["sha256_file"] = &BuiltinFn{Name: "sha256_file", Fn: func(ev *Eval, args []Value) (Value, error) {
		if len(args) < 1 {
			return "", fmt.Errorf("sha256_file expects path")
		}
		b, err := os.ReadFile(sval(args[0]))
		if err != nil {
			return nil, err
		}
		h := sha256Sum(b)
		return h, nil
	}}
	e.Globals["sha256_text"] = &BuiltinFn{Name: "sha256_text", Fn: func(ev *Eval, args []Value) (Value, error) {
		s := ""
		if len(args) > 0 {
			s = sval(args[0])
		}
		return sha256Sum([]byte(s)), nil
	}}
	e.Globals["system_os"] = &BuiltinFn{Name: "system_os", Fn: func(ev *Eval, args []Value) (Value, error) { return runtimeOS(), nil }}
	e.Globals["system_arch"] = &BuiltinFn{Name: "system_arch", Fn: func(ev *Eval, args []Value) (Value, error) { return runtimeArch(), nil }}
	e.Globals["system_cpus"] = &BuiltinFn{Name: "system_cpus", Fn: func(ev *Eval, args []Value) (Value, error) { return int64(runtimeNumCPU()), nil }}
}

func toJSON(v Value) any {
	switch x := v.(type) {
	case *StructVal:
		m := map[string]any{}
		for k, val := range x.Fields {
			m[k] = toJSON(val)
		}
		return m
	case []Value:
		out := []any{}
		for _, it := range x {
			out = append(out, toJSON(it))
		}
		return out
	default:
		return v
	}
}
func fromJSON(v any) Value {
	switch x := v.(type) {
	case map[string]any:
		m := map[string]Value{}
		for k, val := range x {
			m[k] = fromJSON(val)
		}
		return m
	case []any:
		out := []Value{}
		for _, it := range x {
			out = append(out, fromJSON(it))
		}
		return out
	case float64:
		if float64(int64(x)) == x {
			return int64(x)
		}
		return x
	default:
		return v
	}
}

func (e *Eval) formatString(s string, args ...Value) string {
	// simple {expr} interpolation is handled at eval time for string literals.
	// here support printf-style %s %d %v and also {} placeholders
	if strings.Contains(s, "%") && len(args) > 0 {
		anys := make([]any, 0, len(args))
		for _, a := range args {
			anys = append(anys, a)
		}
		return fmt.Sprintf(s, anys...)
	}
	// replace {} sequentially
	if strings.Contains(s, "{}") && len(args) > 0 {
		for _, a := range args {
			s = strings.Replace(s, "{}", sval(a), 1)
		}
	}
	return s
}

func sval(v Value) string {
	switch x := v.(type) {
	case nil:
		return "nil"
	case string:
		return x
	case bool:
		if x {
			return "true"
		}
		return "false"
	case int64:
		return fmt.Sprintf("%d", x)
	case int:
		return fmt.Sprintf("%d", x)
	case float64:
		if float64(int64(x)) == x {
			return fmt.Sprintf("%d", int64(x))
		}
		return fmt.Sprintf("%g", x)
	case *StructVal:
		parts := []string{}
		for k, val := range x.Fields {
			parts = append(parts, k+":"+sval(val))
		}
		return x.Name + "{" + strings.Join(parts, ", ") + "}"
	case []Value:
		parts := []string{}
		for _, it := range x {
			parts = append(parts, sval(it))
		}
		return "[" + strings.Join(parts, ", ") + "]"
	case map[string]Value:
		b, _ := json.Marshal(toJSON(x))
		return string(b)
	case *BuiltinFn:
		return "<builtin " + x.Name + ">"
	case *FuncVal:
		return "<function " + x.Def.Name + ">"
	default:
		return fmt.Sprintf("%v", v)
	}
}

func toInt(v Value) int64 {
	switch x := v.(type) {
	case int64:
		return x
	case int:
		return int64(x)
	case float64:
		return int64(x)
	case bool:
		if x {
			return 1
		}
		return 0
	case string:
		n, _ := strconvParseInt(x)
		return n
	default:
		return 0
	}
}
func toFloat(v Value) float64 {
	switch x := v.(type) {
	case float64:
		return x
	case int64:
		return float64(x)
	case int:
		return float64(x)
	case string:
		f, err := strconvParseFloat(x)
		if err != nil {
			return 0
		}
		return f
	default:
		return 0
	}
}
func strconvParseInt(s string) (int64, error) {
	var n int64
	_, err := fmt.Sscanf(s, "%d", &n)
	return n, err
}
func truthy(v Value) bool {
	switch x := v.(type) {
	case nil:
		return false
	case bool:
		return x
	case int64:
		return x != 0
	case int:
		return x != 0
	case float64:
		return x != 0
	case string:
		return x != ""
	case []Value:
		return len(x) > 0
	case map[string]Value:
		return len(x) > 0
	default:
		return true
	}
}

func (e *Eval) installCBuiltins() {
	// C stdio / io (english style)
	e.Globals["show_text"] = &BuiltinFn{Name: "show_text", Fn: func(ev *Eval, args []Value) (Value, error) {
		for i, a := range args {
			if i > 0 {
				fmt.Print(" ")
			}
			fmt.Print(sval(a))
		}
		fmt.Println()
		return nil, nil
	}}
	e.Globals["print_text"] = e.Globals["show_text"]
	e.Globals["read_line"] = e.Globals["input"]
	e.Globals["read_text_file"] = e.Globals["file_read"]
	e.Globals["write_text_file"] = e.Globals["file_write"]
	e.Globals["append_text_file"] = &BuiltinFn{Name: "append_text_file", Fn: func(ev *Eval, args []Value) (Value, error) {
		if len(args) < 2 {
			return nil, fmt.Errorf("append_text_file expects path, data")
		}
		if os.Getenv("NOX_SAFE") == "1" || os.Getenv("NOX_ALLOW_FS") == "0" {
			return nil, fmt.Errorf("file append disabled by NOX_SAFE/NOX_ALLOW_FS")
		}
		f, err := os.OpenFile(sval(args[0]), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
		if err != nil {
			return nil, err
		}
		defer f.Close()
		_, err = f.WriteString(sval(args[1]))
		if err != nil {
			return nil, err
		}
		return true, nil
	}}
	e.Globals["file_exists"] = e.Globals["file_exists"]
	e.Globals["format_text"] = e.Globals["sprintf"]

	// C string / text
	e.Globals["length_of_text"] = &BuiltinFn{Name: "length_of_text", Fn: func(ev *Eval, args []Value) (Value, error) {
		if len(args) < 1 {
			return int64(0), nil
		}
		return int64(len([]rune(sval(args[0])))), nil
	}}
	e.Globals["join_text"] = &BuiltinFn{Name: "join_text", Fn: func(ev *Eval, args []Value) (Value, error) {
		sep := ""
		if len(args) > 0 {
			sep = sval(args[0])
		}
		parts := []string{}
		if len(args) > 1 {
			if arr, ok := args[1].([]Value); ok {
				for _, it := range arr {
					parts = append(parts, sval(it))
				}
			} else {
				for _, a := range args[1:] {
					parts = append(parts, sval(a))
				}
			}
		}
		return strings.Join(parts, sep), nil
	}}
	e.Globals["split_text"] = &BuiltinFn{Name: "split_text", Fn: func(ev *Eval, args []Value) (Value, error) {
		if len(args) < 2 {
			return []Value{}, nil
		}
		parts := strings.Split(sval(args[0]), sval(args[1]))
		out := []Value{}
		for _, p := range parts {
			out = append(out, p)
		}
		return out, nil
	}}
	e.Globals["trim_text"] = &BuiltinFn{Name: "trim_text", Fn: func(ev *Eval, args []Value) (Value, error) {
		if len(args) < 1 {
			return "", nil
		}
		return strings.TrimSpace(sval(args[0])), nil
	}}
	e.Globals["find_text"] = &BuiltinFn{Name: "find_text", Fn: func(ev *Eval, args []Value) (Value, error) {
		if len(args) < 2 {
			return int64(-1), nil
		}
		return int64(strings.Index(sval(args[0]), sval(args[1]))), nil
	}}
	e.Globals["replace_text"] = &BuiltinFn{Name: "replace_text", Fn: func(ev *Eval, args []Value) (Value, error) {
		if len(args) < 3 {
			return "", nil
		}
		return strings.ReplaceAll(sval(args[0]), sval(args[1]), sval(args[2])), nil
	}}
	e.Globals["text_starts_with"] = &BuiltinFn{Name: "text_starts_with", Fn: func(ev *Eval, args []Value) (Value, error) {
		if len(args) < 2 {
			return false, nil
		}
		return strings.HasPrefix(sval(args[0]), sval(args[1])), nil
	}}
	e.Globals["text_ends_with"] = &BuiltinFn{Name: "text_ends_with", Fn: func(ev *Eval, args []Value) (Value, error) {
		if len(args) < 2 {
			return false, nil
		}
		return strings.HasSuffix(sval(args[0]), sval(args[1])), nil
	}}
	e.Globals["make_uppercase"] = &BuiltinFn{Name: "make_uppercase", Fn: func(ev *Eval, args []Value) (Value, error) {
		if len(args) < 1 {
			return "", nil
		}
		return strings.ToUpper(sval(args[0])), nil
	}}
	e.Globals["make_lowercase"] = &BuiltinFn{Name: "make_lowercase", Fn: func(ev *Eval, args []Value) (Value, error) {
		if len(args) < 1 {
			return "", nil
		}
		return strings.ToLower(sval(args[0])), nil
	}}
	e.Globals["text_contains"] = &BuiltinFn{Name: "text_contains", Fn: func(ev *Eval, args []Value) (Value, error) {
		if len(args) < 2 {
			return false, nil
		}
		return strings.Contains(sval(args[0]), sval(args[1])), nil
	}}
	e.Globals["compare_text"] = &BuiltinFn{Name: "compare_text", Fn: func(ev *Eval, args []Value) (Value, error) {
		if len(args) < 2 {
			return int64(0), nil
		}
		return int64(strings.Compare(sval(args[0]), sval(args[1]))), nil
	}}

	// C math
	e.Globals["square_root_of"] = &BuiltinFn{Name: "square_root_of", Fn: func(ev *Eval, args []Value) (Value, error) {
		if len(args) < 1 {
			return 0.0, nil
		}
		return math.Sqrt(toFloat(args[0])), nil
	}}
	e.Globals["power_of"] = &BuiltinFn{Name: "power_of", Fn: func(ev *Eval, args []Value) (Value, error) {
		if len(args) < 2 {
			return 0.0, nil
		}
		return math.Pow(toFloat(args[0]), toFloat(args[1])), nil
	}}
	e.Globals["absolute_value"] = &BuiltinFn{Name: "absolute_value", Fn: func(ev *Eval, args []Value) (Value, error) {
		if len(args) < 1 {
			return 0.0, nil
		}
		return math.Abs(toFloat(args[0])), nil
	}}
	e.Globals["round_down"] = &BuiltinFn{Name: "round_down", Fn: func(ev *Eval, args []Value) (Value, error) {
		if len(args) < 1 {
			return 0.0, nil
		}
		return math.Floor(toFloat(args[0])), nil
	}}
	e.Globals["round_up"] = &BuiltinFn{Name: "round_up", Fn: func(ev *Eval, args []Value) (Value, error) {
		if len(args) < 1 {
			return 0.0, nil
		}
		return math.Ceil(toFloat(args[0])), nil
	}}
	e.Globals["round_nearest"] = &BuiltinFn{Name: "round_nearest", Fn: func(ev *Eval, args []Value) (Value, error) {
		if len(args) < 1 {
			return 0.0, nil
		}
		return math.Round(toFloat(args[0])), nil
	}}
	e.Globals["remainder_of"] = &BuiltinFn{Name: "remainder_of", Fn: func(ev *Eval, args []Value) (Value, error) {
		if len(args) < 2 {
			return 0.0, nil
		}
		return math.Mod(toFloat(args[0]), toFloat(args[1])), nil
	}}
	e.Globals["sine_of"] = &BuiltinFn{Name: "sine_of", Fn: func(ev *Eval, args []Value) (Value, error) {
		if len(args) < 1 {
			return 0.0, nil
		}
		return math.Sin(toFloat(args[0])), nil
	}}
	e.Globals["cosine_of"] = &BuiltinFn{Name: "cosine_of", Fn: func(ev *Eval, args []Value) (Value, error) {
		if len(args) < 1 {
			return 0.0, nil
		}
		return math.Cos(toFloat(args[0])), nil
	}}
	e.Globals["tangent_of"] = &BuiltinFn{Name: "tangent_of", Fn: func(ev *Eval, args []Value) (Value, error) {
		if len(args) < 1 {
			return 0.0, nil
		}
		return math.Tan(toFloat(args[0])), nil
	}}
	e.Globals["natural_log_of"] = &BuiltinFn{Name: "natural_log_of", Fn: func(ev *Eval, args []Value) (Value, error) {
		if len(args) < 1 {
			return 0.0, nil
		}
		return math.Log(toFloat(args[0])), nil
	}}
	e.Globals["log_base_10_of"] = &BuiltinFn{Name: "log_base_10_of", Fn: func(ev *Eval, args []Value) (Value, error) {
		if len(args) < 1 {
			return 0.0, nil
		}
		return math.Log10(toFloat(args[0])), nil
	}}
	e.Globals["smallest_of"] = &BuiltinFn{Name: "smallest_of", Fn: func(ev *Eval, args []Value) (Value, error) {
		if len(args) < 2 {
			return 0.0, nil
		}
		return math.Min(toFloat(args[0]), toFloat(args[1])), nil
	}}
	e.Globals["largest_of"] = &BuiltinFn{Name: "largest_of", Fn: func(ev *Eval, args []Value) (Value, error) {
		if len(args) < 2 {
			return 0.0, nil
		}
		return math.Max(toFloat(args[0]), toFloat(args[1])), nil
	}}

	// C stdlib / memory / convert
	e.Globals["to_whole_number"] = e.Globals["int"]
	e.Globals["to_number"] = &BuiltinFn{Name: "to_number", Fn: func(ev *Eval, args []Value) (Value, error) {
		if len(args) < 1 {
			return 0.0, nil
		}
		return toFloat(args[0]), nil
	}}
	e.Globals["to_text"] = e.Globals["str"]
	e.Globals["number_to_text"] = e.Globals["str"]
	e.Globals["text_to_number"] = &BuiltinFn{Name: "text_to_number", Fn: func(ev *Eval, args []Value) (Value, error) {
		if len(args) < 1 {
			return 0.0, nil
		}
		return toFloat(args[0]), nil
	}}
	e.Globals["random_number"] = &BuiltinFn{Name: "random_number", Fn: func(ev *Eval, args []Value) (Value, error) { return rand.Float64(), nil }}
	e.Globals["random_up_to"] = &BuiltinFn{Name: "random_up_to", Fn: func(ev *Eval, args []Value) (Value, error) {
		n := int64(100)
		if len(args) > 0 {
			n = toInt(args[0])
		}
		if n <= 0 {
			n = 1
		}
		return int64(rand.Intn(int(n))), nil
	}}
	e.Globals["stop_program"] = &BuiltinFn{Name: "stop_program", Fn: func(ev *Eval, args []Value) (Value, error) {
		code := 0
		if len(args) > 0 {
			code = int(toInt(args[0]))
		}
		os.Exit(code)
		return nil, nil
	}}
	e.Globals["get_environment_value"] = &BuiltinFn{Name: "get_environment_value", Fn: func(ev *Eval, args []Value) (Value, error) {
		if len(args) < 1 {
			return "", nil
		}
		return os.Getenv(sval(args[0])), nil
	}}
	e.Globals["env_get"] = e.Globals["get_environment_value"]
	e.Globals["env_set"] = &BuiltinFn{Name: "env_set", Fn: func(ev *Eval, args []Value) (Value, error) {
		if len(args) < 2 { return false, fmt.Errorf("env_set expects name, value") }
		return true, os.Setenv(sval(args[0]), sval(args[1]))
	}}
	e.Globals["cwd"] = &BuiltinFn{Name: "cwd", Fn: func(ev *Eval, args []Value) (Value, error) {
		d, err := os.Getwd(); if err != nil { return "", err }; return d, nil
	}}
	e.Globals["args_list"] = &BuiltinFn{Name: "args_list", Fn: func(ev *Eval, args []Value) (Value, error) {
		out := []Value{}; for _, a := range os.Args { out = append(out, a) }; return out, nil
	}}
	e.Globals["run_command"] = &BuiltinFn{Name: "run_command", Fn: func(ev *Eval, args []Value) (Value, error) {
		if len(args) < 1 { return "", fmt.Errorf("run_command expects command") }
		if os.Getenv("NOX_SAFE") == "1" || os.Getenv("NOX_ALLOW_RUN") == "0" {
			return "", fmt.Errorf("process.run disabled by NOX_SAFE/NOX_ALLOW_RUN")
		}
		cmd := exec.Command("/bin/sh", "-lc", sval(args[0]))
		b, err := cmd.CombinedOutput()
		return string(b), err
	}}

	// C time
	e.Globals["current_time_text"] = e.Globals["time_now"]
	e.Globals["current_timestamp"] = e.Globals["time_unix"]
	e.Globals["sleep_for_milliseconds"] = e.Globals["time_sleep"]

	// C ctype / characters
	e.Globals["is_letter"] = &BuiltinFn{Name: "is_letter", Fn: func(ev *Eval, args []Value) (Value, error) {
		if len(args) < 1 {
			return false, nil
		}
		s := sval(args[0])
		if s == "" {
			return false, nil
		}
		for _, r := range s {
			if !unicode.IsLetter(r) {
				return false, nil
			}
		}
		return true, nil
	}}
	e.Globals["is_digit"] = &BuiltinFn{Name: "is_digit", Fn: func(ev *Eval, args []Value) (Value, error) {
		if len(args) < 1 {
			return false, nil
		}
		s := sval(args[0])
		if s == "" {
			return false, nil
		}
		for _, r := range s {
			if !unicode.IsDigit(r) {
				return false, nil
			}
		}
		return true, nil
	}}
	e.Globals["is_space"] = &BuiltinFn{Name: "is_space", Fn: func(ev *Eval, args []Value) (Value, error) {
		if len(args) < 1 {
			return false, nil
		}
		s := sval(args[0])
		if s == "" {
			return false, nil
		}
		for _, r := range s {
			if !unicode.IsSpace(r) {
				return false, nil
			}
		}
		return true, nil
	}}
	e.Globals["is_uppercase_letter"] = &BuiltinFn{Name: "is_uppercase_letter", Fn: func(ev *Eval, args []Value) (Value, error) {
		if len(args) < 1 {
			return false, nil
		}
		s := sval(args[0])
		if s == "" {
			return false, nil
		}
		for _, r := range s {
			if !unicode.IsUpper(r) {
				return false, nil
			}
		}
		return true, nil
	}}
	e.Globals["is_lowercase_letter"] = &BuiltinFn{Name: "is_lowercase_letter", Fn: func(ev *Eval, args []Value) (Value, error) {
		if len(args) < 1 {
			return false, nil
		}
		s := sval(args[0])
		if s == "" {
			return false, nil
		}
		for _, r := range s {
			if !unicode.IsLower(r) {
				return false, nil
			}
		}
		return true, nil
	}}
	e.Globals["letter_to_uppercase"] = e.Globals["make_uppercase"]
	e.Globals["letter_to_lowercase"] = e.Globals["make_lowercase"]

	// data/list/map helpers (English style)
	e.Globals["length_of"] = &BuiltinFn{Name: "length_of", Fn: func(ev *Eval, args []Value) (Value, error) {
		if len(args) < 1 {
			return int64(0), nil
		}
		switch v := args[0].(type) {
		case string:
			return int64(len([]rune(v))), nil
		case []Value:
			return int64(len(v)), nil
		case map[string]Value:
			return int64(len(v)), nil
		default:
			return int64(0), nil
		}
	}}
	e.Globals["append_to_list"] = &BuiltinFn{Name: "append_to_list", Fn: func(ev *Eval, args []Value) (Value, error) {
		if len(args) < 2 {
			return nil, fmt.Errorf("append_to_list expects list, value")
		}
		arr, ok := args[0].([]Value)
		if !ok {
			return nil, fmt.Errorf("append_to_list expects list")
		}
		return append(arr, args[1]), nil
	}}
	e.Globals["add_to_list"] = e.Globals["append_to_list"]
	e.Globals["push_to_list"] = e.Globals["append_to_list"]
	e.Globals["appen_to_list"] = e.Globals["append_to_list"]
	e.Globals["remove_last"] = &BuiltinFn{Name: "remove_last", Fn: func(ev *Eval, args []Value) (Value, error) {
		if len(args) < 1 {
			return nil, fmt.Errorf("remove_last expects list")
		}
		arr, ok := args[0].([]Value)
		if !ok {
			return nil, fmt.Errorf("remove_last expects list")
		}
		if len(arr) == 0 {
			return arr, nil
		}
		return arr[:len(arr)-1], nil
	}}
	e.Globals["keys_of"] = &BuiltinFn{Name: "keys_of", Fn: func(ev *Eval, args []Value) (Value, error) {
		if len(args) < 1 {
			return []Value{}, nil
		}
		m, ok := args[0].(map[string]Value)
		if !ok {
			return []Value{}, nil
		}
		out := []Value{}
		for k := range m {
			out = append(out, k)
		}
		return out, nil
	}}
	e.Globals["values_of"] = &BuiltinFn{Name: "values_of", Fn: func(ev *Eval, args []Value) (Value, error) {
		if len(args) < 1 {
			return []Value{}, nil
		}
		m, ok := args[0].(map[string]Value)
		if !ok {
			return []Value{}, nil
		}
		out := []Value{}
		for _, v := range m {
			out = append(out, v)
		}
		return out, nil
	}}
	e.Globals["has_key"] = &BuiltinFn{Name: "has_key", Fn: func(ev *Eval, args []Value) (Value, error) {
		if len(args) < 2 {
			return false, nil
		}
		m, ok := args[0].(map[string]Value)
		if !ok {
			return false, nil
		}
		_, exists := m[sval(args[1])]
		return exists, nil
	}}
	e.Globals["map_make"] = &BuiltinFn{Name: "map_make", Fn: func(ev *Eval, args []Value) (Value, error) {
		out := map[string]Value{}
		for i := 0; i+1 < len(args); i += 2 {
			out[sval(args[i])] = args[i+1]
		}
		return out, nil
	}}
	e.Globals["map_get"] = &BuiltinFn{Name: "map_get", Fn: func(ev *Eval, args []Value) (Value, error) {
		if len(args) < 2 {
			return nil, nil
		}
		m, ok := args[0].(map[string]Value)
		if !ok {
			return nil, nil
		}
		key := sval(args[1])
		if v, exists := m[key]; exists {
			return v, nil
		}
		if len(args) >= 3 {
			return args[2], nil
		}
		return nil, nil
	}}
	e.Globals["map_set"] = &BuiltinFn{Name: "map_set", Fn: func(ev *Eval, args []Value) (Value, error) {
		if len(args) < 3 {
			return nil, fmt.Errorf("map_set expects map, key, value")
		}
		m, ok := args[0].(map[string]Value)
		if !ok {
			return nil, fmt.Errorf("map_set expects map")
		}
		m[sval(args[1])] = args[2]
		return m, nil
	}}
	e.Globals["map_delete"] = &BuiltinFn{Name: "map_delete", Fn: func(ev *Eval, args []Value) (Value, error) {
		if len(args) < 2 {
			return nil, nil
		}
		m, ok := args[0].(map[string]Value)
		if !ok {
			return args[0], nil
		}
		delete(m, sval(args[1]))
		return m, nil
	}}
	e.Globals["remove_key"] = e.Globals["map_delete"]
	e.Globals["map_has"] = e.Globals["has_key"]
	e.Globals["map_keys"] = e.Globals["keys_of"]
	e.Globals["map_values"] = e.Globals["values_of"]
	e.Globals["map_len"] = e.Globals["length_of"]
	e.Globals["map_merge"] = &BuiltinFn{Name: "map_merge", Fn: func(ev *Eval, args []Value) (Value, error) {
		out := map[string]Value{}
		for _, arg := range args {
			m, ok := arg.(map[string]Value)
			if !ok {
				continue
			}
			for k, v := range m {
				out[k] = v
			}
		}
		return out, nil
	}}
	e.Globals["contains_item"] = &BuiltinFn{Name: "contains_item", Fn: func(ev *Eval, args []Value) (Value, error) {
		if len(args) < 2 {
			return false, nil
		}
		arr, ok := args[0].([]Value)
		if !ok {
			return false, nil
		}
		needle := sval(args[1])
		for _, it := range arr {
			if sval(it) == needle {
				return true, nil
			}
		}
		return false, nil
	}}
	e.Globals["range_numbers"] = &BuiltinFn{Name: "range_numbers", Fn: func(ev *Eval, args []Value) (Value, error) {
		end := int64(0)
		if len(args) > 0 {
			end = toInt(args[0])
		}
		out := []Value{}
		for i := int64(0); i < end; i++ {
			out = append(out, i)
		}
		return out, nil
	}}
	e.Globals["range_from_to"] = &BuiltinFn{Name: "range_from_to", Fn: func(ev *Eval, args []Value) (Value, error) {
		start := int64(0)
		end := int64(0)
		if len(args) > 0 {
			start = toInt(args[0])
		}
		if len(args) > 1 {
			end = toInt(args[1])
		}
		out := []Value{}
		for i := start; i < end; i++ {
			out = append(out, i)
		}
		return out, nil
	}}
	e.Globals["size_of"] = e.Globals["length_of"]
}

// installNetBuiltins provides Noxium's small English-style HTTP server API.
// Handlers receive a map containing method, path, query, headers, and body.
func (e *Eval) installNetBuiltins() {
	e.Globals["http_server"] = &BuiltinFn{Name: "http_server", Fn: func(ev *Eval, args []Value) (Value, error) {
		host, port := "127.0.0.1", int64(8080)
		if len(args) > 0 && sval(args[0]) != "" {
			host = sval(args[0])
		}
		if len(args) > 1 {
			port = toInt(args[1])
		}
		if port < 1 || port > 65535 {
			return nil, fmt.Errorf("http_server: invalid port %d", port)
		}
		return &NoxiumHTTPServer{
			Addr: host + ":" + fmt.Sprint(port),
			Mux:  http.NewServeMux(),
			Eval: ev,
			Routes: map[string][]NoxiumHTTPRoute{},
		}, nil
	}}

	register := func(method string) *BuiltinFn {
		return &BuiltinFn{Name: "http_" + strings.ToLower(method), Fn: func(ev *Eval, args []Value) (Value, error) {
			if len(args) < 3 {
				return nil, fmt.Errorf("http_%s expects server, path, handler", strings.ToLower(method))
			}
			server, ok := args[0].(*NoxiumHTTPServer)
			if !ok {
				return nil, fmt.Errorf("http_%s expects an HTTP server", strings.ToLower(method))
			}
			path := sval(args[1])
			if path == "" || !strings.HasPrefix(path, "/") {
				return nil, fmt.Errorf("http_%s expects a route beginning with /", strings.ToLower(method))
			}
			handler := args[2]
			server.Lock.Lock()
			if server.Routes == nil { server.Routes = map[string][]NoxiumHTTPRoute{} }
			already := false
			for i, rt := range server.Routes[path] {
				if rt.Method == method { server.Routes[path][i].Handler = handler; already = true; break }
			}
			if !already {
				server.Routes[path] = append(server.Routes[path], NoxiumHTTPRoute{Method: method, Handler: handler})
			}
			first := len(server.Routes[path]) == 1 && !already
			server.Lock.Unlock()
			if first {
				p := path
				server.Mux.HandleFunc(p, func(w http.ResponseWriter, r *http.Request) {
					server.Lock.Lock()
					var h Value
					found := false
					for _, rt := range server.Routes[p] {
						if rt.Method == r.Method { h = rt.Handler; found = true; break }
					}
					server.Lock.Unlock()
					if !found {
						http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
						return
					}
					body, _ := io.ReadAll(io.LimitReader(r.Body, 4<<20))
					headers := map[string]Value{}
					for key, values := range r.Header {
						if len(values) > 0 { headers[key] = values[0] }
					}
					query := map[string]Value{}
					for key, values := range r.URL.Query() {
						if len(values) > 0 { query[key] = values[0] }
					}
					request := map[string]Value{
						"method":  r.Method,
						"path":    r.URL.Path,
						"query":   query,
						"headers": headers,
						"body":    string(body),
					}
					server.Lock.Lock()
					result, err := ev.callHTTPHandler(h, request)
					server.Lock.Unlock()
					if err != nil {
						http.Error(w, err.Error(), http.StatusInternalServerError)
						return
					}
					if resultMap, ok := result.(map[string]Value); ok {
						// support {status, headers, body, html} response maps
						if _, hasBody := resultMap["body"]; hasBody {
							status := 200
							if sv, ok := resultMap["status"]; ok { status = int(toFloat(sv)) }
							if hv, ok := resultMap["headers"].(map[string]Value); ok {
								for k, v := range hv { w.Header().Set(k, sval(v)) }
							}
							if w.Header().Get("Content-Type") == "" {
								w.Header().Set("Content-Type", "text/plain; charset=utf-8")
							}
							w.WriteHeader(status)
							_, _ = io.WriteString(w, sval(resultMap["body"]))
							return
						}
						if hv, ok := resultMap["html"]; ok {
							w.Header().Set("Content-Type", "text/html; charset=utf-8")
							_, _ = io.WriteString(w, sval(hv))
							return
						}
						w.Header().Set("Content-Type", "application/json; charset=utf-8")
						encoded, encodeErr := json.Marshal(toJSON(resultMap))
						if encodeErr != nil { http.Error(w, encodeErr.Error(), http.StatusInternalServerError); return }
						_, _ = w.Write(encoded)
						return
					}
					outBody := sval(result)
					ct := "text/plain; charset=utf-8"
					trimmed := strings.TrimSpace(strings.ToLower(outBody))
					if strings.HasPrefix(trimmed, "<!doctype html") || strings.HasPrefix(trimmed, "<html") {
						ct = "text/html; charset=utf-8"
					}
					w.Header().Set("Content-Type", ct)
					_, _ = io.WriteString(w, outBody)
				})
			}
			return true, nil
		}}
	}
	e.Globals["http_get"] = register("GET")
	e.Globals["http_post"] = register("POST")
	e.Globals["http_put"] = register("PUT")
	e.Globals["http_delete"] = register("DELETE")
	e.Globals["http_start"] = &BuiltinFn{Name: "http_start", Fn: func(ev *Eval, args []Value) (Value, error) {
		if len(args) < 1 {
			return nil, errors.New("http_start expects a server")
		}
		server, ok := args[0].(*NoxiumHTTPServer)
		if !ok {
			return nil, errors.New("http_start expects an HTTP server")
		}
		if os.Getenv("NOX_SAFE") == "1" || os.Getenv("NOX_ALLOW_NET") == "0" {
			return nil, errors.New("network start disabled by NOX_SAFE/NOX_ALLOW_NET")
		}
		server.Server = &http.Server{Addr: server.Addr, Handler: server.Mux}
		if err := server.Server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			return nil, err
		}
		return nil, nil
	}}
	e.Globals["http_stop"] = &BuiltinFn{Name: "http_stop", Fn: func(ev *Eval, args []Value) (Value, error) {
		if len(args) < 1 {
			return nil, errors.New("http_stop expects a server")
		}
		server, ok := args[0].(*NoxiumHTTPServer)
		if !ok || server.Server == nil {
			return false, nil
		}
		return true, server.Server.Close()
	}}
	e.Globals["http_json"] = &BuiltinFn{Name: "http_json", Fn: func(ev *Eval, args []Value) (Value, error) {
		if len(args) == 0 {
			return "null", nil
		}
		encoded, err := json.Marshal(toJSON(args[0]))
		return string(encoded), err
	}}
	e.Globals["http_status"] = &BuiltinFn{Name: "http_status", Fn: func(ev *Eval, args []Value) (Value, error) {
		if len(args) == 0 {
			return map[string]Value{"status": int64(http.StatusOK), "body": ""}, nil
		}
		status := toInt(args[0])
		body := Value("")
		if len(args) > 1 {
			body = args[1]
		}
		return map[string]Value{"status": status, "body": body}, nil
	}}
}

func (e *Eval) callHTTPHandler(handler Value, request map[string]Value) (Value, error) {
	switch fn := handler.(type) {
	case *BuiltinFn:
		return fn.Fn(e, []Value{request})
	case *FuncVal:
		return e.callFunc(fn.Def, []Value{request}, e.Globals)
	default:
		return nil, fmt.Errorf("HTTP route handler is not callable: %T", handler)
	}
}

// installMicroservicesBuiltins builds a small batteries-included service layer
// on top of c net. A service is a map containing metadata and its HTTP server.

func (e *Eval) installMicroservicesBuiltins() {
	e.Globals["microservice"] = &BuiltinFn{Name: "microservice", Fn: func(ev *Eval, args []Value) (Value, error) {
		name, version, host := "noxium-service", "0.1.0", "127.0.0.1"
		port := int64(8080)
		if len(args) > 0 && sval(args[0]) != "" {
			name = sval(args[0])
		}
		if len(args) > 1 && sval(args[1]) != "" {
			version = sval(args[1])
		}
		if len(args) > 2 && sval(args[2]) != "" {
			host = sval(args[2])
		}
		if len(args) > 3 {
			port = toInt(args[3])
		}
		serverValue, err := e.Globals["http_server"].(*BuiltinFn).Fn(ev, []Value{host, port})
		if err != nil {
			return nil, err
		}
		service := map[string]Value{
			"name":       name,
			"version":    version,
			"host":       host,
			"port":       port,
			"status":     "starting",
			"server":     serverValue,
			"routes":     []Value{},
			"created_at": time.Now().UTC().Format(time.RFC3339),
		}
		// Every service gets operational endpoints automatically.
		health := &BuiltinFn{Name: name + "_health", Fn: func(ev *Eval, args []Value) (Value, error) {
			return map[string]Value{
				"service": service["name"],
				"version": service["version"],
				"status":  service["status"],
				"healthy": true,
			}, nil
		}}
		info := &BuiltinFn{Name: name + "_info", Fn: func(ev *Eval, args []Value) (Value, error) {
			return map[string]Value{
				"name":       service["name"],
				"version":    service["version"],
				"host":       service["host"],
				"port":       service["port"],
				"status":     service["status"],
				"created_at": service["created_at"],
			}, nil
		}}
		get := e.Globals["http_get"].(*BuiltinFn)
		if _, err := get.Fn(ev, []Value{serverValue, "/health", health}); err != nil {
			return nil, err
		}
		if _, err := get.Fn(ev, []Value{serverValue, "/info", info}); err != nil {
			return nil, err
		}
		return service, nil
	}}

	e.Globals["service_route"] = &BuiltinFn{Name: "service_route", Fn: func(ev *Eval, args []Value) (Value, error) {
		if len(args) < 4 {
			return nil, errors.New("service_route expects service, method, path, handler")
		}
		service, ok := args[0].(map[string]Value)
		if !ok {
			return nil, errors.New("service_route expects a microservice")
		}
		server := service["server"]
		method := strings.ToUpper(sval(args[1]))
		path := args[2]
		handler := args[3]
		var fn *BuiltinFn
		switch method {
		case "GET":
			fn, ok = e.Globals["http_get"].(*BuiltinFn)
		case "POST":
			fn, ok = e.Globals["http_post"].(*BuiltinFn)
		case "PUT":
			fn, ok = e.Globals["http_put"].(*BuiltinFn)
		case "DELETE":
			fn, ok = e.Globals["http_delete"].(*BuiltinFn)
		default:
			return nil, fmt.Errorf("unsupported service method: %s", method)
		}
		if !ok {
			return nil, errors.New("HTTP module is unavailable")
		}
		if _, err := fn.Fn(ev, []Value{server, path, handler}); err != nil {
			return nil, err
		}
		routes, _ := service["routes"].([]Value)
		service["routes"] = append(routes, map[string]Value{"method": method, "path": path})
		return true, nil
	}}

	e.Globals["service_start"] = &BuiltinFn{Name: "service_start", Fn: func(ev *Eval, args []Value) (Value, error) {
		if len(args) < 1 {
			return nil, errors.New("service_start expects a microservice")
		}
		service, ok := args[0].(map[string]Value)
		if !ok {
			return nil, errors.New("service_start expects a microservice")
		}
		service["status"] = "online"
		serverFn := e.Globals["http_start"].(*BuiltinFn)
		return serverFn.Fn(ev, []Value{service["server"]})
	}}
	e.Globals["service_info"] = &BuiltinFn{Name: "service_info", Fn: func(ev *Eval, args []Value) (Value, error) {
		if len(args) < 1 {
			return nil, errors.New("service_info expects a microservice")
		}
		service, ok := args[0].(map[string]Value)
		if !ok {
			return nil, errors.New("service_info expects a microservice")
		}
		info := map[string]Value{}
		for _, key := range []string{"name", "version", "host", "port", "status", "created_at"} {
			info[key] = service[key]
		}
		return info, nil
	}}
	e.Globals["service_health"] = &BuiltinFn{Name: "service_health", Fn: func(ev *Eval, args []Value) (Value, error) {
		if len(args) < 1 {
			return nil, errors.New("service_health expects a microservice")
		}
		service, ok := args[0].(map[string]Value)
		if !ok {
			return nil, errors.New("service_health expects a microservice")
		}
		return map[string]Value{"status": service["status"], "healthy": service["status"] == "online"}, nil
	}}
	e.installPlainEnglishAliases()
}

// installAdvancedModules installs the ten Noxium expansion modules. They are
// intentionally small, dependency-free primitives that compose with Noxium's
// existing data, file, HTTP, and crypto APIs.
func domainTargetMap(v Value) (map[string]Value, error) {
	m, ok := v.(map[string]Value)
	if !ok { return nil, errors.New("expected web app/server map") }
	return m, nil
}

func domainPort(m map[string]Value) int {
	if p, ok := m["port"]; ok { return int(toFloat(p)) }
	if srv, ok := m["server"].(map[string]Value); ok {
		if p, ok2 := srv["port"]; ok2 { return int(toFloat(p)) }
	}
	return 80
}

func domainHost(m map[string]Value) string {
	if d, ok := m["domain"]; ok && sval(d) != "" { return sval(d) }
	if h, ok := m["host"]; ok && sval(h) != "" { return sval(h) }
	if srv, ok := m["server"].(map[string]Value); ok {
		if h, ok2 := srv["host"]; ok2 && sval(h) != "" { return sval(h) }
	}
	return "127.0.0.1"
}

func ensureHostsEntry(domain, ip string) (bool, string) {
	if domain == "" { return false, "domain is empty" }
	if ip == "" { ip = "127.0.0.1" }
	// basic validation
	for _, r := range domain {
		if !((r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' || r == '.') {
			return false, "invalid domain name"
		}
	}
	const hostsPath = "/etc/hosts"
	b, err := os.ReadFile(hostsPath)
	if err == nil {
		for _, line := range strings.Split(string(b), "\n") {
			line = strings.TrimSpace(line)
			if line == "" || strings.HasPrefix(line, "#") { continue }
			fields := strings.Fields(line)
			if len(fields) < 2 { continue }
			for _, f := range fields[1:] {
				if strings.EqualFold(f, domain) { return true, "already mapped in /etc/hosts" }
			}
		}
	}
	entry := fmt.Sprintf("%s %s\n", ip, domain)
	// try direct write
	f, err := os.OpenFile(hostsPath, os.O_APPEND|os.O_WRONLY, 0644)
	if err == nil {
		defer f.Close()
		if _, werr := f.WriteString(entry); werr == nil { return true, "added to /etc/hosts" }
	}
	// try sudo -n tee
	cmd := exec.Command("sudo", "-n", "tee", "-a", hostsPath)
	cmd.Stdin = strings.NewReader(entry)
	if out, err := cmd.CombinedOutput(); err == nil {
		_ = out
		return true, "added to /etc/hosts (sudo)"
	}
	// try sudo -n bash -c
	cmd2 := exec.Command("sudo", "-n", "bash", "-c", fmt.Sprintf("printf '%s' >> %s", entry, hostsPath))
	if out, err := cmd2.CombinedOutput(); err == nil {
		_ = out
		return true, "added to /etc/hosts (sudo)"
	}
	return false, "could not auto-write /etc/hosts; run: echo '" + ip + " " + domain + "' | sudo tee -a /etc/hosts"
}

func (e *Eval) installDomainBuiltins() {
	e.Globals["use_domain"] = &BuiltinFn{Name: "use_domain", Fn: func(ev *Eval, args []Value) (Value, error) {
		if len(args) < 2 { return nil, errors.New("use_domain expects app/server and domain") }
		m, err := domainTargetMap(args[0])
		if err != nil { return nil, err }
		name := strings.TrimSpace(sval(args[1]))
		if name == "" { return nil, errors.New("use_domain: domain cannot be empty") }
		m["domain"] = name
		ip := "127.0.0.1"
		if h := domainHost(m); h != "" && h != "0.0.0.0" { ip = h }
		ok, msg := ensureHostsEntry(name, ip)
		port := domainPort(m)
		link := fmt.Sprintf("http://%s", name)
		if port != 80 && port != 0 { link = fmt.Sprintf("http://%s:%d", name, port) }
		m["url"] = link
		return map[string]Value{"ok": ok, "domain": name, "url": link, "hosts": msg, "ip": ip, "port": float64(port)}, nil
	}}

	e.Globals["web_link"] = &BuiltinFn{Name: "web_link", Fn: func(ev *Eval, args []Value) (Value, error) {
		if len(args) < 1 { return nil, errors.New("web_link expects app/server") }
		m, err := domainTargetMap(args[0])
		if err != nil { return nil, err }
		if u, ok := m["url"]; ok && sval(u) != "" { return sval(u), nil }
		host := domainHost(m); port := domainPort(m)
		if port == 80 || port == 0 { return "http://" + host, nil }
		return fmt.Sprintf("http://%s:%d", host, port), nil
	}}

	e.Globals["domain_info"] = &BuiltinFn{Name: "domain_info", Fn: func(ev *Eval, args []Value) (Value, error) {
		if len(args) < 1 { return nil, errors.New("domain_info expects app/server") }
		m, err := domainTargetMap(args[0])
		if err != nil { return nil, err }
		return map[string]Value{"domain": m["domain"], "host": domainHost(m), "port": float64(domainPort(m)), "url": m["url"]}, nil
	}}

	e.Globals["add_domain_host"] = &BuiltinFn{Name: "add_domain_host", Fn: func(ev *Eval, args []Value) (Value, error) {
		if len(args) < 1 { return nil, errors.New("add_domain_host expects domain [ip]") }
		name := sval(args[0]); ip := "127.0.0.1"
		if len(args) > 1 { ip = sval(args[1]) }
		ok, msg := ensureHostsEntry(name, ip)
		return map[string]Value{"ok": ok, "domain": name, "ip": ip, "message": msg}, nil
	}}

	e.Globals["make_public_domain_config"] = &BuiltinFn{Name: "make_public_domain_config", Fn: func(ev *Eval, args []Value) (Value, error) {
		if len(args) < 2 { return nil, errors.New("make_public_domain_config expects domain and port [out_path]") }
		name := sval(args[0]); port := int(toFloat(args[1]))
		out := "Caddyfile"
		if len(args) > 2 && sval(args[2]) != "" { out = sval(args[2]) }
		caddy := fmt.Sprintf("%s {\n\treverse_proxy 127.0.0.1:%d\n}\n", name, port)
		if err := os.WriteFile(out, []byte(caddy), 0644); err != nil { return nil, err }
		nginx := fmt.Sprintf("server {\n    listen 80;\n    server_name %s;\n    location / {\n        proxy_pass http://127.0.0.1:%d;\n        proxy_set_header Host $host;\n        proxy_set_header X-Real-IP $remote_addr;\n    }\n}\n", name, port)
		nginxPath := strings.TrimSuffix(out, filepath.Ext(out)) + ".nginx.conf"
		_ = os.WriteFile(nginxPath, []byte(nginx), 0644)
		dns := fmt.Sprintf("Public domain setup for %s:\n1. Point DNS A record: %s -> YOUR_SERVER_PUBLIC_IP\n2. Open ports 80/443 on your server/firewall\n3. Run Caddy (auto HTTPS): caddy run --config %s\n   OR use nginx config: %s\n4. Start your Noxium app on port %d\n", name, name, out, nginxPath, port)
		dnsPath := strings.TrimSuffix(out, filepath.Ext(out)) + ".dns.txt"
		_ = os.WriteFile(dnsPath, []byte(dns), 0644)
		return map[string]Value{"ok": true, "domain": name, "port": float64(port), "caddy_file": out, "nginx_file": nginxPath, "dns_file": dnsPath, "caddy": caddy}, nil
	}}
}

func (e *Eval) installWebforgeBuiltins() {
	e.Globals["make_web_app"] = &BuiltinFn{Name: "make_web_app", Fn: func(ev *Eval, args []Value) (Value, error) {
		if len(args) < 2 { return nil, errors.New("make_web_app expects host and port") }
		server, err := e.Globals["http_server"].(*BuiltinFn).Fn(ev, []Value{args[0], args[1]})
		if err != nil { return nil, err }
		return map[string]Value{"kind":"webforge_app","host":args[0],"port":args[1],"server":server,"pages":[]Value{}}, nil
	}}
	e.Globals["web_page"] = &BuiltinFn{Name: "web_page", Fn: func(ev *Eval, args []Value) (Value, error) {
		if len(args) < 3 { return nil, errors.New("web_page expects app, route, file") }
		app, ok := args[0].(map[string]Value); if !ok { return nil, errors.New("web_page expects a web app") }
		server := app["server"]
		route := sval(args[1])
		file := sval(args[2])
		content, err := os.ReadFile(file)
		if err != nil { return nil, fmt.Errorf("web_page: cannot read %s: %w", file, err) }
		html := string(content)
		if strings.HasSuffix(strings.ToLower(file), ".wf") {
			html = compileWF(string(content))
		}
		handler := &BuiltinFn{Name: "web_page_handler", Fn: func(ev *Eval, _ []Value) (Value, error) {
			return html, nil
		}}
		_, err = e.Globals["http_get"].(*BuiltinFn).Fn(ev, []Value{server, route, handler})
		if err != nil { return nil, err }
		app["pages"] = append(app["pages"].([]Value), map[string]Value{"route":route, "file":file})
		return true, nil
	}}
	e.Globals["web_api_get"] = &BuiltinFn{Name: "web_api_get", Fn: func(ev *Eval, args []Value) (Value, error) {
		if len(args) < 3 { return nil, errors.New("web_api_get expects app, path, handler") }
		app, ok := args[0].(map[string]Value); if !ok { return nil, errors.New("web_api_get expects a web app") }
		return e.Globals["http_get"].(*BuiltinFn).Fn(ev, []Value{app["server"], args[1], args[2]})
	}}
	e.Globals["web_api_post"] = &BuiltinFn{Name: "web_api_post", Fn: func(ev *Eval, args []Value) (Value, error) {
		if len(args) < 3 { return nil, errors.New("web_api_post expects app, path, handler") }
		app, ok := args[0].(map[string]Value); if !ok { return nil, errors.New("web_api_post expects a web app") }
		return e.Globals["http_post"].(*BuiltinFn).Fn(ev, []Value{app["server"], args[1], args[2]})
	}}
	e.Globals["web_api_put"] = &BuiltinFn{Name: "web_api_put", Fn: func(ev *Eval, args []Value) (Value, error) {
		if len(args) < 3 { return nil, errors.New("web_api_put expects app, path, handler") }
		app, ok := args[0].(map[string]Value); if !ok { return nil, errors.New("web_api_put expects a web app") }
		return e.Globals["http_put"].(*BuiltinFn).Fn(ev, []Value{app["server"], args[1], args[2]})
	}}
	e.Globals["web_api_delete"] = &BuiltinFn{Name: "web_api_delete", Fn: func(ev *Eval, args []Value) (Value, error) {
		if len(args) < 3 { return nil, errors.New("web_api_delete expects app, path, handler") }
		app, ok := args[0].(map[string]Value); if !ok { return nil, errors.New("web_api_delete expects a web app") }
		return e.Globals["http_delete"].(*BuiltinFn).Fn(ev, []Value{app["server"], args[1], args[2]})
	}}
	e.Globals["start_web_app"] = &BuiltinFn{Name: "start_web_app", Fn: func(ev *Eval, args []Value) (Value, error) {
		if len(args) < 1 { return nil, errors.New("start_web_app expects app") }
		app, ok := args[0].(map[string]Value); if !ok { return nil, errors.New("start_web_app expects a web app") }
		return e.Globals["http_start"].(*BuiltinFn).Fn(ev, []Value{app["server"]})
	}}
}

func (e *Eval) installPlainEnglishAliases() {
	// Plain-English aliases (JSON/REST/Microservices unified)
	e.Globals["make_api"] = e.Globals["http_server"]
	e.Globals["start_api"] = e.Globals["http_start"]
	e.Globals["stop_api"] = e.Globals["http_stop"]
	e.Globals["api_get"] = e.Globals["http_get"]
	e.Globals["api_post"] = e.Globals["http_post"]
	e.Globals["api_put"] = e.Globals["http_put"]
	e.Globals["api_delete"] = e.Globals["http_delete"]
	e.Globals["add_get_route"] = e.Globals["http_get"]
	e.Globals["add_post_route"] = e.Globals["http_post"]
	e.Globals["add_put_route"] = e.Globals["http_put"]
	e.Globals["add_delete_route"] = e.Globals["http_delete"]
	e.Globals["json_text"] = e.Globals["json_encode"]
	e.Globals["json_read"] = e.Globals["json_decode"]
	e.Globals["json_body"] = &BuiltinFn{Name: "json_body", Fn: func(ev *Eval, args []Value) (Value, error) {
		if len(args) < 1 { return nil, errors.New("json_body expects request") }
		req, ok := args[0].(map[string]Value)
		if !ok { return nil, errors.New("json_body expects request map") }
		body := sval(req["body"])
		if strings.TrimSpace(body) == "" { return map[string]Value{}, nil }
		var v any
		if err := json.Unmarshal([]byte(body), &v); err != nil { return nil, err }
		return fromJSON(v), nil
	}}
	e.Globals["json_reply"] = &BuiltinFn{Name: "json_reply", Fn: func(ev *Eval, args []Value) (Value, error) {
		if len(args) < 1 { return nil, nil }
		return args[0], nil
	}}
	e.Globals["make_service"] = e.Globals["microservice"]
	e.Globals["start_service"] = e.Globals["service_start"]
	e.Globals["service_get"] = &BuiltinFn{Name: "service_get", Fn: func(ev *Eval, args []Value) (Value, error) {
		// service_get(service, path, handler)
		return e.Globals["service_route"].(*BuiltinFn).Fn(ev, append([]Value{args[0], "GET"}, args[1:]...))
	}}
	e.Globals["service_post"] = &BuiltinFn{Name: "service_post", Fn: func(ev *Eval, args []Value) (Value, error) {
		return e.Globals["service_route"].(*BuiltinFn).Fn(ev, append([]Value{args[0], "POST"}, args[1:]...))
	}}
	e.Globals["service_put"] = &BuiltinFn{Name: "service_put", Fn: func(ev *Eval, args []Value) (Value, error) {
		return e.Globals["service_route"].(*BuiltinFn).Fn(ev, append([]Value{args[0], "PUT"}, args[1:]...))
	}}
	e.Globals["service_delete"] = &BuiltinFn{Name: "service_delete", Fn: func(ev *Eval, args []Value) (Value, error) {
		return e.Globals["service_route"].(*BuiltinFn).Fn(ev, append([]Value{args[0], "DELETE"}, args[1:]...))
	}}


}

func (e *Eval) installAdvancedModules() {
	vault := map[string]string{}

	// noxchart: plain-English data + chart module (data ops in Go, chart render via python3/matplotlib).
	e.Globals["load_csv"] = &BuiltinFn{Name: "load_csv", Fn: func(ev *Eval, args []Value) (Value, error) {
		if len(args) < 1 { return nil, errors.New("load_csv expects a file path") }
		b, err := os.ReadFile(sval(args[0])); if err != nil { return nil, err }
		r := csv.NewReader(strings.NewReader(string(b)))
		rows, err := r.ReadAll(); if err != nil { return nil, err }
		if len(rows) == 0 { return []Value{}, nil }
		headers := rows[0]
		out := []Value{}
		for _, row := range rows[1:] {
			m := map[string]Value{}
			for i, h := range headers {
				if i < len(row) { m[h] = parseCSVValue(row[i]) } else { m[h] = "" }
			}
			out = append(out, m)
		}
		return out, nil
	}}
	e.Globals["save_csv"] = &BuiltinFn{Name: "save_csv", Fn: func(ev *Eval, args []Value) (Value, error) {
		if len(args) < 2 { return nil, errors.New("save_csv expects rows and file path") }
		rows, ok := args[0].([]Value); if !ok { return nil, errors.New("save_csv expects a list of maps") }
		path := sval(args[1])
		if len(rows) == 0 { return os.WriteFile(path, []byte(""), 0644) == nil, nil }
		headers := []string{}; seen := map[string]bool{}
		for _, rv := range rows { if m, ok := rv.(map[string]Value); ok { for k := range m { if !seen[k] { seen[k]=true; headers=append(headers,k) } } } }
		sort.Strings(headers)
		var buf strings.Builder; w := csv.NewWriter(&buf); _ = w.Write(headers)
		for _, rv := range rows { m,_ := rv.(map[string]Value); line := []string{}; for _, h := range headers { line = append(line, sval(m[h])) }; _ = w.Write(line) }
		w.Flush(); return true, os.WriteFile(path, []byte(buf.String()), 0644)
	}}
	e.Globals["count_rows"] = &BuiltinFn{Name: "count_rows", Fn: func(ev *Eval, args []Value) (Value, error) {
		if len(args) < 1 { return 0, nil }; rows, ok := args[0].([]Value); if !ok { return 0, nil }; return int64(len(rows)), nil
	}}
	e.Globals["keep_rows_where"] = &BuiltinFn{Name: "keep_rows_where", Fn: func(ev *Eval, args []Value) (Value, error) {
		if len(args) < 3 { return nil, errors.New("keep_rows_where expects rows, column, value") }
		rows, ok := args[0].([]Value); if !ok { return nil, errors.New("keep_rows_where expects a list") }
		col, want := sval(args[1]), sval(args[2]); out := []Value{}
		for _, rv := range rows { if m, ok := rv.(map[string]Value); ok && sval(m[col]) == want { out = append(out, rv) } }
		return out, nil
	}}
	e.Globals["sort_rows_by"] = &BuiltinFn{Name: "sort_rows_by", Fn: func(ev *Eval, args []Value) (Value, error) {
		if len(args) < 3 { return nil, errors.New("sort_rows_by expects rows, column, up|down") }
		rowsIn, ok := args[0].([]Value); if !ok { return nil, errors.New("sort_rows_by expects a list") }
		col, dir := sval(args[1]), strings.ToLower(sval(args[2]))
		rows := append([]Value{}, rowsIn...)
		sort.SliceStable(rows, func(i,j int) bool {
			mi,_ := rows[i].(map[string]Value); mj,_ := rows[j].(map[string]Value)
			aNum, aErr := strconv.ParseFloat(sval(mi[col]), 64); bNum, bErr := strconv.ParseFloat(sval(mj[col]), 64)
			less := false
			if aErr == nil && bErr == nil { less = aNum < bNum } else { less = sval(mi[col]) < sval(mj[col]) }
			if dir == "down" || dir == "desc" { return !less }; return less
		})
		return rows, nil
	}}
	e.Globals["first_rows"] = &BuiltinFn{Name: "first_rows", Fn: func(ev *Eval, args []Value) (Value, error) {
		if len(args) < 2 { return nil, errors.New("first_rows expects rows and n") }
		rows, _ := args[0].([]Value); n := int(toInt(args[1])); if n < 0 { n = 0 }; if n > len(rows) { n = len(rows) }; return rows[:n], nil
	}}
	e.Globals["last_rows"] = &BuiltinFn{Name: "last_rows", Fn: func(ev *Eval, args []Value) (Value, error) {
		if len(args) < 2 { return nil, errors.New("last_rows expects rows and n") }
		rows, _ := args[0].([]Value); n := int(toInt(args[1])); if n < 0 { n = 0 }; if n > len(rows) { n = len(rows) }; return rows[len(rows)-n:], nil
	}}
	e.Globals["pick_columns"] = &BuiltinFn{Name: "pick_columns", Fn: func(ev *Eval, args []Value) (Value, error) {
		if len(args) < 2 { return nil, errors.New("pick_columns expects rows and columns list") }
		rows, _ := args[0].([]Value); cols, _ := args[1].([]Value); out := []Value{}
		for _, rv := range rows { m,_ := rv.(map[string]Value); nm := map[string]Value{}; for _, c := range cols { k:=sval(c); nm[k]=m[k] }; out = append(out, nm) }
		return out, nil
	}}
	e.Globals["column_values"] = &BuiltinFn{Name: "column_values", Fn: func(ev *Eval, args []Value) (Value, error) {
		if len(args) < 2 { return nil, errors.New("column_values expects rows and column") }
		rows, _ := args[0].([]Value); col := sval(args[1]); out := []Value{}
		for _, rv := range rows { m,_ := rv.(map[string]Value); out = append(out, m[col]) }; return out, nil
	}}
	e.Globals["sum_column"] = &BuiltinFn{Name: "sum_column", Fn: func(ev *Eval, args []Value) (Value, error) {
		if len(args) < 2 { return nil, errors.New("sum_column expects rows and column") }
		rows, _ := args[0].([]Value); col := sval(args[1]); total := 0.0
		for _, rv := range rows { m,_ := rv.(map[string]Value); if v,err := strconv.ParseFloat(sval(m[col]),64); err==nil { total += v } }
		return total, nil
	}}
	e.Globals["average_column"] = &BuiltinFn{Name: "average_column", Fn: func(ev *Eval, args []Value) (Value, error) {
		if len(args) < 2 { return nil, errors.New("average_column expects rows and column") }
		rows, _ := args[0].([]Value); col := sval(args[1]); total := 0.0; n := 0.0
		for _, rv := range rows { m,_ := rv.(map[string]Value); if v,err := strconv.ParseFloat(sval(m[col]),64); err==nil { total += v; n++ } }
		if n==0 { return 0.0, nil }; return total/n, nil
	}}
	e.Globals["group_sum"] = &BuiltinFn{Name: "group_sum", Fn: func(ev *Eval, args []Value) (Value, error) {
		if len(args) < 3 { return nil, errors.New("group_sum expects rows, group_column, value_column") }
		rows, _ := args[0].([]Value); gcol, vcol := sval(args[1]), sval(args[2]); order := []string{}; sums := map[string]float64{}
		for _, rv := range rows { m,_ := rv.(map[string]Value); k := sval(m[gcol]); if _,ok := sums[k]; !ok { order = append(order,k) }; if v,err := strconv.ParseFloat(sval(m[vcol]),64); err==nil { sums[k]+=v } }
		out := []Value{}; for _, k := range order { out = append(out, map[string]Value{gcol:k, vcol:sums[k]}) }; return out, nil
	}}
	chartFn := func(kind string) *BuiltinFn {
		return &BuiltinFn{Name: "make_" + kind + "_chart", Fn: func(ev *Eval, args []Value) (Value, error) {
			if len(args) < 5 { return nil, fmt.Errorf("make_%s_chart expects rows, x_col, y_col, title, out_file", kind) }
			rows, _ := args[0].([]Value); xcol, ycol, title, outPath := sval(args[1]), sval(args[2]), sval(args[3]), sval(args[4])
			xs := []string{}; ys := []float64{}
			for _, rv := range rows { m,_ := rv.(map[string]Value); xs = append(xs, sval(m[xcol])); v,err := strconv.ParseFloat(sval(m[ycol]),64); if err!=nil { v=0 }; ys = append(ys, v) }
			xj, _ := json.Marshal(xs); yj, _ := json.Marshal(ys)
			code := buildChartPy(kind, string(xj), string(yj), title, xcol, ycol, outPath)
			cmd := exec.Command("python3", "-c", code)
			out, err := cmd.CombinedOutput()
			if err != nil { return nil, fmt.Errorf("chart render failed: %v: %s", err, string(out)) }
			return outPath, nil
		}}
	}
	e.Globals["make_bar_chart"] = chartFn("bar")
	e.Globals["make_line_chart"] = chartFn("line")
	e.Globals["make_pie_chart"] = chartFn("pie")
	e.Globals["make_scatter_chart"] = chartFn("scatter")

	// c types: explicit runtime conversion and type inspection for programs
	// that intentionally use untyped struct fields and variables.
	change := &BuiltinFn{Name: "change_to", Fn: func(ev *Eval, args []Value) (Value, error) {
		if len(args) < 2 {
			return nil, errors.New("type_error: change_to expects a value and target type")
		}
		target := strings.ToLower(strings.TrimSpace(sval(args[1])))
		value := args[0]
		switch target {
		case "text", "string", "str":
			return sval(value), nil
		case "whole", "int", "integer":
			if n, err := strconvParseInt(strings.TrimSpace(sval(value))); err == nil {
				return n, nil
			}
			return nil, fmt.Errorf("type_error: cannot change %q to int", sval(value))
		case "number", "float", "decimal":
			if n, err := strconvParseFloat(strings.TrimSpace(sval(value))); err == nil {
				return n, nil
			}
			return nil, fmt.Errorf("type_error: cannot change %q to float", sval(value))
		case "bool", "boolean":
			switch strings.ToLower(strings.TrimSpace(sval(value))) {
			case "true", "yes", "1":
				return true, nil
			case "false", "no", "0":
				return false, nil
			}
			return nil, fmt.Errorf("type_error: cannot change %q to bool", sval(value))
		case "list", "array":
			if _, ok := value.([]Value); ok {
				return value, nil
			}
		case "map", "object", "dict":
			if _, ok := value.(map[string]Value); ok {
				return value, nil
			}
		default:
			return nil, fmt.Errorf("type_error: unknown target type %q", target)
		}
		return nil, fmt.Errorf("type_error: value is not a %s", target)
	}}
	e.Globals["change_to"] = change
	e.Globals["can_change_to"] = &BuiltinFn{Name: "can_change_to", Fn: func(ev *Eval, args []Value) (Value, error) {
		_, err := change.Fn(ev, args)
		return err == nil, nil
	}}
	e.Globals["type_of"] = &BuiltinFn{Name: "type_of", Fn: func(ev *Eval, args []Value) (Value, error) {
		if len(args) == 0 || args[0] == nil {
			return "nil", nil
		}
		switch args[0].(type) {
		case string:
			return "string", nil
		case bool:
			return "bool", nil
		case int, int64:
			return "int", nil
		case float32, float64:
			return "float", nil
		case []Value:
			return "list", nil
		case map[string]Value:
			return "map", nil
		case *StructVal:
			return "struct", nil
		default:
			return "value", nil
		}
	}}

	e.Globals["quantum_workers"] = &BuiltinFn{Name: "quantum_workers", Fn: func(ev *Eval, args []Value) (Value, error) {
		return int64(runtime.NumCPU()), nil
	}}
	e.Globals["quantum_range"] = e.Globals["range"]
	e.Globals["quantum_sleep"] = e.Globals["time_sleep"]
	e.Globals["how_many_workers"] = e.Globals["quantum_workers"]
	e.Globals["make_number_range"] = e.Globals["quantum_range"]
	e.Globals["wait_milliseconds"] = e.Globals["quantum_sleep"]

	e.Globals["sentinel_hash"] = e.Globals["sha256_text"]
	e.Globals["sentinel_equal"] = &BuiltinFn{Name: "sentinel_equal", Fn: func(ev *Eval, args []Value) (Value, error) {
		if len(args) < 2 {
			return false, nil
		}
		return subtle.ConstantTimeCompare([]byte(sval(args[0])), []byte(sval(args[1]))) == 1, nil
	}}
	e.Globals["sentinel_safe_path"] = &BuiltinFn{Name: "sentinel_safe_path", Fn: func(ev *Eval, args []Value) (Value, error) {
		if len(args) < 1 {
			return false, nil
		}
		path := filepath.Clean(sval(args[0]))
		return path != ".." && !strings.HasPrefix(path, ".."+string(os.PathSeparator)) && !filepath.IsAbs(path), nil
	}}
	e.Globals["secure_hash"] = e.Globals["sentinel_hash"]
	e.Globals["compare_securely"] = e.Globals["sentinel_equal"]
	e.Globals["is_safe_path"] = e.Globals["sentinel_safe_path"]

	e.Globals["forge_exists"] = e.Globals["file_exists"]
	e.Globals["forge_write"] = e.Globals["file_write"]
	e.Globals["forge_project_name"] = &BuiltinFn{Name: "forge_project_name", Fn: func(ev *Eval, args []Value) (Value, error) {
		if len(args) == 0 {
			return "noxium-project", nil
		}
		return strings.ToLower(strings.ReplaceAll(strings.TrimSpace(sval(args[0])), " ", "-")), nil
	}}
	e.Globals["file_exists_in_forge"] = e.Globals["forge_exists"]
	e.Globals["write_file_in_forge"] = e.Globals["forge_write"]
	e.Globals["name_project"] = e.Globals["forge_project_name"]

	e.Globals["nexus_join_url"] = &BuiltinFn{Name: "nexus_join_url", Fn: func(ev *Eval, args []Value) (Value, error) {
		if len(args) == 0 {
			return "", nil
		}
		base := strings.TrimRight(sval(args[0]), "/")
		for _, part := range args[1:] {
			base += "/" + strings.Trim(sval(part), "/")
		}
		return base, nil
	}}
	e.Globals["nexus_service_url"] = e.Globals["nexus_join_url"]
	e.Globals["join_service_url"] = e.Globals["nexus_join_url"]

	e.Globals["pulse_log"] = &BuiltinFn{Name: "pulse_log", Fn: func(ev *Eval, args []Value) (Value, error) {
		level := "INFO"
		message := ""
		if len(args) > 0 {
			level = strings.ToUpper(sval(args[0]))
		}
		if len(args) > 1 {
			message = sval(args[1])
		}
		fmt.Printf("[%s] %s\n", level, message)
		return nil, nil
	}}
	e.Globals["pulse_metric"] = &BuiltinFn{Name: "pulse_metric", Fn: func(ev *Eval, args []Value) (Value, error) {
		name, value := "", Value(nil)
		if len(args) > 0 {
			name = sval(args[0])
		}
		if len(args) > 1 {
			value = args[1]
		}
		return map[string]Value{"metric": name, "value": value, "time": time.Now().UTC().Format(time.RFC3339)}, nil
	}}
	e.Globals["write_log"] = e.Globals["pulse_log"]
	e.Globals["record_metric"] = e.Globals["pulse_metric"]

	e.Globals["vault_set"] = &BuiltinFn{Name: "vault_set", Fn: func(ev *Eval, args []Value) (Value, error) {
		if len(args) < 2 {
			return false, errors.New("vault_set expects key and value")
		}
		vault[sval(args[0])] = sval(args[1])
		return true, nil
	}}
	e.Globals["vault_get"] = &BuiltinFn{Name: "vault_get", Fn: func(ev *Eval, args []Value) (Value, error) {
		if len(args) < 1 {
			return "", nil
		}
		return vault[sval(args[0])], nil
	}}
	e.Globals["vault_has"] = &BuiltinFn{Name: "vault_has", Fn: func(ev *Eval, args []Value) (Value, error) {
		if len(args) < 1 {
			return false, nil
		}
		_, ok := vault[sval(args[0])]
		return ok, nil
	}}
	e.Globals["save_secret"] = e.Globals["vault_set"]
	e.Globals["read_secret"] = e.Globals["vault_get"]
	e.Globals["secret_exists"] = e.Globals["vault_has"]

	e.Globals["cosmos_distance"] = &BuiltinFn{Name: "cosmos_distance", Fn: func(ev *Eval, args []Value) (Value, error) {
		if len(args) < 4 {
			return float64(0), errors.New("cosmos_distance expects x1, y1, x2, y2")
		}
		dx, dy := toFloat(args[2])-toFloat(args[0]), toFloat(args[3])-toFloat(args[1])
		return math.Sqrt(dx*dx + dy*dy), nil
	}}
	e.Globals["cosmos_clamp"] = &BuiltinFn{Name: "cosmos_clamp", Fn: func(ev *Eval, args []Value) (Value, error) {
		if len(args) < 3 {
			return float64(0), nil
		}
		return math.Max(toFloat(args[1]), math.Min(toFloat(args[0]), toFloat(args[2]))), nil
	}}
	e.Globals["distance_between"] = e.Globals["cosmos_distance"]
	e.Globals["limit_number"] = e.Globals["cosmos_clamp"]

	e.Globals["vision_file_size"] = e.Globals["file_size"]
	e.Globals["vision_file_exists"] = e.Globals["file_exists"]
	e.Globals["vision_extension"] = &BuiltinFn{Name: "vision_extension", Fn: func(ev *Eval, args []Value) (Value, error) {
		if len(args) == 0 {
			return "", nil
		}
		return filepath.Ext(sval(args[0])), nil
	}}
	e.Globals["size_of_file"] = e.Globals["vision_file_size"]
	e.Globals["file_exists_in_vision"] = e.Globals["vision_file_exists"]
	e.Globals["get_file_extension"] = e.Globals["vision_extension"]

	e.Globals["neural_words"] = &BuiltinFn{Name: "neural_words", Fn: func(ev *Eval, args []Value) (Value, error) {
		if len(args) == 0 {
			return []Value{}, nil
		}
		parts := strings.Fields(sval(args[0]))
		out := make([]Value, 0, len(parts))
		for _, part := range parts {
			out = append(out, part)
		}
		return out, nil
	}}
	e.Globals["neural_score"] = &BuiltinFn{Name: "neural_score", Fn: func(ev *Eval, args []Value) (Value, error) {
		if len(args) < 2 {
			return float64(0), nil
		}
		text, needle := strings.ToLower(sval(args[0])), strings.ToLower(sval(args[1]))
		if needle == "" {
			return float64(0), nil
		}
		return float64(strings.Count(text, needle)), nil
	}}
	e.Globals["split_into_words"] = e.Globals["neural_words"]
	e.Globals["count_mentions"] = e.Globals["neural_score"]

	e.Globals["genesis_make_list"] = e.Globals["make_list"]
	e.Globals["genesis_timestamp"] = e.Globals["current_time_text"]
	e.Globals["create_list"] = e.Globals["genesis_make_list"]
	e.Globals["current_time"] = e.Globals["genesis_timestamp"]
}

func (e *Eval) Run(prog *Program) error {
	for _, s := range prog.Structs {
		e.Structs[s.Name] = s
	}
	for _, fn := range prog.Funcs {
		prepareLocals(fn)
		optimizeStatements(fn.Body)
		prepareInline(fn)
		fn.Bytecode = compileBytecode(fn)
		e.Funcs[fn.Name] = fn
		e.Globals[fn.Name] = &FuncVal{Def: fn}
	}
	// make struct constructors
	for _, s := range prog.Structs {
		sd := s
		e.Globals[sd.Name] = &BuiltinFn{Name: sd.Name, Fn: func(ev *Eval, args []Value) (Value, error) {
			sv := &StructVal{Name: sd.Name, Fields: map[string]Value{}}
			for i, f := range sd.Fields {
				var v Value = nil
				if i < len(args) {
					v = args[i]
				}
				if f.Type != "" {
					if err := checkType(v, f.Type); err != nil {
						return nil, fmt.Errorf("%s.%s: %v", sd.Name, f.Name, err)
					}
				}
				sv.Fields[f.Name] = v
			}
			return sv, nil
		}}
	}
	// load imports
	for _, imp := range prog.Imports {
		if err := e.loadImport(imp); err != nil {
			return err
		}
	}
	// load assets (.zndata / .nox)
	for _, a := range prog.Assets {
		p := e.resolveImportPath(a)
		if p == "" {
			return fmt.Errorf("asset not found: %s", a)
		}
		if err := e.loadFileModule(p); err != nil {
			return err
		}
	}
	if prog.RunCall != nil {
		_, err := e.evalExpr(prog.RunCall, e.Globals)
		return err
	}
	// fallback: main
	if fn, ok := e.Funcs["main"]; ok {
		_, err := e.callFunc(fn, nil, e.Globals)
		return err
	}
	return nil
}

func normalizeTypeName(typ string) string {
	typ = strings.TrimSpace(strings.ToLower(typ))
	switch typ {
	case "whole number", "whole":
		return "int"
	case "decimal number", "decimal":
		return "float"
	case "text", "string", "str":
		return "string"
	case "yes or no", "boolean", "bool":
		return "bool"
	case "number", "num":
		return "number"
	}
	return typ
}

func checkType(v Value, typ string) error {
	typ = normalizeTypeName(strings.TrimSpace(typ))
	if typ == "" || typ == "any" {
		return nil
	}
	// allow union like "string,int" for multi-return hints (light check)
	if strings.Contains(typ, ",") {
		return nil
	}
	// typed collections: list[int], array[text], map[string,int], list of int, table of text to int
	if strings.HasPrefix(typ, "list[") && strings.HasSuffix(typ, "]") {
		inner := strings.TrimSuffix(strings.TrimPrefix(typ, "list["), "]")
		arr, ok := v.([]Value)
		if !ok { return fmt.Errorf("expected %s, got %T", typ, v) }
		for _, item := range arr { if err := checkType(item, inner); err != nil { return err } }
		return nil
	}
	if strings.HasPrefix(typ, "array[") && strings.HasSuffix(typ, "]") {
		inner := strings.TrimSuffix(strings.TrimPrefix(typ, "array["), "]")
		arr, ok := v.([]Value)
		if !ok { return fmt.Errorf("expected %s, got %T", typ, v) }
		for _, item := range arr { if err := checkType(item, inner); err != nil { return err } }
		return nil
	}
	if strings.HasPrefix(typ, "map[") && strings.HasSuffix(typ, "]") {
		inner := strings.TrimSuffix(strings.TrimPrefix(typ, "map["), "]")
		parts := strings.SplitN(inner, ",", 2)
		m, ok := v.(map[string]Value)
		if !ok { return fmt.Errorf("expected %s, got %T", typ, v) }
		if len(parts) == 2 {
			_ = parts[0] // key type (keys are strings in runtime)
			vt := strings.TrimSpace(parts[1])
			for _, val := range m { if err := checkType(val, vt); err != nil { return err } }
		}
		return nil
	}
	if strings.HasPrefix(typ, "list of ") {
		inner := strings.TrimSpace(strings.TrimPrefix(typ, "list of "))
		arr, ok := v.([]Value)
		if !ok { return fmt.Errorf("expected %s, got %T", typ, v) }
		for _, item := range arr { if err := checkType(item, inner); err != nil { return err } }
		return nil
	}
	if strings.HasPrefix(typ, "table of ") {
		rest := strings.TrimSpace(strings.TrimPrefix(typ, "table of "))
		parts := strings.SplitN(rest, " to ", 2)
		m, ok := v.(map[string]Value)
		if !ok { return fmt.Errorf("expected %s, got %T", typ, v) }
		if len(parts) == 2 {
			vt := strings.TrimSpace(parts[1])
			for _, val := range m { if err := checkType(val, vt); err != nil { return err } }
		}
		return nil
	}
	switch typ {
	case "str", "string", "text":
		if _, ok := v.(string); !ok {
			return fmt.Errorf("expected %s, got %T", typ, v)
		}
	case "int", "integer", "whole":
		switch v.(type) {
		case int, int64:
		default:
			return fmt.Errorf("expected %s, got %T", typ, v)
		}
	case "float", "decimal":
		switch v.(type) {
		case float64, float32, int, int64:
		default:
			return fmt.Errorf("expected %s, got %T", typ, v)
		}
	case "number", "num":
		switch v.(type) {
		case float64, float32, int, int64:
		default:
			return fmt.Errorf("expected %s, got %T", typ, v)
		}
	case "bool", "boolean":
		if _, ok := v.(bool); !ok {
			return fmt.Errorf("expected %s, got %T", typ, v)
		}
	case "list", "array":
		if _, ok := v.([]Value); !ok {
			return fmt.Errorf("expected %s, got %T", typ, v)
		}
	case "map", "object", "dict":
		if _, ok := v.(map[string]Value); !ok {
			return fmt.Errorf("expected %s, got %T", typ, v)
		}
	case "nil", "none", "void":
		if v != nil {
			return fmt.Errorf("expected nil, got %T", v)
		}
	default:
		// struct name or unknown: allow struct match
		if sv, ok := v.(*StructVal); ok {
			if sv.Name != typ {
				return fmt.Errorf("expected %s, got struct %s", typ, sv.Name)
			}
		}
		// unknown type names are not hard-failed (keeps language flexible)
	}
	return nil
}

func (e *Eval) resolveImportPath(name string) string {
	name = strings.TrimSpace(name)
	if name == "" {
		return ""
	}
	// absolute or relative
	candidates := []string{}
	if filepath.IsAbs(name) {
		candidates = append(candidates, name)
	} else {
		base := "."
		if e.File != "" {
			base = filepath.Dir(e.File)
		}
		candidates = append(candidates, filepath.Join(base, name))
		candidates = append(candidates, name)
		// std search paths
		home, _ := os.UserHomeDir()
		stdDirs := []string{
			filepath.Join(home, ".local", "share", "noxium", "std"),
			filepath.Join(home, "Projects", "noxium", "std"),
			"/usr/local/share/noxium/std",
		}
		for _, sd := range stdDirs {
			candidates = append(candidates, filepath.Join(sd, name))
			if !strings.HasSuffix(name, ".nox") && !strings.HasSuffix(name, ".zndata") {
				candidates = append(candidates, filepath.Join(sd, name+".nox"))
				candidates = append(candidates, filepath.Join(sd, name+".zndata"))
			}
		}
	}
	for _, p := range candidates {
		if st, err := os.Stat(p); err == nil && !st.IsDir() {
			return p
		}
	}
	return ""
}

func (e *Eval) loadZDataEnglish(src string) (bool, error) {
	lines := strings.Split(src, "\n")
	type prob struct{ name, message, fix, level string }
	var problems []prob
	var cur *prob
	var rules []string
	var inRule bool
	var ruleName string
	var ruleParams []string
	var ruleBody []string
	flushRule := func() {
		if !inRule || ruleName == "" {
			inRule = false
			return
		}
		fn := "f\"" + ruleName + "\" paras(" + strings.Join(ruleParams, ", ") + ") {\n"
		for _, ln := range ruleBody {
			fn += ln + "\n"
		}
		fn += "}\n"
		rules = append(rules, fn)
		inRule = false
		ruleName = ""
		ruleParams = nil
		ruleBody = nil
	}

	for _, raw := range lines {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, "//") {
			continue
		}
		low := strings.ToLower(line)

		if strings.HasPrefix(low, "define problem ") || (strings.HasPrefix(low, "problem ") && !inRule) {
			name := line
			name = strings.TrimSpace(stripPrefixFold(name, "define problem "))
			name = strings.TrimSpace(stripPrefixFold(name, "problem "))
			name = strings.Trim(strings.TrimSpace(name), "\"")
			if name == "" {
				continue
			}
			problems = append(problems, prob{name: name, level: "stop"})
			cur = &problems[len(problems)-1]
			continue
		}
		if strings.HasPrefix(low, "define rule ") || strings.HasPrefix(low, "rule ") {
			flushRule()
			name := line
			name = strings.TrimSpace(stripPrefixFold(name, "define rule "))
			name = strings.TrimSpace(stripPrefixFold(name, "rule "))
			name = strings.Trim(strings.TrimSpace(name), "\"")
			ruleName = name
			inRule = true
			ruleParams = []string{}
			ruleBody = []string{}
			cur = nil
			continue
		}
		if inRule {
			if low == "end" || low == "end rule" || low == "done rule" {
				flushRule()
				continue
			}
			if strings.HasPrefix(low, "take ") || strings.HasPrefix(low, "takes ") {
				rest := strings.TrimSpace(line[len("take "):])
				if strings.HasPrefix(low, "takes ") {
					rest = strings.TrimSpace(line[len("takes "):])
				}
				parts := strings.Split(rest, ",")
				for _, p := range parts {
					p = strings.TrimSpace(p)
					if p != "" {
						ruleParams = append(ruleParams, p)
					}
				}
				continue
			}
			if strings.HasPrefix(low, "when ") {
				cond := strings.TrimSpace(line[5:])
				zcond := zdataCond(cond)
				ruleBody = append(ruleBody, "    if "+zcond+" {")
				continue
			}
			if strings.HasPrefix(low, "stop with ") {
				pname := strings.Trim(strings.TrimSpace(line[len("stop with "):]), "\"")
				ruleBody = append(ruleBody, "        raise_problem(\""+pname+"\")")
				continue
			}
			if strings.HasPrefix(low, "warn with ") {
				pname := strings.Trim(strings.TrimSpace(line[len("warn with "):]), "\"")
				ruleBody = append(ruleBody, "        say(\"warning: \" + explain_problem(\""+pname+"\"))")
				continue
			}
			if strings.HasPrefix(low, "say ") {
				msg := strings.TrimSpace(line[4:])
				if strings.HasPrefix(msg, "\"") {
					ruleBody = append(ruleBody, "        say("+msg+")")
				} else {
					ruleBody = append(ruleBody, "        say(\""+msg+"\")")
				}
				continue
			}
			if low == "done" || low == "end when" {
				ruleBody = append(ruleBody, "    }")
				continue
			}
			// plain noxium line inside rule
			ruleBody = append(ruleBody, "    "+line)
			continue
		}

		if cur != nil {
			if strings.HasPrefix(low, "means ") || strings.HasPrefix(low, "message ") || strings.HasPrefix(low, "it means ") {
				v := line
				v = strings.TrimSpace(stripPrefixFold(v, "it means "))
				v = strings.TrimSpace(stripPrefixFold(v, "means "))
				v = strings.TrimSpace(stripPrefixFold(v, "message "))
				cur.message = strings.Trim(v, "\"")
				continue
			}
			if strings.HasPrefix(low, "fix ") || strings.HasPrefix(low, "fix it by ") || strings.HasPrefix(low, "fix is ") {
				v := line
				v = strings.TrimSpace(stripPrefixFold(v, "fix it by "))
				v = strings.TrimSpace(stripPrefixFold(v, "fix is "))
				v = strings.TrimSpace(stripPrefixFold(v, "fix "))
				cur.fix = strings.Trim(v, "\"")
				continue
			}
			if strings.HasPrefix(low, "level ") {
				cur.level = strings.TrimSpace(strings.Trim(line[len("level "):], "\""))
				continue
			}
			if low == "end" || low == "end problem" {
				cur = nil
				continue
			}
		}
	}
	flushRule()
	if len(problems) == 0 && len(rules) == 0 {
		return false, nil
	}

	probMap := map[string]Value{}
	for _, p := range problems {
		probMap[p.name] = map[string]Value{"name": p.name, "message": p.message, "fix": p.fix, "level": p.level}
	}
	if len(problems) > 0 {
		e.Globals["problems"] = probMap
	}
	e.Globals["problem_message"] = &BuiltinFn{Name: "problem_message", Fn: func(ev *Eval, args []Value) (Value, error) {
		if len(args) < 1 {
			return "", nil
		}
		if m, ok := probMap[sval(args[0])].(map[string]Value); ok {
			return m["message"], nil
		}
		return "", nil
	}}
	e.Globals["problem_fix"] = &BuiltinFn{Name: "problem_fix", Fn: func(ev *Eval, args []Value) (Value, error) {
		if len(args) < 1 {
			return "", nil
		}
		if m, ok := probMap[sval(args[0])].(map[string]Value); ok {
			return m["fix"], nil
		}
		return "", nil
	}}
	e.Globals["explain_problem"] = &BuiltinFn{Name: "explain_problem", Fn: func(ev *Eval, args []Value) (Value, error) {
		if len(args) < 1 {
			return "", nil
		}
		if m, ok := probMap[sval(args[0])].(map[string]Value); ok {
			return sval(m["message"]) + " (fix: " + sval(m["fix"]) + ")", nil
		}
		return "unknown problem", nil
	}}
	e.Globals["is_problem"] = &BuiltinFn{Name: "is_problem", Fn: func(ev *Eval, args []Value) (Value, error) {
		if len(args) < 1 {
			return false, nil
		}
		_, ok := probMap[sval(args[0])]
		return ok, nil
	}}
	e.Globals["raise_problem"] = &BuiltinFn{Name: "raise_problem", Fn: func(ev *Eval, args []Value) (Value, error) {
		name := ""
		if len(args) > 0 {
			name = sval(args[0])
		}
		msg := name
		if m, ok := probMap[name].(map[string]Value); ok {
			msg = sval(m["message"]) + " (fix: " + sval(m["fix"]) + ")"
		}
		return nil, fmt.Errorf("__throw__:%s", msg)
	}}

	// compile generated rules as noxium functions
	if len(rules) > 0 {
		code := strings.Join(rules, "\n")
		prog, err := Parse(code, "<zndata-rules>")
		if err != nil {
			return true, err
		}
		for _, fn := range prog.Funcs {
			e.Funcs[fn.Name] = fn
			e.Globals[fn.Name] = &FuncVal{Def: fn}
		}
	}
	return true, nil
}

func zdataCond(cond string) string {
	c := strings.TrimSpace(cond)
	low := strings.ToLower(c)
	// "name is empty"
	if strings.HasSuffix(low, " is empty") {
		v := strings.TrimSpace(c[:len(c)-len(" is empty")])
		return "trim_text(to_text(" + v + ")) == \"\""
	}
	if strings.HasSuffix(low, " is not empty") {
		v := strings.TrimSpace(c[:len(c)-len(" is not empty")])
		return "trim_text(to_text(" + v + ")) != \"\""
	}
	if strings.HasSuffix(low, " is nothing") || strings.HasSuffix(low, " is nil") {
		v := c
		if strings.HasSuffix(low, " is nothing") {
			v = strings.TrimSpace(c[:len(c)-len(" is nothing")])
		} else {
			v = strings.TrimSpace(c[:len(c)-len(" is nil")])
		}
		return v + " == nil"
	}
	if strings.HasSuffix(low, " is not nothing") || strings.HasSuffix(low, " is not nil") {
		v := c
		if strings.HasSuffix(low, " is not nothing") {
			v = strings.TrimSpace(c[:len(c)-len(" is not nothing")])
		} else {
			v = strings.TrimSpace(c[:len(c)-len(" is not nil")])
		}
		return v + " != nil"
	}
	if strings.Contains(low, " is below ") {
		parts := strings.SplitN(c, " is below ", 2)
		return strings.TrimSpace(parts[0]) + " < " + strings.TrimSpace(parts[1])
	}
	if strings.Contains(low, " is above ") {
		parts := strings.SplitN(c, " is above ", 2)
		return strings.TrimSpace(parts[0]) + " > " + strings.TrimSpace(parts[1])
	}
	if strings.Contains(low, " is less than ") {
		parts := strings.SplitN(c, " is less than ", 2)
		return strings.TrimSpace(parts[0]) + " < " + strings.TrimSpace(parts[1])
	}
	if strings.Contains(low, " is more than ") {
		parts := strings.SplitN(c, " is more than ", 2)
		return strings.TrimSpace(parts[0]) + " > " + strings.TrimSpace(parts[1])
	}
	// fallback: treat as raw noxium condition
	return c
}

func stripPrefixFold(s, prefix string) string {
	if len(s) < len(prefix) {
		return s
	}
	if strings.EqualFold(s[:len(prefix)], prefix) {
		return s[len(prefix):]
	}
	return s
}

func (e *Eval) loadFileModule(path string) error {
	abs, err := filepathAbs(path)
	if err != nil {
		abs = path
	}
	if e.Loaded[abs] {
		return nil
	}
	e.Loaded[abs] = true
	src, err := os.ReadFile(abs)
	if err != nil {
		return err
	}
	// English .zndata DSL
	if strings.HasSuffix(strings.ToLower(abs), ".zndata") {
		ok, derr := e.loadZDataEnglish(string(src))
		if derr != nil {
			return derr
		}
		if ok {
			return nil
		}
		// if not DSL, fall through to normal parse
	}
	prog, err := Parse(string(src), abs)
	if err != nil {
		return err
	}
	// load imports of the module
	oldFile := e.File
	e.File = abs
	for _, imp := range prog.Imports {
		if err := e.loadImport(imp); err != nil {
			return err
		}
	}
	// load assets
	for _, a := range prog.Assets {
		p := e.resolveImportPath(a)
		if p == "" {
			return fmt.Errorf("asset not found: %s", a)
		}
		if err := e.loadFileModule(p); err != nil {
			return err
		}
	}
	// register structs and funcs
	for _, sdef := range prog.Structs {
		e.Structs[sdef.Name] = sdef
	}
	for _, fn := range prog.Funcs {
		e.Funcs[fn.Name] = fn
		e.Globals[fn.Name] = &FuncVal{Def: fn}
	}
	for _, sdef := range prog.Structs {
		sd := sdef
		e.Globals[sd.Name] = &BuiltinFn{Name: sd.Name, Fn: func(ev *Eval, args []Value) (Value, error) {
			sv := &StructVal{Name: sd.Name, Fields: map[string]Value{}}
			for i, f := range sd.Fields {
				var v Value = nil
				if i < len(args) {
					v = args[i]
				}
				if f.Type != "" {
					if err := checkType(v, f.Type); err != nil {
						return nil, fmt.Errorf("%s.%s: %v", sd.Name, f.Name, err)
					}
				}
				sv.Fields[f.Name] = v
			}
			return sv, nil
		}}
	}
	// run top-level module call? no - modules should just define things
	e.File = oldFile
	return nil
}

func (e *Eval) loadImport(name string) error {
	n := strings.ToLower(strings.TrimSpace(name))
	// file import
	if strings.HasSuffix(n, ".nox") || strings.HasSuffix(n, ".zndata") || strings.HasSuffix(n, ".noxium") || strings.Contains(name, "/") || strings.Contains(name, "\\") {
		p := e.resolveImportPath(name)
		if p == "" {
			return fmt.Errorf("import not found: %s", name)
		}
		return e.loadFileModule(p)
	}
	switch n {
	case "time":
		e.Globals["time"] = map[string]Value{
			"now":   e.Globals["time_now"],
			"sleep": e.Globals["time_sleep"],
			"unix":  e.Globals["time_unix"],
		}
	case "json", "json tools":
		e.Globals["json"] = map[string]Value{
			"encode":         e.Globals["json_encode"],
			"decode":         e.Globals["json_decode"],
			"make":           e.Globals["make_json"],
			"make_pretty":    e.Globals["make_pretty_json"],
			"read":           e.Globals["read_json"],
			"turn_into_json": e.Globals["turn_into_json"],
			"json_from_text": e.Globals["json_from_text"],
		}
		e.Globals["json_tools"] = e.Globals["json"]
	case "errors", "error":
		e.Globals["errors"] = map[string]Value{
			"new": e.Globals["error"],
		}
	case "print", "printing", "format", "formatting":
		e.Globals["fmt"] = map[string]Value{
			"printf":  e.Globals["printf"],
			"sprintf": e.Globals["sprintf"],
		}
	case "os", "files", "io":
		e.Globals["os"] = map[string]Value{
			"read": e.Globals["file_read"], "write": e.Globals["file_write"],
			"exists": e.Globals["file_exists"], "is_regular": e.Globals["file_is_regular"],
		}
	case "crypto", "hash":
		e.Globals["crypto"] = map[string]Value{
			"sha256_file": e.Globals["sha256_file"], "sha256_text": e.Globals["sha256_text"],
		}
	case "system", "sys":
		e.Globals["system"] = map[string]Value{
			"os": e.Globals["system_os"], "arch": e.Globals["system_arch"], "cpus": e.Globals["system_cpus"],
			"cwd": e.Globals["cwd"], "args": e.Globals["args_list"],
			"env_get": e.Globals["get_environment_value"], "env_set": e.Globals["env_set"],
			"run": e.Globals["run_command"],
		}
	case "path":
		e.Globals["path"] = map[string]Value{
			"abs": e.Globals["file_abs"], "name": e.Globals["file_name"],
			"join": e.Globals["path_join"], "dir": e.Globals["path_dir"],
			"base": e.Globals["path_base"], "ext": e.Globals["path_ext"],
		}

	case "c env", "c_env", "c/env", "env":
		e.Globals["c_env"] = map[string]Value{
			"get": e.Globals["get_environment_value"],
			"set": e.Globals["env_set"],
			"cwd": e.Globals["cwd"],
			"args": e.Globals["args_list"],
		}
		e.Globals["env"] = e.Globals["c_env"]

	case "c process", "c_process", "c/process", "process":
		e.Globals["c_process"] = map[string]Value{
			"run": e.Globals["run_command"],
			"cwd": e.Globals["cwd"],
			"args": e.Globals["args_list"],
			"env_get": e.Globals["get_environment_value"],
			"env_set": e.Globals["env_set"],
		}
		e.Globals["process"] = e.Globals["c_process"]

	case "c fs", "c_fs", "c/fs", "fs", "filesystem":
		e.Globals["c_fs"] = map[string]Value{
			"read": e.Globals["file_read"], "read_text": e.Globals["file_read"],
			"write": e.Globals["file_write"], "write_text": e.Globals["file_write"],
			"append": e.Globals["append_text_file"], "append_text": e.Globals["append_text_file"],
			"exists": e.Globals["file_exists"], "is_file": e.Globals["file_is_regular"],
			"is_dir": e.Globals["file_is_dir"], "mkdir": e.Globals["file_mkdir"],
			"remove": e.Globals["file_remove"], "delete": e.Globals["file_remove"],
			"list_dir": e.Globals["file_list_dir"], "read_dir": e.Globals["file_list_dir"],
			"size": e.Globals["file_size"], "modified": e.Globals["file_modified"],
			"abs": e.Globals["file_abs"], "name": e.Globals["file_name"],
		}
		e.Globals["fs"] = e.Globals["c_fs"]

	case "c json", "c_json", "c/json":
		e.Globals["c_json"] = map[string]Value{
			"encode": e.Globals["json_encode"], "decode": e.Globals["json_decode"],
			"pretty": e.Globals["make_pretty_json"], "read": e.Globals["read_json"],
			"make": e.Globals["make_json"], "parse": e.Globals["json_decode"],
			"text": e.Globals["json_text"], "body": e.Globals["json_body"], "reply": e.Globals["json_reply"],
		}
		e.Globals["json"] = e.Globals["c_json"]

	// ---- C libraries (english-style Noxium names) ----
	case "c", "c/all", "c_all", "c all", "all c", "all c libraries", "all c libs", "c everything":
		_ = e.loadImport("c io")
		_ = e.loadImport("c math")
		_ = e.loadImport("c text")
		_ = e.loadImport("c memory")
		_ = e.loadImport("c time")
		_ = e.loadImport("c characters")
		_ = e.loadImport("c convert")
		_ = e.loadImport("c data")
		_ = e.loadImport("c noxmap")
		_ = e.loadImport("c fs")
		_ = e.loadImport("c json")
		_ = e.loadImport("c env")
		_ = e.loadImport("c process")
		_ = e.loadImport("c net")
		_ = e.loadImport("c microservices")
		_ = e.loadImport("c webforge")
		_ = e.loadImport("c domain")
		_ = e.loadImport("c noxchart")
		_ = e.loadImport("c quantum")
		_ = e.loadImport("c sentinel")
		_ = e.loadImport("c forge")
		_ = e.loadImport("c nexus")
		_ = e.loadImport("c pulse")
		_ = e.loadImport("c vault")
		_ = e.loadImport("c cosmos")
		_ = e.loadImport("c vision")
		_ = e.loadImport("c neural")
		_ = e.loadImport("c genesis")
		_ = e.loadImport("c types")

	case "c/stdio", "c stdio", "c io", "c_io", "standard io", "stdio":
		e.Globals["c_io"] = map[string]Value{
			"print":            e.Globals["println"],
			"show_text":        e.Globals["show_text"],
			"read_line":        e.Globals["read_line"],
			"read_text_file":   e.Globals["read_text_file"],
			"write_text_file":  e.Globals["write_text_file"],
			"append_text_file": e.Globals["append_text_file"],
			"file_exists":      e.Globals["file_exists"],
			"format_text":      e.Globals["sprintf"],
			"read":             e.Globals["read_line"],
			"read_file":        e.Globals["read_text_file"],
			"write":            e.Globals["write_text_file"],
			"append":           e.Globals["append_text_file"],
			"exists":           e.Globals["file_exists"],
			"format":           e.Globals["sprintf"],
		}
		// english aliases
		e.Globals["standard_io"] = e.Globals["c_io"]
		e.Globals["io"] = e.Globals["c_io"]

	case "c net", "c_net", "c/net", "net", "network", "http":
		e.Globals["c_net"] = map[string]Value{
			"http_server": e.Globals["http_server"],
			"http_get":    e.Globals["http_get"],
			"http_post":   e.Globals["http_post"],
			"http_put":    e.Globals["http_put"],
			"http_delete": e.Globals["http_delete"],
			"http_start":  e.Globals["http_start"],
			"http_stop":   e.Globals["http_stop"],
			"http_json":   e.Globals["http_json"],
			"http_status": e.Globals["http_status"],
			"server":      e.Globals["http_server"],
			"get":         e.Globals["http_get"],
			"post":        e.Globals["http_post"],
			"put":         e.Globals["http_put"],
			"delete":      e.Globals["http_delete"],
			"start":       e.Globals["http_start"],
			"stop":        e.Globals["http_stop"],
			"json":        e.Globals["http_json"],
			"status":      e.Globals["http_status"],
		}
		e.Globals["network"] = e.Globals["c_net"]
		e.Globals["net"] = e.Globals["c_net"]

	case "c microservices", "c_microservices", "c/microservices", "microservices", "services", "c rest", "c_rest", "c/rest", "rest", "rest_api", "api":
		e.Globals["c_microservices"] = map[string]Value{
			// microservice
			"microservice":   e.Globals["microservice"],
			"service_route":  e.Globals["service_route"],
			"service_start":  e.Globals["service_start"],
			"service_info":   e.Globals["service_info"],
			"service_health": e.Globals["service_health"],
			"make":           e.Globals["microservice"],
			"route":          e.Globals["service_route"],
			"start":          e.Globals["service_start"],
			"info":           e.Globals["service_info"],
			"health":         e.Globals["service_health"],
			// plain english
			"make_service": e.Globals["make_service"],
			"start_service": e.Globals["start_service"],
			"service_get": e.Globals["service_get"],
			"service_post": e.Globals["service_post"],
			"service_put": e.Globals["service_put"],
			"service_delete": e.Globals["service_delete"],
			// rest api (merged into microservices)
			"make_api": e.Globals["make_api"],
			"start_api": e.Globals["start_api"],
			"stop_api": e.Globals["stop_api"],
			"api_get": e.Globals["api_get"],
			"api_post": e.Globals["api_post"],
			"api_put": e.Globals["api_put"],
			"api_delete": e.Globals["api_delete"],
			"add_get_route": e.Globals["add_get_route"],
			"add_post_route": e.Globals["add_post_route"],
			"add_put_route": e.Globals["add_put_route"],
			"add_delete_route": e.Globals["add_delete_route"],
			"get": e.Globals["http_get"],
			"post": e.Globals["http_post"],
			"put": e.Globals["http_put"],
			"delete": e.Globals["http_delete"],
		}
		e.Globals["microservices"] = e.Globals["c_microservices"]
		e.Globals["services"] = e.Globals["c_microservices"]
		e.Globals["rest"] = e.Globals["c_microservices"]
		e.Globals["api"] = e.Globals["c_microservices"]

	case "c quantum", "c_quantum", "c/quantum", "quantum":
		e.Globals["c_quantum"] = map[string]Value{"workers": e.Globals["quantum_workers"], "how_many_workers": e.Globals["how_many_workers"], "range": e.Globals["quantum_range"], "make_number_range": e.Globals["make_number_range"], "sleep": e.Globals["quantum_sleep"], "wait_milliseconds": e.Globals["wait_milliseconds"], "count": e.Globals["quantum_workers"], "numbers": e.Globals["quantum_range"], "wait": e.Globals["quantum_sleep"]}
		e.Globals["quantum"] = e.Globals["c_quantum"]
	case "c sentinel", "c_sentinel", "c/sentinel", "sentinel":
		e.Globals["c_sentinel"] = map[string]Value{"hash": e.Globals["sentinel_hash"], "secure_hash": e.Globals["secure_hash"], "equal": e.Globals["sentinel_equal"], "compare_securely": e.Globals["compare_securely"], "safe_path": e.Globals["sentinel_safe_path"], "is_safe_path": e.Globals["is_safe_path"], "same": e.Globals["sentinel_equal"], "safe": e.Globals["sentinel_safe_path"]}
		e.Globals["sentinel"] = e.Globals["c_sentinel"]
	case "c forge", "c_forge", "c/forge", "forge":
		e.Globals["c_forge"] = map[string]Value{"exists": e.Globals["forge_exists"], "file_exists_in_forge": e.Globals["file_exists_in_forge"], "write": e.Globals["forge_write"], "write_file_in_forge": e.Globals["write_file_in_forge"], "project_name": e.Globals["forge_project_name"], "name_project": e.Globals["name_project"], "name": e.Globals["forge_project_name"]}
		e.Globals["forge"] = e.Globals["c_forge"]
	case "c nexus", "c_nexus", "c/nexus", "nexus":
		e.Globals["c_nexus"] = map[string]Value{"join_url": e.Globals["nexus_join_url"], "join_service_url": e.Globals["join_service_url"], "service_url": e.Globals["nexus_service_url"], "join": e.Globals["nexus_join_url"]}
		e.Globals["nexus"] = e.Globals["c_nexus"]
	case "c pulse", "c_pulse", "c/pulse", "pulse":
		e.Globals["c_pulse"] = map[string]Value{"log": e.Globals["pulse_log"], "write_log": e.Globals["write_log"], "metric": e.Globals["pulse_metric"], "record_metric": e.Globals["record_metric"], "measure": e.Globals["pulse_metric"]}
		e.Globals["pulse"] = e.Globals["c_pulse"]
	case "c vault", "c_vault", "c/vault", "vault":
		e.Globals["c_vault"] = map[string]Value{"set": e.Globals["vault_set"], "save_secret": e.Globals["save_secret"], "get": e.Globals["vault_get"], "read_secret": e.Globals["read_secret"], "has": e.Globals["vault_has"], "secret_exists": e.Globals["secret_exists"], "save": e.Globals["vault_set"], "read": e.Globals["vault_get"], "contains": e.Globals["vault_has"]}
		e.Globals["vault"] = e.Globals["c_vault"]
	case "c cosmos", "c_cosmos", "c/cosmos", "cosmos":
		e.Globals["c_cosmos"] = map[string]Value{"distance": e.Globals["cosmos_distance"], "distance_between": e.Globals["distance_between"], "clamp": e.Globals["cosmos_clamp"], "limit_number": e.Globals["limit_number"], "dist": e.Globals["cosmos_distance"], "limit": e.Globals["cosmos_clamp"]}
		e.Globals["cosmos"] = e.Globals["c_cosmos"]
	case "c vision", "c_vision", "c/vision", "vision":
		e.Globals["c_vision"] = map[string]Value{"file_size": e.Globals["vision_file_size"], "size_of_file": e.Globals["size_of_file"], "file_exists": e.Globals["vision_file_exists"], "file_exists_in_vision": e.Globals["file_exists_in_vision"], "extension": e.Globals["vision_extension"], "get_file_extension": e.Globals["get_file_extension"], "size": e.Globals["vision_file_size"], "exists": e.Globals["vision_file_exists"], "ext": e.Globals["vision_extension"]}
		e.Globals["vision"] = e.Globals["c_vision"]
	case "c neural", "c_neural", "c/neural", "neural":
		e.Globals["c_neural"] = map[string]Value{"words": e.Globals["neural_words"], "split_into_words": e.Globals["split_into_words"], "score": e.Globals["neural_score"], "count_mentions": e.Globals["count_mentions"], "split": e.Globals["neural_words"], "count": e.Globals["neural_score"]}
		e.Globals["neural"] = e.Globals["c_neural"]
	case "c genesis", "c_genesis", "c/genesis", "genesis":
		e.Globals["c_genesis"] = map[string]Value{"make_list": e.Globals["genesis_make_list"], "create_list": e.Globals["create_list"], "timestamp": e.Globals["genesis_timestamp"], "current_time": e.Globals["current_time"], "list": e.Globals["genesis_make_list"], "now": e.Globals["genesis_timestamp"]}
		e.Globals["genesis"] = e.Globals["c_genesis"]
	case "c domain", "c_domain", "c/domain", "domain":
		e.Globals["c_domain"] = map[string]Value{
			"use_domain": e.Globals["use_domain"],
			"web_link": e.Globals["web_link"],
			"domain_info": e.Globals["domain_info"],
			"add_domain_host": e.Globals["add_domain_host"],
			"make_public_domain_config": e.Globals["make_public_domain_config"],
		}
		e.Globals["domain"] = e.Globals["c_domain"]

	case "c webforge", "c_webforge", "c/webforge", "webforge", "web", "wf":
		e.Globals["c_webforge"] = map[string]Value{
			"make_web_app": e.Globals["make_web_app"],
			"start_web_app": e.Globals["start_web_app"],
			"web_page": e.Globals["web_page"],
			"web_api_get": e.Globals["web_api_get"],
			"web_api_post": e.Globals["web_api_post"],
			"web_api_put": e.Globals["web_api_put"],
			"web_api_delete": e.Globals["web_api_delete"],
		}
		e.Globals["webforge"] = e.Globals["c_webforge"]

	case "c noxchart", "c_noxchart", "c/noxchart", "noxchart", "chart", "charts", "datachart":
		e.Globals["c_noxchart"] = map[string]Value{
			"load_csv": e.Globals["load_csv"], "save_csv": e.Globals["save_csv"],
			"count_rows": e.Globals["count_rows"], "keep_rows_where": e.Globals["keep_rows_where"],
			"sort_rows_by": e.Globals["sort_rows_by"], "first_rows": e.Globals["first_rows"],
			"last_rows": e.Globals["last_rows"], "pick_columns": e.Globals["pick_columns"],
			"column_values": e.Globals["column_values"], "sum_column": e.Globals["sum_column"],
			"average_column": e.Globals["average_column"], "group_sum": e.Globals["group_sum"],
			"make_bar_chart": e.Globals["make_bar_chart"], "make_line_chart": e.Globals["make_line_chart"],
			"make_pie_chart": e.Globals["make_pie_chart"], "make_scatter_chart": e.Globals["make_scatter_chart"],
		}
		e.Globals["noxchart"] = e.Globals["c_noxchart"]

	case "c types", "c_types", "c/types", "types":
		e.Globals["c_types"] = map[string]Value{
			"change_to":     e.Globals["change_to"],
			"change":        e.Globals["change_to"],
			"can_change_to": e.Globals["can_change_to"],
			"type_of":       e.Globals["type_of"],
		}
		e.Globals["types"] = e.Globals["c_types"]

	case "c noxmap", "c_noxmap", "c/noxmap", "noxmap", "map", "maps":
		e.Globals["c_noxmap"] = map[string]Value{
			"make":    e.Globals["map_make"],
			"get":     e.Globals["map_get"],
			"set":     e.Globals["map_set"],
			"has":     e.Globals["map_has"],
			"delete":  e.Globals["map_delete"],
			"remove":  e.Globals["map_delete"],
			"keys":    e.Globals["map_keys"],
			"values":  e.Globals["map_values"],
			"len":     e.Globals["map_len"],
			"length":  e.Globals["map_len"],
			"merge":   e.Globals["map_merge"],
			"put":     e.Globals["map_set"],
		}
		e.Globals["noxmap"] = e.Globals["c_noxmap"]

	case "c/stdlib", "c stdlib", "c memory", "c_memory", "standard library", "stdlib":
		e.Globals["c_memory"] = map[string]Value{
			"to_whole_number":       e.Globals["to_whole_number"],
			"to_number":             e.Globals["to_number"],
			"to_text":               e.Globals["to_text"],
			"random_number":         e.Globals["random_number"],
			"random_up_to":          e.Globals["random_up_to"],
			"stop_program":          e.Globals["stop_program"],
			"get_environment_value": e.Globals["get_environment_value"],
			"absolute_value":        e.Globals["absolute_value"],
			"whole":                 e.Globals["to_whole_number"],
			"number":                e.Globals["to_number"],
			"text":                  e.Globals["to_text"],
			"random":                e.Globals["random_number"],
			"below":                 e.Globals["random_up_to"],
			"stop":                  e.Globals["stop_program"],
			"env":                   e.Globals["get_environment_value"],
			"abs":                   e.Globals["absolute_value"],
		}
		e.Globals["standard_library"] = e.Globals["c_memory"]
		e.Globals["memory"] = e.Globals["c_memory"]

	case "c/string", "c string", "c text", "c_text", "string", "text library":
		e.Globals["c_text"] = map[string]Value{
			"length_of_text":   e.Globals["length_of_text"],
			"join_text":        e.Globals["join_text"],
			"split_text":       e.Globals["split_text"],
			"trim_text":        e.Globals["trim_text"],
			"find_text":        e.Globals["find_text"],
			"replace_text":     e.Globals["replace_text"],
			"text_starts_with": e.Globals["text_starts_with"],
			"text_ends_with":   e.Globals["text_ends_with"],
			"make_uppercase":   e.Globals["make_uppercase"],
			"make_lowercase":   e.Globals["make_lowercase"],
			"text_contains":    e.Globals["text_contains"],
			"compare_text":     e.Globals["compare_text"],
			"length":           e.Globals["length_of_text"],
			"join":             e.Globals["join_text"],
			"split":            e.Globals["split_text"],
			"trim":             e.Globals["trim_text"],
			"find":             e.Globals["find_text"],
			"replace":          e.Globals["replace_text"],
			"upper":            e.Globals["make_uppercase"],
			"lower":            e.Globals["make_lowercase"],
			"has":              e.Globals["text_contains"],
		}
		e.Globals["text_tools"] = e.Globals["c_text"]
		e.Globals["text"] = e.Globals["c_text"]

	case "c/math", "c math", "c_math", "math", "math library":
		e.Globals["c_math"] = map[string]Value{
			"square_root_of": e.Globals["square_root_of"],
			"power_of":       e.Globals["power_of"],
			"absolute_value": e.Globals["absolute_value"],
			"round_down":     e.Globals["round_down"],
			"round_up":       e.Globals["round_up"],
			"round_nearest":  e.Globals["round_nearest"],
			"remainder_of":   e.Globals["remainder_of"],
			"sine_of":        e.Globals["sine_of"],
			"cosine_of":      e.Globals["cosine_of"],
			"tangent_of":     e.Globals["tangent_of"],
			"natural_log_of": e.Globals["natural_log_of"],
			"log_base_10_of": e.Globals["log_base_10_of"],
			"smallest_of":    e.Globals["smallest_of"],
			"largest_of":     e.Globals["largest_of"],
			"root":           e.Globals["square_root_of"],
			"power":          e.Globals["power_of"],
			"abs":            e.Globals["absolute_value"],
			"floor":          e.Globals["round_down"],
			"ceil":           e.Globals["round_up"],
			"round":          e.Globals["round_nearest"],
			"rem":            e.Globals["remainder_of"],
			"sin":            e.Globals["sine_of"],
			"cos":            e.Globals["cosine_of"],
			"tan":            e.Globals["tangent_of"],
			"log":            e.Globals["natural_log_of"],
			"log10":          e.Globals["log_base_10_of"],
			"min":            e.Globals["smallest_of"],
			"max":            e.Globals["largest_of"],
		}
		e.Globals["math_tools"] = e.Globals["c_math"]
		e.Globals["math"] = e.Globals["c_math"]

	case "c/time", "c time", "c_time", "time library":
		e.Globals["c_time"] = map[string]Value{
			"current_time_text":      e.Globals["current_time_text"],
			"current_timestamp":      e.Globals["current_timestamp"],
			"sleep_for_milliseconds": e.Globals["sleep_for_milliseconds"],
			"now":                    e.Globals["current_time_text"],
			"stamp":                  e.Globals["current_timestamp"],
			"sleep":                  e.Globals["sleep_for_milliseconds"],
		}
		e.Globals["time_tools"] = e.Globals["c_time"]
		e.Globals["time"] = e.Globals["c_time"]

	case "c/ctype", "c ctype", "c char", "c characters", "c_char", "ctype", "characters":
		e.Globals["c_char"] = map[string]Value{
			"is_letter":           e.Globals["is_letter"],
			"is_digit":            e.Globals["is_digit"],
			"is_space":            e.Globals["is_space"],
			"is_uppercase_letter": e.Globals["is_uppercase_letter"],
			"is_lowercase_letter": e.Globals["is_lowercase_letter"],
			"letter_to_uppercase": e.Globals["letter_to_uppercase"],
			"letter_to_lowercase": e.Globals["letter_to_lowercase"],
			"letter":              e.Globals["is_letter"],
			"digit":               e.Globals["is_digit"],
			"space":               e.Globals["is_space"],
			"upper":               e.Globals["is_uppercase_letter"],
			"lower":               e.Globals["is_lowercase_letter"],
			"to_upper":            e.Globals["letter_to_uppercase"],
			"to_lower":            e.Globals["letter_to_lowercase"],
		}
		e.Globals["character_tools"] = e.Globals["c_char"]
		e.Globals["characters"] = e.Globals["c_char"]

	case "c/convert", "c convert", "c_convert", "convert":
		e.Globals["c_convert"] = map[string]Value{
			"to_whole_number": e.Globals["to_whole_number"],
			"to_number":       e.Globals["to_number"],
			"to_text":         e.Globals["to_text"],
			"number_to_text":  e.Globals["number_to_text"],
			"text_to_number":  e.Globals["text_to_number"],
			"whole":           e.Globals["to_whole_number"],
			"number":          e.Globals["to_number"],
			"text":            e.Globals["to_text"],
			"from_text":       e.Globals["text_to_number"],
		}
		e.Globals["convert_tools"] = e.Globals["c_convert"]
		e.Globals["convert"] = e.Globals["c_convert"]

	case "c/data", "c data", "c_data", "data", "data tools", "collections":
		e.Globals["c_data"] = map[string]Value{
			"length_of":      e.Globals["length_of"],
			"append_to_list": e.Globals["append_to_list"],
			"add_to_list":    e.Globals["add_to_list"],
			"push_to_list":   e.Globals["push_to_list"],
			"remove_last":    e.Globals["remove_last"],
			"keys_of":        e.Globals["keys_of"],
			"values_of":      e.Globals["values_of"],
			"has_key":        e.Globals["has_key"],
			"contains_item":  e.Globals["contains_item"],
			"range_numbers":  e.Globals["range_numbers"],
			"range_from_to":  e.Globals["range_from_to"],
			"length":         e.Globals["length_of"],
			"add":            e.Globals["append_to_list"],
			"push":           e.Globals["append_to_list"],
			"remove":         e.Globals["remove_last"],
			"remove_key":     e.Globals["map_delete"],
			"keys":           e.Globals["keys_of"],
			"values":         e.Globals["values_of"],
			"has":            e.Globals["has_key"],
			"contains":       e.Globals["contains_item"],
			"range":          e.Globals["range_from_to"],
		}
		e.Globals["data_tools"] = e.Globals["c_data"]
		e.Globals["data"] = e.Globals["c_data"]
	default:
		// unknown non-file import: ignore for now (keeps language flexible)
		_ = n
	}
	return nil
}

func (e *Eval) callFunc(fn *FuncDef, args []Value, parent map[string]Value) (Value, error) {
	if fn.Inline != nil {
		return e.evalExpr(fn.Inline, e.Globals)
	}
	// Function locals shadow globals. Do not copy the complete global
	// environment for every call; lookup falls back to e.Globals lazily.
	local := make(map[string]Value, len(fn.LocalNames)+2)
	e.pushFrame(fn.Name + "()")
	if !fn.NoParams {
		for i, p := range fn.Params {
			var v Value = nil
			if i < len(args) {
				v = args[i]
			}
			if p.Type != "" {
				if err := checkType(v, p.Type); err != nil {
					e.popFrame()
					return nil, e.wrapErr(fmt.Errorf("arg %s: %v", p.Name, err))
				}
			}
			local[p.Name] = v
		}
	}
	if fn.Bytecode != nil {
		v, ret, err := e.execBytecode(fn.Bytecode, local)
		if err != nil {
			e.popFrame()
			return nil, e.wrapErr(err)
		}
		if ret && !fn.NoReturn {
			if err := checkType(v, fn.Ret); err != nil {
				e.popFrame()
				return nil, e.wrapErr(fmt.Errorf("return: %v", err))
			}
		}
		e.popFrame()
		return v, nil
	}
	// function-level typed const/field declarations
	for _, c := range fn.Consts {
		var cv Value = nil
		switch c.Type {
		case "string", "str", "text":
			cv = ""
		case "int", "integer", "whole":
			cv = int64(0)
		case "float", "decimal", "number", "num":
			cv = float64(0)
		case "bool", "boolean":
			cv = false
		case "list", "array":
			cv = []Value{}
		case "map", "object", "dict":
			cv = map[string]Value{}
		}
		local[c.Name] = cv
		if c.Type != "" {
			local["__type__"+c.Name] = c.Type
		}
	}
	v, ret, err := e.execBlock(fn.Body, local)
	if err != nil {
		e.popFrame()
		return nil, e.wrapErr(err)
	}
	if ret && !fn.NoReturn {
		if err := checkType(v, fn.Ret); err != nil {
			e.popFrame()
			return nil, e.wrapErr(fmt.Errorf("return: %v", err))
		}
	}
	e.popFrame()
	return v, nil
}

func (e *Eval) execBytecode(code *Bytecode, env map[string]Value) (Value, bool, error) {
	for _, ins := range code.Ops {
		switch ins.Op {
		case byteEvalStore:
			v, err := e.evalExpr(ins.Value, env)
			if err != nil {
				return nil, false, err
			}
			env[ins.Name] = v
		case byteEval:
			if _, err := e.evalExpr(ins.Value, env); err != nil {
				return nil, false, err
			}
		case byteReturn:
			if ins.Value == nil {
				return nil, true, nil
			}
			v, err := e.evalExpr(ins.Value, env)
			if err != nil {
				return nil, false, err
			}
			return v, true, nil
		}
	}
	return nil, false, nil
}

// execCountWhile specializes the common integer counter loop while keeping the
// normal evaluator for every more dynamic loop.
func (e *Eval) execCountWhile(s *WhileStmt, env map[string]Value) (bool, error) {
	cond, ok := s.Cond.(*BinaryExpr)
	if !ok || (cond.Op != "<" && cond.Op != "<=") {
		return false, nil
	}
	name, ok := cond.L.(*Ident)
	if !ok {
		return false, nil
	}
	bound, ok := cond.R.(*NumberLit)
	if !ok {
		return false, nil
	}
	var limit int64
	if _, err := fmt.Sscanf(bound.Text, "%d", &limit); err != nil {
		return false, nil
	}
	if len(s.Body) != 1 {
		return false, nil
	}
	assign, ok := s.Body[0].(*AssignStmt)
	if !ok {
		return false, nil
	}
	target, ok := assign.Target.(*Ident)
	if !ok || target.Name != name.Name {
		return false, nil
	}
	step, ok := assign.Value.(*BinaryExpr)
	if !ok || step.Op != "+" {
		return false, nil
	}
	left, lok := step.L.(*Ident)
	right, rok := step.R.(*NumberLit)
	if !lok || !rok || left.Name != name.Name || right.Text != "1" {
		return false, nil
	}
	current, ok := e.lookup(env, name.Name)
	if !ok {
		return false, nil
	}
	value := toInt(current)
	for {
		if cond.Op == "<" && value >= limit || cond.Op == "<=" && value > limit {
			break
		}
		value++
	}
	env[name.Name] = value
	return true, nil
}

func (e *Eval) lookup(env map[string]Value, name string) (Value, bool) {
	if v, ok := env[name]; ok {
		return v, true
	}
	v, ok := e.Globals[name]
	return v, ok
}

func (e *Eval) execBlock(stmts []Stmt, env map[string]Value) (Value, bool, error) {
	for _, st := range stmts {
		switch s := st.(type) {
		case *LetStmt:
			v, err := e.evalExpr(s.Value, env)
			if err != nil {
				return nil, false, err
			}
			if len(s.Names) <= 1 {
				name := ""
				if len(s.Names) == 1 {
					name = s.Names[0]
				}
				if s.Type != "" {
					if err := checkType(v, s.Type); err != nil {
						return nil, false, fmt.Errorf("type error for %s: %v", name, err)
					}
					env["__type__"+name] = s.Type
				}
				env[name] = v
			} else {
				arr, ok := v.([]Value)
				if !ok {
					return nil, false, fmt.Errorf("expected %d values to unpack, got %T", len(s.Names), v)
				}
				for i, name := range s.Names {
					if i < len(arr) {
						env[name] = arr[i]
					} else {
						env[name] = nil
					}
				}
			}
		case *BreakStmt:
			return nil, false, fmt.Errorf("__break__")
		case *ContinueStmt:
			return nil, false, fmt.Errorf("__continue__")
		case *AssignStmt:
			v, err := e.evalExpr(s.Value, env)
			if err != nil {
				return nil, false, err
			}
			switch t := s.Target.(type) {
			case *Ident:
				if tv, ok := e.lookup(env, "__type__"+t.Name); ok {
					if ts, ok2 := tv.(string); ok2 && ts != "" {
						if err := checkType(v, ts); err != nil {
							return nil, false, fmt.Errorf("type error for %s: %v", t.Name, err)
						}
					}
				}
				env[t.Name] = v
			case *MemberExpr:
				objV, err := e.evalExpr(t.X, env)
				if err != nil {
					return nil, false, err
				}
				if sv, ok := objV.(*StructVal); ok {
					if def, ok := e.Structs[sv.Name]; ok {
						for _, f := range def.Fields {
							if f.Name == t.Name && f.Type != "" {
								if err := checkType(v, f.Type); err != nil {
									return nil, false, fmt.Errorf("type error for %s.%s: %v", sv.Name, t.Name, err)
								}
							}
						}
					}
					sv.Fields[t.Name] = v
				} else {
					return nil, false, fmt.Errorf("cannot assign field on %T", objV)
				}
			case *IndexExpr:
				objV, err := e.evalExpr(t.X, env)
				if err != nil {
					return nil, false, err
				}
				idxV, err := e.evalExpr(t.Index, env)
				if err != nil {
					return nil, false, err
				}
				if arr, ok := objV.([]Value); ok {
					i := int(toInt(idxV))
					if i >= 0 && i < len(arr) {
						arr[i] = v
					}
				} else if m, ok := objV.(map[string]Value); ok {
					m[sval(idxV)] = v
				} else {
					return nil, false, fmt.Errorf("index assign on %T", objV)
				}
			}
		case *ReturnStmt:
			if s.Value == nil {
				return nil, true, nil
			}
			v, err := e.evalExpr(s.Value, env)
			if err != nil {
				return nil, false, err
			}
			return v, true, nil
		case *IfStmt:
			cond, err := e.evalExpr(s.Cond, env)
			if err != nil {
				return nil, false, err
			}
			if truthy(cond) {
				v, ret, err := e.execBlock(s.Then, env)
				if err != nil || ret {
					return v, ret, err
				}
			} else if len(s.Else) > 0 {
				v, ret, err := e.execBlock(s.Else, env)
				if err != nil || ret {
					return v, ret, err
				}
			}
		case *WhileStmt:
			if handled, err := e.execCountWhile(s, env); handled {
				if err != nil {
					return nil, false, err
				}
				continue
			}
			for {
				cond, err := e.evalExpr(s.Cond, env)
				if err != nil {
					return nil, false, err
				}
				if !truthy(cond) {
					break
				}
				v, ret, err := e.execBlock(s.Body, env)
				if err != nil {
					if err.Error() == "__break__" {
						break
					}
					if err.Error() == "__continue__" {
						continue
					}
					return nil, false, err
				}
				if ret {
					return v, true, nil
				}
			}
		case *ForInStmt:
			it, err := e.evalExpr(s.Iter, env)
			if err != nil {
				return nil, false, err
			}
			switch col := it.(type) {
			case []Value:
				for i, item := range col {
					if s.Name2 == "" {
						env[s.Name] = item
					} else {
						env[s.Name] = int64(i)
						env[s.Name2] = item
					}
					v, ret, err := e.execBlock(s.Body, env)
					if err != nil {
						if err.Error() == "__break__" {
							break
						}
						if err.Error() == "__continue__" {
							continue
						}
						return nil, false, err
					}
					if ret {
						return v, true, nil
					}
				}
			case map[string]Value:
				for k, val := range col {
					if s.Name2 == "" {
						env[s.Name] = k
					} else {
						env[s.Name] = k
						env[s.Name2] = val
					}
					v, ret, err := e.execBlock(s.Body, env)
					if err != nil {
						if err.Error() == "__break__" {
							break
						}
						if err.Error() == "__continue__" {
							continue
						}
						return nil, false, err
					}
					if ret {
						return v, true, nil
					}
				}
			default:
				return nil, false, fmt.Errorf("for-in expects list or map, got %T", it)
			}
		case *ThrowStmt:
			v, err := e.evalExpr(s.Value, env)
			if err != nil {
				return nil, false, err
			}
			return nil, false, fmt.Errorf("__throw__:%s", sval(v))
		case *TryStmt:
			v, ret, err := e.execBlock(s.Body, env)
			if err != nil {
				if strings.HasPrefix(err.Error(), "__break__") || strings.HasPrefix(err.Error(), "__continue__") {
					return nil, false, err
				}
				raw := err.Error()
				if s.CatchType != "" && !matchesExceptionType(raw, s.CatchType) {
					return nil, false, err
				}
				msg := raw
				if strings.HasPrefix(msg, "__throw__:") {
					msg = strings.TrimPrefix(msg, "__throw__:")
				}
				if idx := strings.Index(msg, "\nstack:"); idx >= 0 {
					msg = msg[:idx]
				}
				env[s.Name] = professionalError(msg)
				hv, hret, herr := e.execBlock(s.Handler, env)
				if herr != nil || hret {
					return hv, hret, herr
				}
				// handled: continue executing rest of block
			}
			if ret {
				return v, true, nil
			}
		case *ExprStmt:
			_, err := e.evalExpr(s.X, env)
			if err != nil {
				return nil, false, err
			}
		}
	}
	return nil, false, nil
}

func professionalError(msg string) string {
	m := strings.TrimSpace(msg)
	lower := strings.ToLower(m)
	kind := "RuntimeError"
	hint := "Check the failing line and the values used there."

	switch {
	case strings.HasPrefix(lower, "type_error:"):
		kind = "TypeError"
		hint = "Use the correct value type or convert it (for example change_to/to_number/to_text)."
	case strings.Contains(lower, "undefined name"):
		kind = "NameError"
		hint = "Declare the variable first (var name = ...) or check spelling."
	case strings.Contains(lower, "not callable"):
		kind = "CallError"
		hint = "Call a function value. Check the function name and module import."
	case strings.Contains(lower, "index out of range") || strings.Contains(lower, "out of range"):
		kind = "IndexError"
		hint = "Check list length before accessing an index."
	case strings.Contains(lower, "expects") && strings.Contains(lower, "argument"):
		kind = "ArgumentError"
		hint = "Check the function signature and pass the correct number/order of arguments."
	case strings.Contains(lower, "expects"):
		kind = "ArgumentError"
		hint = "Check the function arguments (count and types)."
	case strings.Contains(lower, "division by zero"):
		kind = "MathError"
		hint = "Make sure the divisor is not zero before dividing."
	case strings.Contains(lower, "no such file") || strings.Contains(lower, "cannot find") || strings.Contains(lower, "does not exist"):
		kind = "FileError"
		hint = "Check the file path and make sure the file exists."
	case strings.Contains(lower, "permission denied"):
		kind = "PermissionError"
		hint = "Check file/folder permissions or run with the required access."
	case strings.Contains(lower, "json") || strings.Contains(lower, "unmarshal") || strings.Contains(lower, "marshal") || strings.Contains(lower, "invalid character") || strings.Contains(lower, "unexpected end of json"):
		kind = "JSONError"
		hint = "Check JSON format/quotes/commas, or verify the value can be encoded."
	case strings.Contains(lower, "bind:") || strings.Contains(lower, "address already in use"):
		kind = "NetworkError"
		hint = "The port is already in use. Stop the other process or use a different port."
	case strings.Contains(lower, "connection refused") || strings.Contains(lower, "timeout") || strings.Contains(lower, "network") || strings.Contains(lower, "http"):
		kind = "NetworkError"
		hint = "Check host/port/URL and make sure the service is running."
	case strings.Contains(lower, "disabled by nox_safe") || strings.Contains(lower, "allow_run") || strings.Contains(lower, "allow_fs") || strings.Contains(lower, "allow_net"):
		kind = "SecurityError"
		hint = "This action is blocked by sandbox settings. Use the right --allow-* flag or env setting if intended."
	case strings.Contains(lower, "cannot assign") || strings.Contains(lower, "immutable"):
		kind = "AssignmentError"
		hint = "Use a mutable variable (`var`) or assign to a valid field/index."
	case strings.Contains(lower, "import") || strings.Contains(lower, "module"):
		kind = "ImportError"
		hint = "Check the module name/path and that it is available."
	}

	// keep original message, but make it professional/clear
	return fmt.Sprintf("%s: %s | Hint: %s", kind, m, hint)
}

func matchesExceptionType(message, catchType string) bool {
	catchType = strings.ToLower(strings.TrimSpace(catchType))
	switch catchType {
	case "type", "type_error", "conversion", "conversion_error":
		return strings.HasPrefix(message, "type_error:")
	case "throw", "user":
		return strings.HasPrefix(message, "__throw__:")
	case "any", "error", "runtime":
		return true
	default:
		return strings.HasPrefix(message, catchType+":")
	}
}

func (e *Eval) evalExpr(ex Expr, env map[string]Value) (Value, error) {
	switch x := ex.(type) {
	case *StringLit:
		v, err := e.interpolate(x.Text, env)
		if err != nil {
			return nil, err
		}
		return v, nil
	case *NumberLit:
		if strings.Contains(x.Text, ".") {
			f, err := strconvParseFloat(x.Text)
			if err != nil {
				return 0.0, nil
			}
			return f, nil
		}
		var n int64
		fmt.Sscanf(x.Text, "%d", &n)
		return n, nil
	case *BoolLit:
		return x.V, nil
	case *NilLit:
		return nil, nil
	case *Ident:
		if v, ok := e.lookup(env, x.Name); ok {
			return v, nil
		}
		if v, ok := e.Globals[x.Name]; ok {
			return v, nil
		}
		if x.Name == "True" || x.Name == "true" {
			return true, nil
		}
		if x.Name == "False" || x.Name == "false" {
			return false, nil
		}
		if x.Name == "nil" || x.Name == "none" || x.Name == "nothing" {
			return nil, nil
		}
		if x.Name == "yes" { return true, nil }
		if x.Name == "no" { return false, nil }
		return nil, fmt.Errorf("undefined name %q", x.Name)
	case *ListLit:
		var out []Value
		for _, el := range x.Elems {
			v, err := e.evalExpr(el, env)
			if err != nil {
				return nil, err
			}
			out = append(out, v)
		}
		return out, nil
	case *MapLit:
		m := map[string]Value{}
		for i, k := range x.Keys {
			kv, err := e.evalExpr(k, env)
			if err != nil {
				return nil, err
			}
			vv, err := e.evalExpr(x.Vals[i], env)
			if err != nil {
				return nil, err
			}
			m[sval(kv)] = vv
		}
		return m, nil
	case *StructLit:
		sv := &StructVal{Name: x.Name, Fields: map[string]Value{}}
		for _, f := range x.Fields {
			vv, err := e.evalExpr(f.Value, env)
			if err != nil {
				return nil, err
			}
			sv.Fields[f.Name] = vv
		}
		return sv, nil
	case *MemberExpr:
		obj, err := e.evalExpr(x.X, env)
		if err != nil {
			return nil, err
		}
		switch sv := obj.(type) {
		case *StructVal:
			return sv.Fields[x.Name], nil
		case map[string]Value:
			return sv[x.Name], nil
		default:
			return nil, nil
		}
	case *IndexExpr:
		obj, err := e.evalExpr(x.X, env)
		if err != nil {
			return nil, err
		}
		idx, err := e.evalExpr(x.Index, env)
		if err != nil {
			return nil, err
		}
		if arr, ok := obj.([]Value); ok {
			i := int(toInt(idx))
			if i >= 0 && i < len(arr) {
				return arr[i], nil
			}
			return nil, nil
		}
		if m, ok := obj.(map[string]Value); ok {
			return m[sval(idx)], nil
		}
		if str, ok := obj.(string); ok {
			i := int(toInt(idx))
			r := []rune(str)
			if i >= 0 && i < len(r) {
				return string(r[i]), nil
			}
			return nil, nil
		}
		return nil, nil
	case *SliceExpr:
		obj, err := e.evalExpr(x.X, env)
		if err != nil {
			return nil, err
		}
		s0 := 0
		hasEnd := false
		eend := 0
		if x.Start != nil {
			sv, err := e.evalExpr(x.Start, env)
			if err != nil {
				return nil, err
			}
			s0 = int(toInt(sv))
		}
		if x.End != nil {
			evv, err := e.evalExpr(x.End, env)
			if err != nil {
				return nil, err
			}
			eend = int(toInt(evv))
			hasEnd = true
		}
		switch v := obj.(type) {
		case []Value:
			if s0 < 0 {
				s0 = 0
			}
			if !hasEnd || eend > len(v) {
				eend = len(v)
			}
			if s0 > eend {
				s0 = eend
			}
			return append([]Value{}, v[s0:eend]...), nil
		case string:
			r := []rune(v)
			if s0 < 0 {
				s0 = 0
			}
			if !hasEnd || eend > len(r) {
				eend = len(r)
			}
			if s0 > eend {
				s0 = eend
			}
			return string(r[s0:eend]), nil
		default:
			return nil, fmt.Errorf("slice not supported on %T", obj)
		}
	case *UnaryExpr:
		v, err := e.evalExpr(x.X, env)
		if err != nil {
			return nil, err
		}
		if x.Op == "!" || x.Op == "not" {
			return !truthy(v), nil
		}
		if x.Op == "-" {
			switch n := v.(type) {
			case float64:
				return -n, nil
			case int64:
				return -n, nil
			case int:
				return -int64(n), nil
			default:
				return -toFloat(v), nil
			}
		}
		return v, nil
	case *BinaryExpr:
		// short-circuit logic
		if x.Op == "and" {
			l, err := e.evalExpr(x.L, env)
			if err != nil {
				return nil, err
			}
			if !truthy(l) {
				return false, nil
			}
			r, err := e.evalExpr(x.R, env)
			if err != nil {
				return nil, err
			}
			return truthy(r), nil
		}
		if x.Op == "or" {
			l, err := e.evalExpr(x.L, env)
			if err != nil {
				return nil, err
			}
			if truthy(l) {
				return true, nil
			}
			r, err := e.evalExpr(x.R, env)
			if err != nil {
				return nil, err
			}
			return truthy(r), nil
		}
		l, err := e.evalExpr(x.L, env)
		if err != nil {
			return nil, err
		}
		r, err := e.evalExpr(x.R, env)
		if err != nil {
			return nil, err
		}
		// Common integer arithmetic avoids the generic conversion helpers.
		if li, lok := l.(int64); lok {
			if ri, rok := r.(int64); rok {
				switch x.Op {
				case "+":
					return li + ri, nil
				case "-":
					return li - ri, nil
				case "*":
					return li * ri, nil
				case "/":
					if ri == 0 {
						return int64(0), nil
					}
					return li / ri, nil
				case "%":
					if ri == 0 {
						return int64(0), nil
					}
					return li % ri, nil
				case "<":
					return li < ri, nil
				case "<=":
					return li <= ri, nil
				case ">":
					return li > ri, nil
				case ">=":
					return li >= ri, nil
				}
			}
		}
		switch x.Op {
		case "+":
			if ls, ok := l.(string); ok {
				return ls + sval(r), nil
			}
			if rs, ok := r.(string); ok {
				return sval(l) + rs, nil
			}
			if lf, ok := l.(float64); ok {
				return lf + toFloat(r), nil
			}
			if rf, ok := r.(float64); ok {
				return toFloat(l) + rf, nil
			}
			return toInt(l) + toInt(r), nil
		case "-":
			return toInt(l) - toInt(r), nil
		case "*":
			return toInt(l) * toInt(r), nil
		case "/":
			if toInt(r) == 0 {
				return int64(0), nil
			}
			return toInt(l) / toInt(r), nil
		case "%":
			if toInt(r) == 0 {
				return int64(0), nil
			}
			return toInt(l) % toInt(r), nil
		case "==":
			return equals(l, r), nil
		case "!=":
			return !equals(l, r), nil
		case "<":
			return toFloat(l) < toFloat(r), nil
		case "<=":
			return toFloat(l) <= toFloat(r), nil
		case ">":
			return toFloat(l) > toFloat(r), nil
		case ">=":
			return toFloat(l) >= toFloat(r), nil
		}
		return nil, nil
	case *CallExpr:
		// Direct global calls are stable after program setup. Cache their
		// resolved callable per AST call site, but never bypass a local
		// variable that shadows the global name.
		if id, ok := x.Callee.(*Ident); ok {
			if _, shadowed := env[id.Name]; !shadowed {
				var fnv Value
				if x.CacheReady {
					fnv = x.Cached
				} else if resolved, exists := e.Globals[id.Name]; exists {
					x.Cached = resolved
					x.CacheReady = true
					fnv = resolved
				}
				if fnv != nil {
					args := make([]Value, 0, len(x.Args))
					for _, a := range x.Args {
						v, err := e.evalExpr(a, env)
						if err != nil {
							return nil, err
						}
						args = append(args, v)
					}
					switch fn := fnv.(type) {
					case *BuiltinFn:
						return fn.Fn(e, args)
					case *FuncVal:
						return e.callFunc(fn.Def, args, env)
					}
				}
			}
		}
		// method-style call: obj.method(args...) -> method(obj, args...) when obj is a struct
		if me, ok := x.Callee.(*MemberExpr); ok {
			obj, err := e.evalExpr(me.X, env)
			if err != nil {
				return nil, err
			}
			// if it's a struct, allow method dispatch
			if sv, ok := obj.(*StructVal); ok {
				// callable field on struct
				if fv, exists := sv.Fields[me.Name]; exists {
					switch fn := fv.(type) {
					case *BuiltinFn:
						var args []Value
						for _, a := range x.Args {
							v, err := e.evalExpr(a, env)
							if err != nil {
								return nil, err
							}
							args = append(args, v)
						}
						return fn.Fn(e, args)
					case *FuncVal:
						var args []Value
						for _, a := range x.Args {
							v, err := e.evalExpr(a, env)
							if err != nil {
								return nil, err
							}
							args = append(args, v)
						}
						return e.callFunc(fn.Def, args, env)
					}
				}
				// global function with same name: prepend struct obj
				if fnv, ok := e.Globals[me.Name]; ok {
					switch fn := fnv.(type) {
					case *FuncVal:
						var args []Value
						args = append(args, obj)
						for _, a := range x.Args {
							v, err := e.evalExpr(a, env)
							if err != nil {
								return nil, err
							}
							args = append(args, v)
						}
						return e.callFunc(fn.Def, args, env)
					}
				}
				// Type_method fallback
				key := strings.ToLower(sv.Name) + "_" + me.Name
				if fnv, ok := e.Globals[key]; ok {
					if fn, ok2 := fnv.(*FuncVal); ok2 {
						var args []Value
						args = append(args, obj)
						for _, a := range x.Args {
							v, err := e.evalExpr(a, env)
							if err != nil {
								return nil, err
							}
							args = append(args, v)
						}
						return e.callFunc(fn.Def, args, env)
					}
				}
			}
			// for maps/modules (like c_math), fall through to normal member-call resolution
		}
		cal, err := e.evalExpr(x.Callee, env)
		if err != nil {
			return nil, err
		}
		var args []Value
		for _, a := range x.Args {
			v, err := e.evalExpr(a, env)
			if err != nil {
				return nil, err
			}
			args = append(args, v)
		}
		switch fn := cal.(type) {
		case *BuiltinFn:
			return fn.Fn(e, args)
		case *FuncVal:
			return e.callFunc(fn.Def, args, env)
		default:
			return nil, fmt.Errorf("not callable: %T", cal)
		}
	default:
		return nil, nil
	}
}

func equals(a, b Value) bool {
	switch av := a.(type) {
	case string:
		bv, ok := b.(string)
		return ok && av == bv
	case bool:
		bv, ok := b.(bool)
		return ok && av == bv
	case int64:
		switch bv := b.(type) {
		case int64:
			return av == bv
		case int:
			return av == int64(bv)
		case float64:
			return float64(av) == bv
		}
	case int:
		return equals(int64(av), b)
	case float64:
		return av == toFloat(b)
	case nil:
		return b == nil
	}
	return fmt.Sprintf("%v", a) == fmt.Sprintf("%v", b)
}

func (e *Eval) interpolate(s string, env map[string]Value) (string, error) {
	// replace {expr} with evaluated values; supports full expressions like {name}, {obj.field}, {rank(person.score)}
	// leave {} / {0} style placeholders for printf formatting
	// use {{ and }} to write literal braces
	runes := []rune(s)
	var out strings.Builder
	for i := 0; i < len(runes); i++ {
		if runes[i] == '{' && i+1 < len(runes) && runes[i+1] == '{' {
			out.WriteRune('{')
			i++
			continue
		}
		if runes[i] == '}' && i+1 < len(runes) && runes[i+1] == '}' {
			out.WriteRune('}')
			i++
			continue
		}
		if runes[i] == '{' {
			j := i + 1
			depth := 1
			for j < len(runes) && depth > 0 {
				if runes[j] == '{' {
					depth++
				}
				if runes[j] == '}' {
					depth--
					if depth == 0 {
						break
					}
				}
				j++
			}
			if j < len(runes) && runes[j] == '}' {
				expr := strings.TrimSpace(string(runes[i+1 : j]))
				// keep empty/numeric placeholders for printf-style formatting
				if expr == "" {
					out.WriteString("{}")
					i = j
					continue
				}
				if _, err := strconvParseInt(expr); err == nil {
					out.WriteString("{" + expr + "}")
					i = j
					continue
				}
				val, err := e.evalInterpExpr(expr, env)
				if err != nil {
					return "", fmt.Errorf("interpolation error in {%s}: %v", expr, err)
				}
				out.WriteString(sval(val))
				i = j
				continue
			}
		}
		out.WriteRune(runes[i])
	}
	return out.String(), nil
}

func (e *Eval) evalInterpExpr(expr string, env map[string]Value) (Value, error) {
	// try full expression parse (supports {name}, {obj.field}, {rank(person.score)}, {a + b})
	p := &Parser{toks: lex(expr), file: "<interp>"}
	ex, err := p.parseExpr()
	if err == nil {
		// Reject undefined bare identifiers early (Ident eval returns nil for unknown names).
		if id, ok := ex.(*Ident); ok {
			if _, exists := e.lookup(env, id.Name); !exists {
				if _, exists = e.Globals[id.Name]; !exists {
					switch id.Name {
					case "true", "false", "True", "False", "nil", "none", "nothing", "yes", "no":
						// allowed literals
					default:
						return nil, fmt.Errorf("undefined name %q", id.Name)
					}
				}
			}
		}
		v, err2 := e.evalExpr(ex, env)
		if err2 == nil {
			return v, nil
		}
		return nil, err2
	}
	// fallback: simple dot path
	parts := strings.Split(strings.TrimSpace(expr), ".")
	if len(parts) == 0 {
		return nil, fmt.Errorf("empty interpolation expression")
	}
	v, ok := e.lookup(env, parts[0])
	if !ok {
		v, ok = e.Globals[parts[0]]
	}
	if !ok {
		return nil, fmt.Errorf("undefined name %q", parts[0])
	}
	cur := v
	for _, pp := range parts[1:] {
		switch sv := cur.(type) {
		case *StructVal:
			fv, exists := sv.Fields[pp]
			if !exists {
				return nil, fmt.Errorf("unknown field %q", pp)
			}
			cur = fv
		case map[string]Value:
			fv, exists := sv[pp]
			if !exists {
				return nil, fmt.Errorf("unknown key %q", pp)
			}
			cur = fv
		default:
			return nil, fmt.Errorf("cannot access %q on %T", pp, cur)
		}
	}
	return cur, nil
}

func strconvParseFloat(s string) (float64, error) {
	var f float64
	_, err := fmt.Sscanf(s, "%f", &f)
	return f, err
}

func filepathAbs(p string) (string, error) { return filepath.Abs(p) }
func sha256Sum(b []byte) string            { h := sha256.Sum256(b); return hex.EncodeToString(h[:]) }
func runtimeOS() string                    { return runtime.GOOS }
func runtimeArch() string                  { return runtime.GOARCH }
func runtimeNumCPU() int                   { return runtime.NumCPU() }
func runRepl() {
	ev := NewEval()
	sc := bufio.NewScanner(os.Stdin)
	fmt.Println("Noxium REPL (type :q to quit)")
	for {
		fmt.Print("zn> ")
		if !sc.Scan() {
			break
		}
		line := sc.Text()
		if strings.TrimSpace(line) == ":q" {
			break
		}
		src := "owner repl\nfunction __repl__(){\n" + line + "\n}\nrun __repl__()"
		prog, err := Parse(src, "<repl>")
		if err != nil {
			fmt.Println(err)
			continue
		}
		if err := ev.Run(prog); err != nil {
			fmt.Println(err)
		}
	}
}

func parseCSVValue(s string) Value {
	s = strings.TrimSpace(s)
	if s == "" { return "" }
	if i, err := strconv.ParseInt(s, 10, 64); err == nil { return i }
	if f, err := strconv.ParseFloat(s, 64); err == nil { return f }
	if s == "true" { return true }
	if s == "false" { return false }
	return s
}

func buildChartPy(kind, xj, yj, title, xlabel, ylabel, outPath string) string {
	// simple matplotlib chart renderer
	esc := func(v string) string { b,_ := json.Marshal(v); return string(b) }
	return fmt.Sprintf(`import json, matplotlib
matplotlib.use('Agg')
import matplotlib.pyplot as plt
xs = json.loads(%s)
ys = json.loads(%s)
title = %s
xlabel = %s
ylabel = %s
out = %s
kind = %s
plt.figure(figsize=(8,4.5))
if kind == 'bar':
    plt.bar(xs, ys)
elif kind == 'line':
    plt.plot(xs, ys, marker='o')
elif kind == 'pie':
    plt.pie(ys, labels=xs, autopct='%%1.1f%%%%')
elif kind == 'scatter':
    plt.scatter(xs, ys)
else:
    plt.plot(xs, ys)
if kind != 'pie':
    plt.xlabel(xlabel)
    plt.ylabel(ylabel)
plt.title(title)
plt.tight_layout()
plt.savefig(out, dpi=150)
print(out)
`, esc(xj), esc(yj), esc(title), esc(xlabel), esc(ylabel), esc(outPath), esc(kind))
}

func compileWF(src string) string {
	lines := strings.Split(strings.ReplaceAll(src, "\r\n", "\n"), "\n")
	trimq := func(v string) string {
		v = strings.TrimSpace(v)
		if len(v) >= 2 && ((v[0] == '"' && v[len(v)-1] == '"') || (v[0] == '\'' && v[len(v)-1] == '\'')) {
			return v[1 : len(v)-1]
		}
		return v
	}
	getStr := func(line, prefix string) (string, bool) {
		if strings.HasPrefix(line, prefix+" ") || strings.HasPrefix(line, prefix+"\t") {
			return trimq(strings.TrimSpace(line[len(prefix):])), true
		}
		if line == prefix {
			return "", true
		}
		return "", false
	}

	title := "WEBFORGE"
	var body []string
	css := []string{
		"body{margin:0;padding:40px;font-family:Inter,system-ui,sans-serif;background:radial-gradient(circle at top,#1e1b4b 0%,#020617 45%,#000 100%);color:#e5e7eb;min-height:100vh;}",
		".card{padding:20px;margin:14px 0;border-radius:16px;background:rgba(30,41,59,.75);border:1px solid rgba(148,163,184,.18);box-shadow:0 10px 30px rgba(0,0,0,.25);backdrop-filter:blur(8px);}",
		"button,.wf-link{cursor:pointer;border:0;padding:12px 18px;border-radius:12px;font-weight:600;transition:transform .15s ease,box-shadow .15s ease,opacity .15s ease;text-decoration:none;display:inline-block;margin:6px 8px 6px 0;}",
		"button:hover,.wf-link:hover{transform:translateY(-2px);opacity:.96;}",
		".wf-section{margin:28px 0;}",
		"h1{font-size:48px;letter-spacing:.04em;margin:0 0 10px;background:linear-gradient(90deg,#a78bfa,#60a5fa,#22d3ee);-webkit-background-clip:text;background-clip:text;color:transparent;}",
		"p{line-height:1.7;}",
		".hero{max-width:1100px;margin:0 auto;}",
		"img{max-width:100%;border-radius:16px;border:1px solid rgba(148,163,184,.2);box-shadow:0 10px 30px rgba(0,0,0,.35);}",
	}
	var js []string
	section := "" // page/design/behavior
	designTarget := ""
	designProps := map[string]string{}
	behaviorTarget := ""
	behaviorEvent := ""
	pageStack := []string{} // open nested blocks inside page

	flushDesign := func() {
		if designTarget == "" {
			return
		}
		sel := "body"
		target := strings.TrimSpace(designTarget)
		if target == "heading" {
			sel = "h1,h2,h3"
		} else if target == "paragraph" {
			sel = "p"
		} else if target == "card" {
			sel = ".card"
		} else if strings.HasPrefix(target, "button ") {
			name := strings.TrimSpace(strings.TrimPrefix(target, "button "))
			if name == "" || name == "button" {
				sel = "button"
			} else {
				sel = "[data-wf='" + htmlEscapeWF(name) + "']"
			}
		} else if target == "page" || target == "website" {
			sel = "body"
		}
		rules := []string{}
		for k, v := range designProps {
			switch k {
			case "background":
				rules = append(rules, "background:"+v)
			case "text color", "color":
				rules = append(rules, "color:"+v)
			case "font":
				rules = append(rules, "font-family:"+v)
			case "size":
				rules = append(rules, "font-size:"+v+"px")
			case "align":
				rules = append(rules, "text-align:"+v)
			case "padding":
				rules = append(rules, "padding:"+v+"px")
			case "margin":
				rules = append(rules, "margin:"+v+"px")
			case "round corners":
				rules = append(rules, "border-radius:"+v+"px")
			case "glow":
				rules = append(rules, "box-shadow:0 0 20px "+v)
			case "width":
				rules = append(rules, "width:"+v)
			case "height":
				rules = append(rules, "height:"+v)
			}
		}
		if len(rules) > 0 {
			css = append(css, sel+"{"+strings.Join(rules, ";")+";}")
		}
		designTarget = ""
		designProps = map[string]string{}
	}

	for _, raw := range lines {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "//") || strings.HasPrefix(line, "#") {
			continue
		}
		if strings.HasPrefix(line, "website ") && strings.HasSuffix(line, "{") {
			continue
		}
		if line == "page {" {
			section = "page"
			pageStack = nil
			continue
		}
		if line == "design {" {
			section = "design"
			designTarget = ""
			designProps = map[string]string{}
			continue
		}
		if line == "behavior {" {
			section = "behavior"
			behaviorTarget = ""
			behaviorEvent = ""
			continue
		}

		if line == "}" {
			switch section {
			case "design":
				if designTarget != "" {
					flushDesign()
				} else {
					section = ""
				}
			case "behavior":
				if behaviorTarget != "" {
					behaviorTarget = ""
					behaviorEvent = ""
				} else {
					section = ""
				}
			case "page":
				if len(pageStack) > 0 {
					last := pageStack[len(pageStack)-1]
					pageStack = pageStack[:len(pageStack)-1]
					if last == "section" {
						body = append(body, "</section>")
					} else {
						body = append(body, "</div>")
					}
				} else {
					section = ""
				}
			default:
				// closing website or unknown block
			}
			continue
		}

		switch section {
		case "page":
			if v, ok := getStr(line, "title"); ok {
				title = v
				continue
			}
			if v, ok := getStr(line, "heading"); ok {
				body = append(body, "<h1>"+htmlEscapeWF(v)+"</h1>")
				continue
			}
			if v, ok := getStr(line, "paragraph"); ok {
				body = append(body, "<p>"+htmlEscapeWF(v)+"</p>")
				continue
			}
			if strings.HasPrefix(line, "button ") {
				rest := strings.TrimSpace(strings.TrimPrefix(line, "button "))
				name := ""
				label := rest
				if idx := strings.Index(rest, " as "); idx >= 0 {
					label = strings.TrimSpace(rest[:idx])
					name = strings.TrimSpace(rest[idx+4:])
				}
				label = trimq(label)
				body = append(body, fmt.Sprintf("<button data-wf=\"%s\">%s</button>", htmlEscapeWF(name), htmlEscapeWF(label)))
				continue
			}
			if strings.HasPrefix(line, "image ") {
				rest := strings.TrimSpace(strings.TrimPrefix(line, "image "))
				name := ""
				srcPath := rest
				if idx := strings.Index(rest, " as "); idx >= 0 {
					srcPath = strings.TrimSpace(rest[:idx])
					name = strings.TrimSpace(rest[idx+4:])
				}
				srcPath = trimq(srcPath)
				body = append(body, fmt.Sprintf("<img data-wf=\"%s\" src=\"%s\" alt=\"%s\"/>", htmlEscapeWF(name), htmlEscapeWF(srcPath), htmlEscapeWF(name)))
				continue
			}
			if strings.HasPrefix(line, "link ") {
				rest := strings.TrimSpace(strings.TrimPrefix(line, "link "))
				name := ""; href := "#"; label := rest
				if idx := strings.Index(rest, " as "); idx >= 0 { name = strings.TrimSpace(rest[idx+4:]); rest = strings.TrimSpace(rest[:idx]) }
				if idx := strings.Index(rest, " to "); idx >= 0 { label = trimq(strings.TrimSpace(rest[:idx])); href = trimq(strings.TrimSpace(rest[idx+4:])) } else { label = trimq(rest) }
				body = append(body, fmt.Sprintf("<a class=\"wf-link\" data-wf=\"%s\" href=\"%s\" style=\"background:#2563eb;color:white;\">%s</a>", htmlEscapeWF(name), htmlEscapeWF(href), htmlEscapeWF(label)))
				continue
			}
			if strings.HasPrefix(line, "section ") && strings.HasSuffix(line, "{") {
				name := trimq(strings.TrimSuffix(strings.TrimSpace(strings.TrimPrefix(line, "section ")), "{"))
				body = append(body, "<section class=\"wf-section\"><h2>"+htmlEscapeWF(name)+"</h2>")
				pageStack = append(pageStack, "section")
				continue
			}
			if strings.HasPrefix(line, "card ") && strings.HasSuffix(line, "{") {
				name := trimq(strings.TrimSuffix(strings.TrimSpace(strings.TrimPrefix(line, "card ")), "{"))
				body = append(body, "<div class=\"card\"><h3>"+htmlEscapeWF(name)+"</h3>")
				pageStack = append(pageStack, "card")
				continue
			}
			if line == "footer {" {
				body = append(body, "<footer class=\"wf-footer\">")
				pageStack = append(pageStack, "footer")
				continue
			}
			if line == "navigation {" || line == "nav {" {
				body = append(body, "<nav class=\"wf-nav\">")
				pageStack = append(pageStack, "nav")
				continue
			}

		case "design":
			if strings.HasSuffix(line, "{") {
				flushDesign()
				designTarget = strings.TrimSpace(strings.TrimSuffix(line, "{"))
				designProps = map[string]string{}
				continue
			}
			// top-level design directives
			if designTarget == "" {
				if strings.HasPrefix(line, "background ") {
					css = append(css, "body{background:"+trimq(strings.TrimPrefix(line, "background "))+";}")
					continue
				}
				if strings.HasPrefix(line, "text color ") {
					css = append(css, "body{color:"+trimq(strings.TrimPrefix(line, "text color "))+";}")
					continue
				}
				if strings.HasPrefix(line, "font ") {
					css = append(css, "body{font-family:"+trimq(strings.TrimPrefix(line, "font "))+";}")
					continue
				}
				if strings.HasPrefix(line, "size ") {
					css = append(css, "body{font-size:"+strings.TrimSpace(strings.TrimPrefix(line, "size "))+"px;}")
					continue
				}
			}
			// inside a target block
			if strings.HasPrefix(line, "background ") {
				designProps["background"] = trimq(strings.TrimPrefix(line, "background "))
				continue
			}
			if strings.HasPrefix(line, "text color ") {
				designProps["text color"] = trimq(strings.TrimPrefix(line, "text color "))
				continue
			}
			if strings.HasPrefix(line, "color ") {
				designProps["color"] = trimq(strings.TrimPrefix(line, "color "))
				continue
			}
			if strings.HasPrefix(line, "font ") {
				designProps["font"] = trimq(strings.TrimPrefix(line, "font "))
				continue
			}
			if strings.HasPrefix(line, "size ") {
				designProps["size"] = strings.TrimSpace(strings.TrimPrefix(line, "size "))
				continue
			}
			if strings.HasPrefix(line, "align ") {
				designProps["align"] = strings.TrimSpace(strings.TrimPrefix(line, "align "))
				continue
			}
			if strings.HasPrefix(line, "padding ") {
				designProps["padding"] = strings.TrimSpace(strings.TrimPrefix(line, "padding "))
				continue
			}
			if strings.HasPrefix(line, "margin ") {
				designProps["margin"] = strings.TrimSpace(strings.TrimPrefix(line, "margin "))
				continue
			}
			if strings.HasPrefix(line, "round corners ") {
				designProps["round corners"] = strings.TrimSpace(strings.TrimPrefix(line, "round corners "))
				continue
			}
			if strings.HasPrefix(line, "glow ") {
				designProps["glow"] = trimq(strings.TrimPrefix(line, "glow "))
				continue
			}
			if strings.HasPrefix(line, "width ") {
				designProps["width"] = strings.TrimSpace(strings.TrimPrefix(line, "width "))
				continue
			}
			if strings.HasPrefix(line, "height ") {
				designProps["height"] = strings.TrimSpace(strings.TrimPrefix(line, "height "))
				continue
			}

		case "behavior":
			if strings.HasPrefix(line, "when ") && strings.HasSuffix(line, "{") {
				rest := strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(line, "when "), "{"))
				rest = strings.TrimSpace(rest)
				if strings.HasSuffix(rest, " is clicked") {
					behaviorTarget = strings.TrimSpace(strings.TrimSuffix(rest, " is clicked"))
					behaviorEvent = "click"
				} else if strings.HasSuffix(rest, " is hovered") {
					behaviorTarget = strings.TrimSpace(strings.TrimSuffix(rest, " is hovered"))
					behaviorEvent = "mouseenter"
				} else {
					behaviorTarget = ""
					behaviorEvent = ""
				}
				continue
			}
			if strings.HasPrefix(line, "show message ") && behaviorTarget != "" {
				msg := trimq(strings.TrimPrefix(line, "show message "))
				js = append(js, fmt.Sprintf("document.querySelectorAll(\"[data-wf='%s']\").forEach(el=>el.addEventListener('%s',()=>alert(%q)));", htmlEscapeWF(behaviorTarget), behaviorEvent, msg))
				continue
			}
			if strings.HasPrefix(line, "open page ") && behaviorTarget != "" {
				pg := trimq(strings.TrimPrefix(line, "open page "))
				js = append(js, fmt.Sprintf("document.querySelectorAll(\"[data-wf='%s']\").forEach(el=>el.addEventListener('%s',()=>{ window.location.href=%q; }));", htmlEscapeWF(behaviorTarget), behaviorEvent, pg))
				continue
			}
			if strings.HasPrefix(line, "call ") && behaviorTarget != "" {
				// v0.1: no function engine yet; ignore safely
				continue
			}
		}
	}
	flushDesign()
	// close any unclosed page blocks
	for i := len(pageStack) - 1; i >= 0; i-- {
		if pageStack[i] == "section" {
			body = append(body, "</section>")
		} else {
			body = append(body, "</div>")
		}
	}

	return "<!doctype html><html><head><meta charset=\"utf-8\"><meta name=\"viewport\" content=\"width=device-width,initial-scale=1\"><title>" + htmlEscapeWF(title) + "</title><style>" + strings.Join(css, "\n") + "</style></head><body>" + strings.Join(body, "\n") + "<script>" + strings.Join(js, "\n") + "</script></body></html>"
}

func htmlEscapeWF(s string) string {
	r := strings.NewReplacer("&","&amp;","<","&lt;",">","&gt;","\"","&quot;","'","&#39;")
	return r.Replace(s)
}
