package main

import "fmt"

func validateNativeProgram(program *Program) error {
	if len(program.Structs) > 0 {
		return fmt.Errorf("native build: structs are not lowered yet; use `noxium run`")
	}
	if len(program.Imports) > 0 {
		for _, path := range program.Imports {
			if len(path) > 0 && path[0] != 'c' && path[0] != 'C' {
				return fmt.Errorf("native build: file imports are not lowered yet; use `noxium run`")
			}
		}
	}
	for _, fn := range program.Funcs {
		if err := validateNativeStatements(fn.Body); err != nil {
			return fmt.Errorf("native build: function %s: %w", fn.Name, err)
		}
	}
	return nil
}

func validateNativeStatements(statements []Stmt) error {
	for _, statement := range statements {
		switch s := statement.(type) {
		case *LetStmt:
			if len(s.Names) != 1 {
				return fmt.Errorf("destructuring is not lowered yet")
			}
			if err := validateNativeExpr(s.Value); err != nil {
				return err
			}
		case *AssignStmt:
			if _, ok := s.Target.(*Ident); !ok {
				return fmt.Errorf("member/index assignment is not lowered yet")
			}
			if err := validateNativeExpr(s.Value); err != nil {
				return err
			}
		case *ReturnStmt:
			if s.Value != nil {
				if err := validateNativeExpr(s.Value); err != nil {
					return err
				}
			}
		case *IfStmt:
			if err := validateNativeExpr(s.Cond); err != nil {
				return err
			}
			if err := validateNativeStatements(s.Then); err != nil {
				return err
			}
			if err := validateNativeStatements(s.Else); err != nil {
				return err
			}
		case *WhileStmt:
			if err := validateNativeExpr(s.Cond); err != nil {
				return err
			}
			if err := validateNativeStatements(s.Body); err != nil {
				return err
			}
		case *ForInStmt:
			call, ok := s.Iter.(*CallExpr)
			if !ok {
				return fmt.Errorf("dynamic for-in is not lowered yet")
			}
			id, ok := call.Callee.(*Ident)
			if !ok || (id.Name != "range_numbers" && id.Name != "range_from_to") {
				return fmt.Errorf("only range for-loops are native")
			}
			if err := validateNativeExpr(s.Iter); err != nil {
				return err
			}
			if err := validateNativeStatements(s.Body); err != nil {
				return err
			}
		case *ThrowStmt:
			if err := validateNativeExpr(s.Value); err != nil {
				return err
			}
		case *TryStmt:
			if err := validateNativeStatements(s.Body); err != nil {
				return err
			}
			if err := validateNativeStatements(s.Handler); err != nil {
				return err
			}
		case *ExprStmt:
			if err := validateNativeExpr(s.X); err != nil {
				return err
			}
		}
	}
	return nil
}

func validateNativeExpr(expression Expr) error {
	switch x := expression.(type) {
	case *ListLit:
		for _, item := range x.Elems {
			if err := validateNativeExpr(item); err != nil {
				return err
			}
		}
	case *MapLit:
		for i, key := range x.Keys {
			if err := validateNativeExpr(key); err != nil {
				return err
			}
			if err := validateNativeExpr(x.Vals[i]); err != nil {
				return err
			}
		}
	case *StructLit:
		return fmt.Errorf("struct values are not lowered yet")
	case *MemberExpr:
		return fmt.Errorf("member access is not lowered yet")
	case *SliceExpr:
		return fmt.Errorf("slicing is not lowered yet")
	case *IndexExpr:
		if err := validateNativeExpr(x.X); err != nil {
			return err
		}
		return validateNativeExpr(x.Index)
	case *BinaryExpr:
		if err := validateNativeExpr(x.L); err != nil {
			return err
		}
		return validateNativeExpr(x.R)
	case *UnaryExpr:
		return validateNativeExpr(x.X)
	case *CallExpr:
		if mem, ok := x.Callee.(*MemberExpr); ok {
			if obj, ok := mem.X.(*Ident); ok && (obj.Name == "io" || obj.Name == "c_io" || obj.Name == "standard_io") {
				if mem.Name == "print" || mem.Name == "println" || mem.Name == "show_line" {
					for _, arg := range x.Args {
						if err := validateNativeExpr(arg); err != nil {
							return err
						}
					}
					return nil
				}
			}
			return fmt.Errorf("module/member calls are not lowered yet")
		}
		if err := validateNativeExpr(x.Callee); err != nil {
			return err
		}
		for _, arg := range x.Args {
			if err := validateNativeExpr(arg); err != nil {
				return err
			}
		}
	}
	return nil
}
