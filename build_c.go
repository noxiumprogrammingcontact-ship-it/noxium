package main

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
)

var nativeTryID int

func buildC(prog *Program, outPath string) error {
	if err := validateNativeProgram(prog); err != nil {
		return err
	}
	nativeTryID = 0
	var b strings.Builder
	b.WriteString("#include <stdio.h>\n#include <stdint.h>\n#include <stdlib.h>\n#include <math.h>\n#include <string.h>\n#include <stdarg.h>\n#include <unistd.h>\n\n")
	b.WriteString(nativeRuntimeC)
	b.WriteString("\n")
	// forward decls
	for _, fn := range prog.Funcs {
		if fn.Name == "main" {
			continue
		}
		b.WriteString(cFuncSig(fn) + ";\n")
	}
	b.WriteString("\n")
	for _, fn := range prog.Funcs {
		if fn.Name == "main" {
			continue
		}
		emitCFunc(&b, fn)
	}
	// main
	var mainFn *FuncDef
	for _, fn := range prog.Funcs {
		if fn.Name == "main" {
			mainFn = fn
			break
		}
	}
	b.WriteString("int main(void){\n")
	if mainFn != nil {
		for _, st := range mainFn.Body {
			emitCStmt(&b, st, "  ")
		}
	} else if prog.RunCall != nil {
		b.WriteString("  /* run */\n")
	}
	b.WriteString("  return 0;\n}\n")

	tmpFile, err := os.CreateTemp("", "noxium-build-*.c")
	if err != nil {
		return err
	}
	cPath := tmpFile.Name()
	if _, err := tmpFile.WriteString(b.String()); err != nil {
		_ = tmpFile.Close()
		_ = os.Remove(cPath)
		return err
	}
	if err := tmpFile.Close(); err != nil {
		_ = os.Remove(cPath)
		return err
	}
	defer os.Remove(cPath)

	if emit := os.Getenv("NOXIUM_EMIT_C"); emit != "" {
		if err := os.WriteFile(emit, []byte(b.String()), 0644); err != nil { return err }
		fmt.Println("emitted C:", emit)
	}
	// Native builds are the performance path. These flags let the C compiler
	// use the current CPU's vector instructions and perform link-time
	// optimization, while NOXIUM_PORTABLE=1 keeps a portable fallback.
	args := []string{"-O3", "-pipe", "-flto", "-funroll-loops", "-fomit-frame-pointer",
		"-fno-semantic-interposition", "-ffunction-sections", "-fdata-sections"}
	if os.Getenv("NOXIUM_PORTABLE") != "1" {
		args = append(args, "-march=native")
	}
	args = append(args, "-Wl,--gc-sections", "-s", "-o", outPath, cPath, "-lm")
	cmd := exec.Command("cc", args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("cc failed: %w", err)
	}
	return nil
}

func cType(t string) string {
	switch strings.TrimSpace(t) {
	case "int", "integer", "whole":
		return "long long"
	case "float", "decimal", "number", "num":
		return "double"
	case "bool", "boolean":
		return "int"
	case "string", "str", "text":
		return "const char*"
	default:
		return "long long"
	}
}

func cFuncSig(fn *FuncDef) string {
	ret := "void"
	if fn.Ret != "" {
		ret = cType(fn.Ret)
	}
	params := []string{}
	for _, p := range fn.Params {
		typ := cType(p.Type)
		if p.Type == "" {
			typ = "long long"
		}
		params = append(params, typ+" "+p.Name)
	}
	if len(params) == 0 {
		params = append(params, "void")
	}
	return ret + " " + fn.Name + "(" + strings.Join(params, ", ") + ")"
}

func emitCFunc(b *strings.Builder, fn *FuncDef) {
	b.WriteString(cFuncSig(fn) + "{\n")
	for _, st := range fn.Body {
		emitCStmt(b, st, "  ")
	}
	b.WriteString("}\n\n")
}

