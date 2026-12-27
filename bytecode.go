package main

// Bytecode is the first incremental VM layer. Unsupported functions continue
// through the AST evaluator, so this optimization cannot change semantics.
type ByteOp uint8

const (
	byteEvalStore ByteOp = iota
	byteEval
	byteReturn
)

type ByteInstruction struct {
	Op    ByteOp
	Name  string
	Value Expr
}

type Bytecode struct {
	Ops []ByteInstruction
}

// compileBytecode handles straight-line functions. Control flow, destructuring,
// typed locals, and complex assignments remain on the AST path for now.
func compileBytecode(fn *FuncDef) *Bytecode {
	if len(fn.Consts) != 0 {
		return nil
	}
	code := &Bytecode{}
	for _, stmt := range fn.Body {
		switch s := stmt.(type) {
		case *LetStmt:
			if len(s.Names) != 1 || s.Type != "" {
				return nil
			}
			code.Ops = append(code.Ops, ByteInstruction{
				Op: byteEvalStore, Name: s.Names[0], Value: s.Value,
			})
		case *ExprStmt:
			code.Ops = append(code.Ops, ByteInstruction{Op: byteEval, Value: s.X})
		case *AssignStmt:
			target, ok := s.Target.(*Ident)
			if !ok {
				return nil
			}
			code.Ops = append(code.Ops, ByteInstruction{
				Op: byteEvalStore, Name: target.Name, Value: s.Value,
			})
		case *ReturnStmt:
			code.Ops = append(code.Ops, ByteInstruction{Op: byteReturn, Value: s.Value})
		default:
			return nil
		}
	}
	return code
}
