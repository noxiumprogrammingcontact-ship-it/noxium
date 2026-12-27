package main

import (
	"strconv"
	"strings"
)

// foldConstants evaluates literal-only expressions once, during program
// preparation. Calls, identifiers, interpolation, and other runtime work are
// deliberately left untouched.
func foldConstants(ex Expr) Expr {
	switch x := ex.(type) {
	case *UnaryExpr:
		x.X = foldConstants(x.X)
		if v, ok := constantValue(x.X); ok {
			switch x.Op {
			case "!":
				return &BoolLit{V: !truthy(v)}
			case "-":
				switch n := v.(type) {
				case int64:
					return &NumberLit{Text: strconv.FormatInt(-n, 10)}
				case float64:
					return &NumberLit{Text: strconv.FormatFloat(-n, 'g', -1, 64)}
				}
			}
		}
	case *BinaryExpr:
		x.L = foldConstants(x.L)
		x.R = foldConstants(x.R)
		if l, lok := constantValue(x.L); lok {
			if r, rok := constantValue(x.R); rok {
				if v, ok := foldBinary(x.Op, l, r); ok {
					return valueExpr(v)
				}
			}
		}
	}
	return ex
}

func constantValue(ex Expr) (Value, bool) {
	switch x := ex.(type) {
	case *StringLit:
		if strings.Contains(x.Text, "{") {
			return nil, false
		}
		return x.Text, true
	case *NumberLit:
		if strings.Contains(x.Text, ".") {
			f, err := strconv.ParseFloat(x.Text, 64)
			if err != nil {
				return nil, false
			}
			return f, true
		}
		var n int64
		var err error
		n, err = strconv.ParseInt(x.Text, 10, 64)
		if err != nil {
			return nil, false
		}
		return n, true
	case *BoolLit:
		return x.V, true
	case *NilLit:
		return nil, true
	}
	return nil, false
}

func foldBinary(op string, l, r Value) (Value, bool) {
	switch op {
	case "and":
		return truthy(l) && truthy(r), true
	case "or":
		return truthy(l) || truthy(r), true
	case "==":
		return equals(l, r), true
	case "!=":
		return !equals(l, r), true
	case "+":
		if ls, ok := l.(string); ok {
			return ls + sval(r), true
		}
		if rs, ok := r.(string); ok {
			return sval(l) + rs, true
		}
		if lf, ok := l.(float64); ok {
			return lf + toFloat(r), true
		}
		if rf, ok := r.(float64); ok {
			return toFloat(l) + rf, true
		}
		return toInt(l) + toInt(r), true
	case "-":
		return toInt(l) - toInt(r), true
	case "*":
		return toInt(l) * toInt(r), true
	case "/":
		if toInt(r) == 0 {
			return int64(0), true
		}
		return toInt(l) / toInt(r), true
	case "%":
		if toInt(r) == 0 {
			return int64(0), true
		}
		return toInt(l) % toInt(r), true
	case "<":
		return toFloat(l) < toFloat(r), true
	case "<=":
		return toFloat(l) <= toFloat(r), true
	case ">":
		return toFloat(l) > toFloat(r), true
	case ">=":
		return toFloat(l) >= toFloat(r), true
	}
	return nil, false
}

func valueExpr(v Value) Expr {
	switch x := v.(type) {
	case string:
		return &StringLit{Text: x}
	case bool:
		return &BoolLit{V: x}
	case int64:
		return &NumberLit{Text: strconv.FormatInt(x, 10)}
	case float64:
		return &NumberLit{Text: strconv.FormatFloat(x, 'g', -1, 64)}
	case nil:
		return &NilLit{}
	default:
		return nil
	}
}

func optimizeStatements(stmts []Stmt) {
	for _, stmt := range stmts {
		switch s := stmt.(type) {
		case *LetStmt:
			s.Value = foldConstants(s.Value)
		case *AssignStmt:
			s.Value = foldConstants(s.Value)
		case *ReturnStmt:
			if s.Value != nil {
				s.Value = foldConstants(s.Value)
			}
		case *ExprStmt:
			s.X = foldConstants(s.X)
		case *IfStmt:
			s.Cond = foldConstants(s.Cond)
			optimizeStatements(s.Then)
			optimizeStatements(s.Else)
		case *WhileStmt:
			s.Cond = foldConstants(s.Cond)
			optimizeStatements(s.Body)
		case *ForInStmt:
			s.Iter = foldConstants(s.Iter)
			optimizeStatements(s.Body)
		case *ThrowStmt:
			s.Value = foldConstants(s.Value)
		case *TryStmt:
			optimizeStatements(s.Body)
			optimizeStatements(s.Handler)
		}
	}
}

func prepareInline(fn *FuncDef) {
	if len(fn.Params) != 0 || len(fn.Consts) != 0 || len(fn.Body) != 1 {
		return
	}
	ret, ok := fn.Body[0].(*ReturnStmt)
	if !ok || ret.Value == nil {
		return
	}
	if _, ok := constantValue(ret.Value); ok {
		fn.Inline = ret.Value
	}
}