func emitCStmt(b *strings.Builder, st Stmt, ind string) {
	switch s := st.(type) {
	case *LetStmt:
		name := ""
		if len(s.Names) > 0 {
			name = s.Names[0]
		}
		// simple inference
		typ := "long long"
		if isFloatExpr(s.Value) {
			typ = "double"
		}
		if isStringExpr(s.Value) {
			typ = "const char*"
		}
		if isCollectionExpr(s.Value) {
			typ = "NoxValue"
		}
		b.WriteString(ind + typ + " " + name + " = " + cExpr(s.Value) + ";\n")
	case *AssignStmt:
		if id, ok := s.Target.(*Ident); ok {
			b.WriteString(ind + id.Name + " = " + cExpr(s.Value) + ";\n")
		}
	case *ReturnStmt:
		if s.Value == nil {
			b.WriteString(ind + "return;\n")
		} else {
			b.WriteString(ind + "return " + cExpr(s.Value) + ";\n")
		}
	case *IfStmt:
		b.WriteString(ind + "if (" + cExpr(s.Cond) + ") {\n")
		for _, x := range s.Then {
			emitCStmt(b, x, ind+"  ")
		}
		if len(s.Else) > 0 {
			b.WriteString(ind + "} else {\n")
			for _, x := range s.Else {
				emitCStmt(b, x, ind+"  ")
			}
		}
		b.WriteString(ind + "}\n")
	case *WhileStmt:
		b.WriteString(ind + "while (" + cExpr(s.Cond) + ") {\n")
		for _, x := range s.Body {
			emitCStmt(b, x, ind+"  ")
		}
		b.WriteString(ind + "}\n")
	case *ForInStmt:
		// support range_from_to(start,end) and range_numbers(end)
		if call, ok := s.Iter.(*CallExpr); ok {
			if id, ok2 := call.Callee.(*Ident); ok2 && (id.Name == "range_from_to" || id.Name == "range_numbers") {
				start := "0"
				end := "0"
				if id.Name == "range_numbers" && len(call.Args) == 1 {
					end = cExpr(call.Args[0])
				}
				if id.Name == "range_from_to" && len(call.Args) == 2 {
					start = cExpr(call.Args[0])
					end = cExpr(call.Args[1])
				}
				b.WriteString(ind + "for (long long " + s.Name + " = " + start + "; " + s.Name + " < " + end + "; " + s.Name + "++) {\n")
				for _, x := range s.Body {
					emitCStmt(b, x, ind+"  ")
				}
				b.WriteString(ind + "}\n")
				return
			}
		}
		b.WriteString(ind + "/* for-in not supported in C build */\n")
	case *BreakStmt:
		b.WriteString(ind + "break;\n")
	case *ContinueStmt:
		b.WriteString(ind + "continue;\n")
	case *ThrowStmt:
		b.WriteString(ind + "nox_error_set(\"throw\", " + cExpr(s.Value) + ");\n")
	case *TryStmt:
		nativeTryID++
		tryID := nativeTryID
		catchLabel := fmt.Sprintf("nox_catch_%d", tryID)
		endLabel := fmt.Sprintf("nox_try_end_%d", tryID)
		b.WriteString(ind + "nox_error_clear();\n")
		b.WriteString(ind + "{\n")
		for _, x := range s.Body {
			emitCStmt(b, x, ind+"  ")
			b.WriteString(ind + "  if (nox_error_state.active) goto " + catchLabel + ";\n")
		}
		b.WriteString(ind + "}\n")
		b.WriteString(ind + "goto " + endLabel + ";\n")
		b.WriteString(ind + catchLabel + ":\n")
		b.WriteString(ind + "if (nox_error_state.active")
		if s.CatchType != "" && s.CatchType != "any" && s.CatchType != "error" {
			catchType := s.CatchType
			if catchType == "type" || catchType == "type_error" {
				catchType = "conversion"
			}
			b.WriteString(" && strcmp(nox_error_state.kind, " + fmt.Sprintf("%q", catchType) + ") == 0")
		}
		b.WriteString(") {\n")
		for _, x := range s.Handler {
			emitCStmt(b, x, ind+"  ")
		}
		b.WriteString(ind + "  nox_error_clear();\n")
		b.WriteString(ind + "}\n")
		b.WriteString(ind + endLabel + ":\n")
		b.WriteString(ind + "nox_error_clear();\n")
	case *ExprStmt:
		b.WriteString(ind + cExpr(s.X) + ";\n")
	}
}

