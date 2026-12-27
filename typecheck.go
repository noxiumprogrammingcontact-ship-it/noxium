package main

import (
	"fmt"
	"strings"
)

func TypeCheck(prog *Program) error {
	funcs := map[string]*FuncDef{}
	for _, fn := range prog.Funcs {
		funcs[fn.Name] = fn
	}
	for _, fn := range prog.Funcs {
		env := map[string]string{}
		for _, p := range fn.Params { if p.Type != "" { env[p.Name] = normalizeTypeName(p.Type) } }
		for _, c := range fn.Consts { if c.Type != "" { env[c.Name] = normalizeTypeName(c.Type) } }
		if err := typeCheckBlock(fn.Body, env, funcs, fn.Ret); err != nil { return err }
	}
	return nil
}

func typeCheckBlock(stmts []Stmt, env map[string]string, funcs map[string]*FuncDef, ret string) error {
	for _, st := range stmts {
		switch s := st.(type) {
		case *LetStmt:
			if len(s.Names) == 1 && s.Type != "" {
				t := normalizeTypeName(s.Type)
				env[s.Names[0]] = t
				if lt := literalType(s.Value); lt != "" && !typeCompatible(t, lt) {
					return fmt.Errorf("type error for %s: expected %s, got %s", s.Names[0], t, lt)
				}
			}
		case *AssignStmt:
			if id, ok := s.Target.(*Ident); ok {
				if t, ok := env[id.Name]; ok && t != "" {
					if lt := literalType(s.Value); lt != "" && !typeCompatible(t, lt) {
						return fmt.Errorf("type error for %s: expected %s, got %s", id.Name, t, lt)
					}
				}
			}
		case *ReturnStmt:
			if ret != "" {
				if lt := literalType(s.Value); lt != "" && !typeCompatible(normalizeTypeName(ret), lt) {
					return fmt.Errorf("return type error: expected %s, got %s", normalizeTypeName(ret), lt)
				}
			}
		case *IfStmt:
			if err := typeCheckBlock(s.Then, copyTypeEnv(env), funcs, ret); err != nil { return err }
			if err := typeCheckBlock(s.Else, copyTypeEnv(env), funcs, ret); err != nil { return err }
		case *WhileStmt:
			if err := typeCheckBlock(s.Body, copyTypeEnv(env), funcs, ret); err != nil { return err }
		case *ForInStmt:
			if err := typeCheckBlock(s.Body, copyTypeEnv(env), funcs, ret); err != nil { return err }
		case *TryStmt:
			if err := typeCheckBlock(s.Body, copyTypeEnv(env), funcs, ret); err != nil { return err }
			if err := typeCheckBlock(s.Handler, copyTypeEnv(env), funcs, ret); err != nil { return err }
		case *ExprStmt:
			if call, ok := s.X.(*CallExpr); ok {
				if err := typeCheckCall(call, funcs); err != nil { return err }
			}
		}
	}
	return nil
}

func typeCheckCall(call *CallExpr, funcs map[string]*FuncDef) error {
	id, ok := call.Callee.(*Ident)
	if !ok { return nil }
	fn, ok := funcs[id.Name]
	if !ok { return nil }
	if !fn.NoParams && len(call.Args) != len(fn.Params) && len(fn.Params) > 0 {
		// allow fewer? no - be strict for obvious mismatch when all required
		if len(call.Args) > len(fn.Params) {
			return fmt.Errorf("type/call error: %s expects %d args, got %d", id.Name, len(fn.Params), len(call.Args))
		}
	}
	for i, arg := range call.Args {
		if i >= len(fn.Params) { break }
		pt := normalizeTypeName(fn.Params[i].Type)
		if pt == "" || pt == "any" { continue }
		if lt := literalType(arg); lt != "" && !typeCompatible(pt, lt) {
			return fmt.Errorf("type error for %s arg %s: expected %s, got %s", id.Name, fn.Params[i].Name, pt, lt)
		}
	}
	return nil
}

func literalType(e Expr) string {
	switch v := e.(type) {
	case *StringLit: _ = v; return "string"
	case *NumberLit:
		if strings.Contains(v.Text, ".") { return "float" }
		return "int"
	case *BoolLit: return "bool"
	case *NilLit: return "nil"
	case *ListLit: return "list"
	case *MapLit: return "map"
	}
	return ""
}

func typeCompatible(expected, got string) bool {
	expected = normalizeTypeName(expected)
	got = normalizeTypeName(got)
	if expected == "" || expected == "any" || got == "" { return true }
	if expected == got { return true }
	if expected == "number" && (got == "int" || got == "float") { return true }
	if expected == "float" && got == "int" { return true } // allow int where float expected
	return false
}

func copyTypeEnv(in map[string]string) map[string]string { out := map[string]string{}; for k,v := range in { out[k]=v }; return out }