func isFloatExpr(e Expr) bool {
	switch x := e.(type) {
	case *NumberLit:
		return strings.Contains(x.Text, ".")
	case *BinaryExpr:
		return isFloatExpr(x.L) || isFloatExpr(x.R)
	case *CallExpr:
		if id, ok := x.Callee.(*Ident); ok {
			switch id.Name {
			case "to_number", "square_root_of", "power_of", "round_down",
				"round_up", "round_nearest", "sine_of", "cosine_of",
				"tangent_of", "natural_log_of", "log_base_10_of",
				"distance_between", "cosmos_distance", "limit_number",
				"cosmos_clamp":
				return true
			}
		}
	default:
		return false
	}
	return false
}
func isStringExpr(e Expr) bool {
	if _, ok := e.(*StringLit); ok {
		return true
	}
	if call, ok := e.(*CallExpr); ok {
		if id, ok := call.Callee.(*Ident); ok {
			switch id.Name {
			case "make_uppercase", "make_lowercase", "trim_text",
				"replace_text", "join_text", "to_text", "number_to_text":
				return true
			}
		}
	}
	return false
}

func isCollectionExpr(e Expr) bool {
	_, list := e.(*ListLit)
	_, object := e.(*MapLit)
	return list || object
}

func isBoolExpr(e Expr) bool {
	call, ok := e.(*CallExpr)
	if !ok {
		return false
	}
	id, ok := call.Callee.(*Ident)
	if !ok {
		return false
	}
	switch id.Name {
	case "is_letter", "is_digit", "is_space", "text_contains",
		"text_starts_with", "text_ends_with":
		return true
	default:
		return false
	}
}

func cExpr(e Expr) string {
	switch x := e.(type) {
	case *NumberLit:
		return x.Text
	case *StringLit:
		return fmt.Sprintf("%q", x.Text)
	case *BoolLit:
		if x.V {
			return "1"
		}
		return "0"
	case *NilLit:
		return "0"
	case *Ident:
		return x.Name
	case *BinaryExpr:
		op := x.Op
		if op == "and" {
			op = "&&"
		}
		if op == "or" {
			op = "||"
		}
		return "(" + cExpr(x.L) + " " + op + " " + cExpr(x.R) + ")"
	case *UnaryExpr:
		op := x.Op
		if op == "not" {
			op = "!"
		}
		return "(" + op + cExpr(x.X) + ")"
	case *ListLit:
		args := []string{}
		for _, element := range x.Elems {
			args = append(args, cValueExpr(element))
		}
		return "nox_list_from(" + fmt.Sprintf("%d", len(args)) +
			", " + strings.Join(args, ", ") + ")"
	case *MapLit:
		args := []string{}
		for i, key := range x.Keys {
			keyLit, ok := key.(*StringLit)
			if !ok {
				return "nox_map()"
			}
			args = append(args, fmt.Sprintf("%q", keyLit.Text), cValueExpr(x.Vals[i]))
		}
		return "nox_map_from(" + fmt.Sprintf("%d", len(x.Keys)) +
			", " + strings.Join(args, ", ") + ")"
	case *IndexExpr:
		if key, ok := x.Index.(*StringLit); ok {
			return "nox_map_get(" + cExpr(x.X) + ", " +
				fmt.Sprintf("%q", key.Text) + ")"
		}
		return "nox_list_get(" + cExpr(x.X) + ", (size_t)(" +
			cExpr(x.Index) + "))"
	case *CallExpr:
		if mem, ok := x.Callee.(*MemberExpr); ok {
			if obj, ok := mem.X.(*Ident); ok && (obj.Name == "io" || obj.Name == "c_io" || obj.Name == "standard_io") {
				if mem.Name == "print" || mem.Name == "println" || mem.Name == "show_line" {
					// lower as print call
					if len(x.Args) == 1 {
						if isStringExpr(x.Args[0]) {
							return "printf(\"%s\\n\", " + cExpr(x.Args[0]) + ")"
						}
						if isCollectionExpr(x.Args[0]) {
							return "printf(\"%lld\\n\", (long long)nox_length(" + cExpr(x.Args[0]) + "))"
						}
						if _, ok := x.Args[0].(*IndexExpr); ok {
							return "nox_print_value(" + cExpr(x.Args[0]) + ")"
						}
						if isBoolExpr(x.Args[0]) {
							return "printf(\"%s\\n\", (" + cExpr(x.Args[0]) + ") ? \"true\" : \"false\")"
						}
						if isFloatExpr(x.Args[0]) {
							return "printf(\"%g\\n\", (double)" + cExpr(x.Args[0]) + ")"
						}
						return "printf(\"%lld\\n\", (long long)" + cExpr(x.Args[0]) + ")"
					}
				}
			}
		}
		if id, ok := x.Callee.(*Ident); ok {
			if id.Name == "show_line" || id.Name == "println" || id.Name == "print" || id.Name == "io.print" {
				if len(x.Args) == 1 {
					if isStringExpr(x.Args[0]) {
						return "printf(\"%s\\n\", " + cExpr(x.Args[0]) + ")"
					}
					if isCollectionExpr(x.Args[0]) {
						return "printf(\"%lld\\n\", (long long)nox_length(" + cExpr(x.Args[0]) + "))"
					}
					if _, ok := x.Args[0].(*IndexExpr); ok {
						return "nox_print_value(" + cExpr(x.Args[0]) + ")"
					}
					if isBoolExpr(x.Args[0]) {
						return "printf(\"%s\\n\", (" + cExpr(x.Args[0]) + ") ? \"true\" : \"false\")"
					}
					if isFloatExpr(x.Args[0]) {
						return "printf(\"%g\\n\", (double)" + cExpr(x.Args[0]) + ")"
					}
					return "printf(\"%lld\\n\", (long long)" + cExpr(x.Args[0]) + ")"
				}
			}
			if id.Name == "show_text" && len(x.Args) == 1 {
				return "printf(\"%s\", " + cExpr(x.Args[0]) + ")"
			}
			if id.Name == "assert" && len(x.Args) >= 1 {
				cond := cExpr(x.Args[0])
				msg := "\"assertion failed\""
				if len(x.Args) > 1 { msg = cExpr(x.Args[1]) }
				return "(( " + cond + " ) ? 0 : (fprintf(stderr, \"%s\\n\", " + msg + "), exit(1), 0))"
			}
			if id.Name == "sleep_for_milliseconds" && len(x.Args) == 1 {
				return "usleep((useconds_t)((long long)(" + cExpr(x.Args[0]) + ") * 1000))"
			}
			textCalls := map[string]string{
				"length_of_text":   "nox_text_length",
				"text_contains":    "nox_text_contains",
				"text_starts_with": "nox_text_starts",
				"text_ends_with":   "nox_text_ends",
				"make_uppercase":   "nox_text_upper",
				"make_lowercase":   "nox_text_lower",
				"trim_text":        "nox_text_trim",
				"is_letter":        "nox_is_letter",
				"is_digit":         "nox_is_digit",
				"is_space":         "nox_is_space",
			}
			if nativeName, ok := textCalls[id.Name]; ok {
				args := []string{}
				for _, arg := range x.Args {
					args = append(args, cExpr(arg))
				}
				return nativeName + "(" + strings.Join(args, ", ") + ")"
			}
			if (id.Name == "length_of" || id.Name == "len" || id.Name == "size" || id.Name == "count") && len(x.Args) == 1 {
				return "nox_length(" + cExpr(x.Args[0]) + ")"
			}
			if (id.Name == "append_to_list" || id.Name == "push" || id.Name == "add_to_list") && len(x.Args) == 2 {
				return "nox_list_push(" + cExpr(x.Args[0]) + ", " + cValueExpr(x.Args[1]) + ")"
			}
			if id.Name == "to_text" || id.Name == "str" || id.Name == "number_to_text" {
				if len(x.Args) == 1 { return "nox_to_text(" + cValueExpr(x.Args[0]) + ")" }
			}
			if (id.Name == "to_whole_number" || id.Name == "int") && len(x.Args) == 1 {
				if isStringExpr(x.Args[0]) { return "atoll(" + cExpr(x.Args[0]) + ")" }
				return "(long long)(" + cExpr(x.Args[0]) + ")"
			}
			if (id.Name == "to_number" || id.Name == "float") && len(x.Args) == 1 {
				if isStringExpr(x.Args[0]) { return "atof(" + cExpr(x.Args[0]) + ")" }
				return "(double)(" + cExpr(x.Args[0]) + ")"
			}
			utilityCalls := map[string]string{
				"quantum_workers":  "nox_workers",
				"distance_between": "nox_distance",
				"cosmos_distance":  "nox_distance",
				"limit_number":     "nox_clamp",
				"cosmos_clamp":     "nox_clamp",
			}
			if nativeName, ok := utilityCalls[id.Name]; ok {
				args := []string{}
				for _, arg := range x.Args {
					args = append(args, "(double)("+cExpr(arg)+")")
				}
				return nativeName + "(" + strings.Join(args, ", ") + ")"
			}
			if id.Name == "to_whole_number" && len(x.Args) == 1 {
				if text, ok := x.Args[0].(*StringLit); ok {
					return "nox_change_int(" + cExpr(text) + ")"
				}
				return "(long long)(" + cExpr(x.Args[0]) + ")"
			}
			if id.Name == "to_number" && len(x.Args) == 1 {
				if text, ok := x.Args[0].(*StringLit); ok {
					return "nox_change_float(" + cExpr(text) + ")"
				}
				return "(double)(" + cExpr(x.Args[0]) + ")"
			}
			if (id.Name == "append_to_list" || id.Name == "add_to_list" ||
				id.Name == "push_to_list") && len(x.Args) == 2 {
				return "(nox_list_push(" + cExpr(x.Args[0]) + ", " +
					cValueExpr(x.Args[1]) + "), 0)"
			}
			if id.Name == "to_text" && len(x.Args) == 1 {
				return cExpr(x.Args[0])
			}
			mathCalls := map[string]string{
				"square_root_of": "nox_math_root",
				"power_of":       "nox_math_power",
				"absolute_value": "nox_math_abs",
				"round_down":     "nox_math_floor",
				"round_up":       "nox_math_ceil",
				"round_nearest":  "nox_math_round",
				"remainder_of":   "nox_math_rem",
				"sine_of":        "nox_math_sin",
				"cosine_of":      "nox_math_cos",
				"tangent_of":     "nox_math_tan",
				"natural_log_of": "nox_math_log",
				"log_base_10_of": "nox_math_log10",
				"smallest_of":    "nox_math_min",
				"largest_of":     "nox_math_max",
			}
			if nativeName, ok := mathCalls[id.Name]; ok {
				args := []string{}
				for _, arg := range x.Args {
					args = append(args, "(double)("+cExpr(arg)+")")
				}
				return nativeName + "(" + strings.Join(args, ", ") + ")"
			}
			if id.Name == "change_to" && len(x.Args) == 2 {
				if target, ok := x.Args[1].(*StringLit); ok {
					switch strings.ToLower(target.Text) {
					case "int", "integer", "whole":
						return "nox_change_int(" + cExpr(x.Args[0]) + ")"
					case "float", "number", "decimal":
						return "nox_change_float(" + cExpr(x.Args[0]) + ")"
					case "bool", "boolean":
						return "nox_change_bool(" + cExpr(x.Args[0]) + ")"
					}
				}
			}
			args := []string{}
			for _, a := range x.Args {
				args = append(args, cExpr(a))
			}
			return id.Name + "(" + strings.Join(args, ", ") + ")"
		}
		return "0"
	case *MemberExpr:
		return cExpr(x.X) + "/*." + x.Name + "*/"
	default:
		return "0"
	}
}

func cValueExpr(e Expr) string {
	switch x := e.(type) {
	case *StringLit:
		return "nox_text(" + cExpr(x) + ")"
	case *NumberLit:
		if strings.Contains(x.Text, ".") {
			return "nox_float(" + x.Text + ")"
		}
		return "nox_int(" + x.Text + ")"
	case *BoolLit:
		if x.V {
			return "nox_bool(1)"
		}
		return "nox_bool(0)"
	case *NilLit:
		return "nox_nil()"
	default:
		return "nox_int(" + cExpr(e) + ")"
	}
}
