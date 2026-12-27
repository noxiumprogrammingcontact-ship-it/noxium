package main

import (
	"fmt"
	"strings"
)

type Node interface{ node() }
type Expr interface {
	Node
	expr()
}
type Stmt interface {
	Node
	stmt()
}

type Program struct {
	Owner   string
	Imports []string
	Assets  []string
	Structs []*StructDef
	Funcs   []*FuncDef
	RunCall *CallExpr
}
type StructDef struct {
	Name   string
	Fields []FieldDef
}
type FieldDef struct{ Name, Type string }
type FuncDef struct {
	Name   string
	Params []Param
	Consts []Param
	Ret    string
	Body   []Stmt

	// These are parser facts, so the evaluator does not repeatedly discover
	// whether a function needs argument or return-contract work.
	NoParams bool
	NoReturn bool
	Bytecode *Bytecode
	Inline   Expr
	// LocalNames is prepared once so calls can allocate only the local scope
	// they need instead of rediscovering locals at runtime.
	LocalNames []string
}
type Param struct{ Name, Type string }

type BlockStmt struct{ Body []Stmt }

func (*BlockStmt) node() {}
func (*BlockStmt) stmt() {}

type LetStmt struct {
	Names []string
	Type  string
	Value Expr
}

func (*LetStmt) node() {}
func (*LetStmt) stmt() {}

type AssignStmt struct {
	Target Expr
	Value  Expr
}

func (*AssignStmt) node() {}
func (*AssignStmt) stmt() {}

type ReturnStmt struct{ Value Expr }

func (*ReturnStmt) node() {}
func (*ReturnStmt) stmt() {}

type IfStmt struct {
	Cond Expr
	Then []Stmt
	Else []Stmt
}

func (*IfStmt) node() {}
func (*IfStmt) stmt() {}

type ForInStmt struct {
	Name  string
	Name2 string
	Iter  Expr
	Body  []Stmt
}

func (*ForInStmt) node() {}
func (*ForInStmt) stmt() {}

type WhileStmt struct {
	Cond Expr
	Body []Stmt
}

func (*WhileStmt) node() {}
func (*WhileStmt) stmt() {}

type BreakStmt struct{}

func (*BreakStmt) node() {}
func (*BreakStmt) stmt() {}

type ContinueStmt struct{}

func (*ContinueStmt) node() {}
func (*ContinueStmt) stmt() {}

type ExprStmt struct{ X Expr }

func (*ExprStmt) node() {}
func (*ExprStmt) stmt() {}

type TryStmt struct {
	Body      []Stmt
	Name      string
	Handler   []Stmt
	CatchType string
}

func (*TryStmt) node() {}
func (*TryStmt) stmt() {}

type ThrowStmt struct{ Value Expr }

func (*ThrowStmt) node() {}
func (*ThrowStmt) stmt() {}

type Ident struct{ Name string }

func (*Ident) node() {}
func (*Ident) expr() {}

type NumberLit struct{ Text string }

func (*NumberLit) node() {}
func (*NumberLit) expr() {}

type StringLit struct{ Text string }

func (*StringLit) node() {}
func (*StringLit) expr() {}

type BoolLit struct{ V bool }

func (*BoolLit) node() {}
func (*BoolLit) expr() {}

type NilLit struct{}

func (*NilLit) node() {}
func (*NilLit) expr() {}

type ListLit struct{ Elems []Expr }

func (*ListLit) node() {}
func (*ListLit) expr() {}

type MapLit struct {
	Keys []Expr
	Vals []Expr
}

func (*MapLit) node() {}
func (*MapLit) expr() {}

type StructLit struct {
	Name   string
	Fields []StructLitField
}
type StructLitField struct {
	Name  string
	Value Expr
}

func (*StructLit) node() {}
func (*StructLit) expr() {}

type CallExpr struct {
	Callee     Expr
	Args       []Expr
	Cached     Value
	CacheReady bool
}

func (*CallExpr) node() {}
func (*CallExpr) expr() {}

type MemberExpr struct {
	X    Expr
	Name string
}

func (*MemberExpr) node() {}
func (*MemberExpr) expr() {}

type IndexExpr struct{ X, Index Expr }

func (*IndexExpr) node() {}
func (*IndexExpr) expr() {}

type SliceExpr struct{ X, Start, End Expr }

func (*SliceExpr) node() {}
func (*SliceExpr) expr() {}

type BinaryExpr struct {
	Op   string
	L, R Expr
}

func (*BinaryExpr) node() {}
func (*BinaryExpr) expr() {}

type UnaryExpr struct {
	Op string
	X  Expr
}

func (*UnaryExpr) node() {}
func (*UnaryExpr) expr() {}

type Parser struct {
	toks []Token
	pos  int
	file string
}

func Parse(src, file string) (*Program, error) {
	p := &Parser{toks: lex(src), file: file}
	return p.parseProgram()
}
func (p *Parser) cur() Token {
	if p.pos >= len(p.toks) {
		return Token{Kind: TokEOF}
	}
	return p.toks[p.pos]
}
func (p *Parser) peekKind(n int) TokKind {
	i := p.pos + n
	if i >= len(p.toks) {
		return TokEOF
	}
	return p.toks[i].Kind
}
func (p *Parser) eat(k TokKind) bool {
	if p.cur().Kind == k {
		p.pos++
		return true
	}
	return false
}
func (p *Parser) eatNewlines() {
	for p.cur().Kind == TokNewline || p.cur().Kind == TokSemi {
		p.pos++
	}
}
func (p *Parser) expect(k TokKind, msg string) (Token, error) {
	t := p.cur()
	if t.Kind != k {
		return t, fmt.Errorf("%s:%d:%d: expected %s, got %q", p.file, t.Line, t.Col, msg, t.Text)
	}
	p.pos++
	return t, nil
}
func (p *Parser) isIdent(s string) bool { t := p.cur(); return t.Kind == TokIdent && t.Text == s }
func (p *Parser) eatIdent(s string) bool {
	if p.isIdent(s) {
		p.pos++
		return true
	}
	return false
}
func (p *Parser) looksLikeStructLit() bool {
	// current is '{', look for: { ident : ... }
	i := p.pos + 1
	for i < len(p.toks) && (p.toks[i].Kind == TokNewline || p.toks[i].Kind == TokSemi) {
		i++
	}
	if i >= len(p.toks) {
		return false
	}
	if p.toks[i].Kind == TokRBrace {
		return true
	} // empty Name{}
	if p.toks[i].Kind != TokIdent {
		return false
	}
	j := i + 1
	for j < len(p.toks) && (p.toks[j].Kind == TokNewline || p.toks[j].Kind == TokSemi) {
		j++
	}
	if j >= len(p.toks) {
		return false
	}
	return p.toks[j].Kind == TokColon
}

func (p *Parser) parseProgram() (*Program, error) {
	prog := &Program{}
	p.eatNewlines()
	if p.eatIdent("owner") {
		t, err := p.expect(TokIdent, "owner name")
		if err != nil {
			return nil, err
		}
		prog.Owner = t.Text
		p.eatNewlines()
	}
	for p.cur().Kind != TokEOF {
		p.eatNewlines()
		if p.cur().Kind == TokEOF {
			break
		}
		switch {
		case p.isIdent("import") || p.isIdent("use") || p.isIdent("bring"):
			p.pos++ // consume import/use/bring
			name := ""
			if p.cur().Kind == TokString {
				name = p.cur().Text
				p.pos++
			} else {
				t, err := p.expect(TokIdent, "import name")
				if err != nil {
					return nil, err
				}
				name = t.Text
				// allow "import c math" / "import standard io" / "import c all" style (english-like)
				for p.cur().Kind == TokIdent && !p.isIdent("import") && !p.isIdent("use") && !p.isIdent("bring") && !p.isIdent("struct") && !p.isIdent("function") && !p.isIdent("fnc") && !p.isIdent("fn") && !p.isIdent("f") && !p.isIdent("run") && !p.isIdent("owner") {
					name = name + " " + p.cur().Text
					p.pos++
				}
			}
			prog.Imports = append(prog.Imports, strings.TrimSpace(name))
			p.eatNewlines()
		case p.eatIdent("struct"):
			sd, err := p.parseStruct()
			if err != nil {
				return nil, err
			}
			prog.Structs = append(prog.Structs, sd)
		case p.eatIdent("function"):
			fn, err := p.parseFunc()
			if err != nil {
				return nil, err
			}
			prog.Funcs = append(prog.Funcs, fn)
		case (p.isIdent("f") || p.isIdent("fn") || p.isIdent("fnc")) && p.peekKind(1) == TokString:
			p.pos++ // consume f/fn/fnc
			fn, err := p.parseFuncStyled()
			if err != nil {
				return nil, err
			}
			prog.Funcs = append(prog.Funcs, fn)
		case p.eatIdent("run"):
			// run main() or run main
			ex, err := p.parseExpr()
			if err != nil {
				return nil, err
			}
			if c, ok := ex.(*CallExpr); ok {
				prog.RunCall = c
			} else if id, ok := ex.(*Ident); ok {
				prog.RunCall = &CallExpr{Callee: id}
			}
			p.eatNewlines()
		default:
			// ASSET("file.zndata")
			if p.isIdent("ASSET") && p.peekKind(1) == TokLParen {
				p.pos++ // ASSET
				p.eat(TokLParen)
				if p.cur().Kind == TokString {
					prog.Assets = append(prog.Assets, p.cur().Text)
					p.pos++
				} else {
					t, err := p.expect(TokIdent, "asset name")
					if err != nil {
						return nil, err
					}
					prog.Assets = append(prog.Assets, t.Text)
				}
				_, _ = p.expect(TokRParen, ")")
				p.eatNewlines()
				continue
			}
			// allow top-level call like: main()
			if p.cur().Kind == TokIdent {
				ex, err := p.parseExpr()
				if err == nil {
					if c, ok := ex.(*CallExpr); ok {
						// don't treat ASSET-like as run; treat normal calls as run
						prog.RunCall = c
					}
					p.eatNewlines()
					continue
				}
			}
			p.pos++
		}
	}
	return prog, nil
}

func (p *Parser) parseStruct() (*StructDef, error) {
	name, err := p.expect(TokIdent, "struct name")
	if err != nil {
		return nil, err
	}
	sd := &StructDef{Name: name.Text}
	p.eatNewlines()
	if _, err := p.expect(TokLBrace, "{"); err != nil {
		return nil, err
	}
	p.eatNewlines()
	for p.cur().Kind != TokRBrace && p.cur().Kind != TokEOF {
		fname, err := p.expect(TokIdent, "field name")
		if err != nil {
			return nil, err
		}
		var typ string
		if p.eat(TokColon) {
			t, err := p.expect(TokIdent, "field type")
			if err != nil {
				return nil, err
			}
			typ = t.Text
		}
		sd.Fields = append(sd.Fields, FieldDef{Name: fname.Text, Type: typ})
		p.eatNewlines()
	}
	if _, err := p.expect(TokRBrace, "}"); err != nil {
		return nil, err
	}
	p.eatNewlines()
	return sd, nil
}

func (p *Parser) parseFunc() (*FuncDef, error) {
	name, err := p.expect(TokIdent, "function name")
	if err != nil {
		return nil, err
	}
	fn := &FuncDef{Name: name.Text}
	if _, err := p.expect(TokLParen, "("); err != nil {
		return nil, err
	}
	for p.cur().Kind != TokRParen && p.cur().Kind != TokEOF {
		pname, err := p.expect(TokIdent, "param name")
		if err != nil {
			return nil, err
		}
		var typ string
		if p.eat(TokColon) {
			t, err := p.expect(TokIdent, "param type")
			if err != nil {
				return nil, err
			}
			typ = t.Text
		}
		fn.Params = append(fn.Params, Param{Name: pname.Text, Type: typ})
		if !p.eat(TokComma) {
			break
		}
	}
	if _, err := p.expect(TokRParen, ")"); err != nil {
		return nil, err
	}
	if p.eat(TokArrow) {
		t, err := p.expect(TokIdent, "return type")
		if err != nil {
			return nil, err
		}
		fn.Ret = t.Text
	}
	// const/type declarations: const[name string]
	if p.isIdent("const") || p.isIdent("types") {
		p.pos++
		if p.eat(TokLBracket) {
			for p.cur().Kind != TokRBracket && p.cur().Kind != TokEOF {
				cname, err := p.expect(TokIdent, "const name")
				if err != nil {
					return nil, err
				}
				var ctyp string
				if p.eat(TokColon) {
					t, err := p.expect(TokIdent, "const type")
					if err != nil {
						return nil, err
					}
					ctyp = t.Text
				} else if p.cur().Kind == TokIdent && p.cur().Text != "return" && p.cur().Text != "returns" {
					ctyp = p.cur().Text
					p.pos++
				}
				fn.Consts = append(fn.Consts, Param{Name: cname.Text, Type: ctyp})
				if !p.eat(TokComma) {
					break
				}
				p.eatNewlines()
			}
			if _, err := p.expect(TokRBracket, "]"); err != nil {
				return nil, err
			}
		}
	}
	p.eatNewlines()
	if _, err := p.expect(TokLBrace, "{"); err != nil {
		return nil, err
	}
	p.eatNewlines()
	body, err := p.parseBlock()
	if err != nil {
		return nil, err
	}
	fn.Body = body
	if _, err := p.expect(TokRBrace, "}"); err != nil {
		return nil, err
	}
	fn.NoParams = len(fn.Params) == 0
	fn.NoReturn = fn.Ret == ""
	p.eatNewlines()
	return fn, nil
}

// Noxium english-style function:
//
//	f"build_something" paras(name, threat) return[string] { ... }
//	fnc"build_something" paras(name, threat) return[string, int] { ... }
func (p *Parser) parseFuncStyled() (*FuncDef, error) {
	nameTok, err := p.expect(TokString, "function name string")
	if err != nil {
		return nil, err
	}
	fn := &FuncDef{Name: nameTok.Text}

	// [NONE] is the compact declaration for paras() return[0]. Internally
	// inject an empty parameter list so the existing parser path and all
	// compatibility checks remain unchanged.
	if p.cur().Kind == TokLBracket &&
		p.peekKind(1) == TokIdent &&
		strings.EqualFold(p.toks[p.pos+1].Text, "none") &&
		p.peekKind(2) == TokRBracket {
		line, col := p.cur().Line, p.cur().Col
		p.pos += 3
		insert := []Token{
			{Kind: TokLParen, Text: "(", Line: line, Col: col},
			{Kind: TokRParen, Text: ")", Line: line, Col: col},
		}
		p.toks = append(p.toks[:p.pos], append(insert, p.toks[p.pos:]...)...)
		fn.NoParams = true
		fn.NoReturn = true
	}
	// A return declaration also implies an empty parameter list, so
	// `f"name" return[string] { ... }` is equivalent to
	// `f"name" paras() return[string] { ... }`.
	if p.cur().Kind == TokIdent &&
		(strings.EqualFold(p.cur().Text, "return") ||
			strings.EqualFold(p.cur().Text, "returns") ||
			strings.EqualFold(p.cur().Text, "gives")) {
		line, col := p.cur().Line, p.cur().Col
		insert := []Token{
			{Kind: TokLParen, Text: "(", Line: line, Col: col},
			{Kind: TokRParen, Text: ")", Line: line, Col: col},
		}
		p.toks = append(p.toks[:p.pos], append(insert, p.toks[p.pos:]...)...)
		fn.NoParams = true
	}

	// params: paras(...)
	if p.isIdent("paras") || p.isIdent("params") || p.isIdent("takes") {
		p.pos++
	}
	if _, err := p.expect(TokLParen, "("); err != nil {
		return nil, err
	}
	for p.cur().Kind != TokRParen && p.cur().Kind != TokEOF {
		pname, err := p.expect(TokIdent, "param name")
		if err != nil {
			return nil, err
		}
		var typ string
		if p.eat(TokColon) {
			t, err := p.expect(TokIdent, "param type")
			if err != nil {
				return nil, err
			}
			typ = t.Text
		}
		fn.Params = append(fn.Params, Param{Name: pname.Text, Type: typ})
		if !p.eat(TokComma) {
			break
		}
	}
	if _, err := p.expect(TokRParen, ")"); err != nil {
		return nil, err
	}

	// const/type declarations: const[name string, age int]
	if p.isIdent("const") || p.isIdent("types") {
		p.pos++
		if p.eat(TokLBracket) {
			for p.cur().Kind != TokRBracket && p.cur().Kind != TokEOF {
				cname, err := p.expect(TokIdent, "const name")
				if err != nil {
					return nil, err
				}
				var ctyp string
				if p.eat(TokColon) {
					t, err := p.expect(TokIdent, "const type")
					if err != nil {
						return nil, err
					}
					ctyp = t.Text
				} else if p.cur().Kind == TokIdent && p.cur().Text != "return" && p.cur().Text != "returns" && p.cur().Text != "gives" {
					// allow: const[name string] (space separated)
					ctyp = p.cur().Text
					p.pos++
				}
				fn.Consts = append(fn.Consts, Param{Name: cname.Text, Type: ctyp})
				if !p.eat(TokComma) {
					break
				}
				p.eatNewlines()
			}
			if _, err := p.expect(TokRBracket, "]"); err != nil {
				return nil, err
			}
		}
	}
	// return type(s): return[string] or return[string, int] or returns[...]
	if p.isIdent("return") || p.isIdent("returns") || p.isIdent("gives") {
		p.pos++
		if p.eat(TokLBracket) {
			types := []string{}
			for p.cur().Kind != TokRBracket && p.cur().Kind != TokEOF {
				if p.cur().Kind == TokNumber && p.cur().Text == "0" {
					// return[0] is the explicit short spelling for no return
					// contract. It keeps the declaration visually symmetric while
					// allowing the evaluator to skip return validation.
					p.pos++
				} else {
					t, err := p.expect(TokIdent, "return type")
					if err != nil {
						return nil, err
					}
					types = append(types, t.Text)
				}
				if !p.eat(TokComma) {
					break
				}
			}
			if _, err := p.expect(TokRBracket, "]"); err != nil {
				return nil, err
			}
			if len(types) > 0 {
				fn.Ret = strings.Join(types, ",")
			}
		} else if p.cur().Kind == TokIdent {
			// return string (no brackets)
			fn.Ret = p.cur().Text
			p.pos++
		}
	} else if p.eat(TokArrow) {
		t, err := p.expect(TokIdent, "return type")
		if err != nil {
			return nil, err
		}
		fn.Ret = t.Text
	}

	p.eatNewlines()
	if _, err := p.expect(TokLBrace, "{"); err != nil {
		return nil, err
	}
	p.eatNewlines()
	body, err := p.parseBlock()
	if err != nil {
		return nil, err
	}
	fn.Body = body
	if _, err := p.expect(TokRBrace, "}"); err != nil {
		return nil, err
	}
	fn.NoParams = len(fn.Params) == 0
	fn.NoReturn = fn.Ret == ""
	p.eatNewlines()
	return fn, nil
}

func (p *Parser) parseBlock() ([]Stmt, error) {
	var out []Stmt
	for p.cur().Kind != TokRBrace && p.cur().Kind != TokEOF {
		p.eatNewlines()
		if p.cur().Kind == TokRBrace || p.cur().Kind == TokEOF {
			break
		}
		st, err := p.parseStmt()
		if err != nil {
			return nil, err
		}
		if st != nil {
			out = append(out, st)
		}
		p.eatNewlines()
	}
	return out, nil
}

func (p *Parser) parseStmt() (Stmt, error) {
	if p.eatIdent("break") {
		return &BreakStmt{}, nil
	}
	if p.eatIdent("continue") {
		return &ContinueStmt{}, nil
	}
	if p.isIdent("throw") || p.isIdent("fail") {
		p.pos++
		v, err := p.parseExpr()
		if err != nil {
			return nil, err
		}
		return &ThrowStmt{Value: v}, nil
	}
	if p.isIdent("attempt") || p.isIdent("try") {
		p.pos++
		p.eatNewlines()
		if _, err := p.expect(TokLBrace, "{"); err != nil {
			return nil, err
		}
		p.eatNewlines()
		body, err := p.parseBlock()
		if err != nil {
			return nil, err
		}
		if _, err := p.expect(TokRBrace, "}"); err != nil {
			return nil, err
		}
		p.eatNewlines()
		name := "err"
		catchType := ""
		var handler []Stmt
		if p.eatIdent("handle") || p.eatIdent("catch") || p.eatIdent("rescue") {
			if p.cur().Kind == TokIdent && p.cur().Text != "{" {
				name = p.cur().Text
				p.pos++
			}
			if p.eatIdent("type") {
				if p.cur().Kind != TokIdent {
					return nil, fmt.Errorf("%s:%d:%d: expected exception type", p.file, p.cur().Line, p.cur().Col)
				}
				catchType = p.cur().Text
				p.pos++
			}
			p.eatNewlines()
			if _, err := p.expect(TokLBrace, "{"); err != nil {
				return nil, err
			}
			p.eatNewlines()
			handler, err = p.parseBlock()
			if err != nil {
				return nil, err
			}
			if _, err := p.expect(TokRBrace, "}"); err != nil {
				return nil, err
			}
		}
		return &TryStmt{Body: body, Name: name, Handler: handler, CatchType: catchType}, nil
	}
	if p.eatIdent("return") {
		if p.cur().Kind == TokNewline || p.cur().Kind == TokRBrace || p.cur().Kind == TokSemi {
			return &ReturnStmt{}, nil
		}
		v, err := p.parseExpr()
		if err != nil {
			return nil, err
		}
		if p.cur().Kind == TokComma {
			vals := []Expr{v}
			for p.eat(TokComma) {
				nv, err := p.parseExpr()
				if err != nil {
					return nil, err
				}
				vals = append(vals, nv)
			}
			return &ReturnStmt{Value: &ListLit{Elems: vals}}, nil
		}
		return &ReturnStmt{Value: v}, nil
	}
	if p.eatIdent("if") {
		cond, err := p.parseExpr()
		if err != nil {
			return nil, err
		}
		p.eatNewlines()
		if _, err := p.expect(TokLBrace, "{"); err != nil {
			return nil, err
		}
		p.eatNewlines()
		thenB, err := p.parseBlock()
		if err != nil {
			return nil, err
		}
		if _, err := p.expect(TokRBrace, "}"); err != nil {
			return nil, err
		}
		p.eatNewlines()
		var elseB []Stmt
		if p.eatIdent("elif") {
			nested, err := p.parseIfAfterCond()
			if err != nil {
				return nil, err
			}
			elseB = []Stmt{nested}
		} else if p.eatIdent("else") || p.eatIdent("otherwise") {
			p.eatNewlines()
			if p.eatIdent("if") || p.eatIdent("elif") {
				nested, err := p.parseIfAfterCond()
				if err != nil {
					return nil, err
				}
				elseB = []Stmt{nested}
			} else {
				if _, err := p.expect(TokLBrace, "{"); err != nil {
					return nil, err
				}
				p.eatNewlines()
				elseB, err = p.parseBlock()
				if err != nil {
					return nil, err
				}
				if _, err := p.expect(TokRBrace, "}"); err != nil {
					return nil, err
				}
			}
		}
		return &IfStmt{Cond: cond, Then: thenB, Else: elseB}, nil
	}
	if p.eatIdent("while") {
		cond, err := p.parseExpr()
		if err != nil {
			return nil, err
		}
		p.eatNewlines()
		if _, err := p.expect(TokLBrace, "{"); err != nil {
			return nil, err
		}
		p.eatNewlines()
		body, err := p.parseBlock()
		if err != nil {
			return nil, err
		}
		if _, err := p.expect(TokRBrace, "}"); err != nil {
			return nil, err
		}
		return &WhileStmt{Cond: cond, Body: body}, nil
	}
	if p.eatIdent("for") {
		// for name in expr { }  OR  for i, v in expr { }  OR for each name in expr { }
		if p.isIdent("each") {
			p.pos++
		}
		nameTok, err := p.expect(TokIdent, "loop variable")
		if err != nil {
			return nil, err
		}
		name2 := ""
		if p.eat(TokComma) {
			n2, err := p.expect(TokIdent, "second loop variable")
			if err != nil {
				return nil, err
			}
			name2 = n2.Text
		}
		inTok, err := p.expect(TokIdent, "in")
		if err != nil {
			return nil, err
		}
		if inTok.Text != "in" {
			return nil, fmt.Errorf("%s:%d:%d: expected 'in' in for loop", p.file, inTok.Line, inTok.Col)
		}
		iter, err := p.parseExpr()
		if err != nil {
			return nil, err
		}
		p.eatNewlines()
		if _, err := p.expect(TokLBrace, "{"); err != nil {
			return nil, err
		}
		p.eatNewlines()
		body, err := p.parseBlock()
		if err != nil {
			return nil, err
		}
		if _, err := p.expect(TokRBrace, "}"); err != nil {
			return nil, err
		}
		return &ForInStmt{Name: nameTok.Text, Name2: name2, Iter: iter, Body: body}, nil
	}
	// var/let/set declaration
	if p.isIdent("var") || p.isIdent("let") || p.isIdent("set") {
		p.pos++
		nameTok, err := p.expect(TokIdent, "variable name")
		if err != nil {
			return nil, err
		}
		names := []string{nameTok.Text}
		for p.eat(TokComma) {
			nt, err := p.expect(TokIdent, "variable name")
			if err != nil {
				return nil, err
			}
			names = append(names, nt.Text)
		}
		var typ string
		if len(names) == 1 {
			if p.eat(TokColon) || p.isIdent("as") {
				if p.isIdent("as") {
					p.pos++
				}
				if p.cur().Kind == TokIdent {
					typ = p.cur().Text
					p.pos++
				}
			}
		}
		// allow: var x = expr  |  set x to expr  |  var x := expr
		if p.isIdent("to") {
			p.pos++
		} else if p.cur().Kind == TokEq {
			p.pos++
		} else if p.cur().Kind == TokColonEq {
			p.pos++
		} else {
			// bare declaration: var x
			return &LetStmt{Names: names, Type: typ, Value: &NilLit{}}, nil
		}
		v, err := p.parseExpr()
		if err != nil {
			return nil, err
		}
		return &LetStmt{Names: names, Type: typ, Value: v}, nil
	}
	// expression or assignment / :=
	ex, err := p.parseExpr()
	if err != nil {
		return nil, err
	}
	if p.cur().Kind == TokColonEq {
		// name := value
		id, ok := ex.(*Ident)
		if !ok {
			return nil, fmt.Errorf("%s:%d:%d: := target must be identifier", p.file, p.cur().Line, p.cur().Col)
		}
		p.pos++
		v, err := p.parseExpr()
		if err != nil {
			return nil, err
		}
		return &LetStmt{Names: []string{id.Name}, Value: v}, nil
	}
	if p.cur().Kind == TokEq {
		p.pos++
		v, err := p.parseExpr()
		if err != nil {
			return nil, err
		}
		return &AssignStmt{Target: ex, Value: v}, nil
	}
	if p.cur().Kind == TokPlusEq || p.cur().Kind == TokMinusEq {
		op := "+"
		if p.cur().Kind == TokMinusEq {
			op = "-"
		}
		p.pos++
		v, err := p.parseExpr()
		if err != nil {
			return nil, err
		}
		return &AssignStmt{Target: ex, Value: &BinaryExpr{Op: op, L: ex, R: v}}, nil
	}
	return &ExprStmt{X: ex}, nil
}

func (p *Parser) parseIfAfterCond() (*IfStmt, error) {
	cond, err := p.parseExpr()
	if err != nil {
		return nil, err
	}
	p.eatNewlines()
	if _, err := p.expect(TokLBrace, "{"); err != nil {
		return nil, err
	}
	p.eatNewlines()
	thenB, err := p.parseBlock()
	if err != nil {
		return nil, err
	}
	if _, err := p.expect(TokRBrace, "}"); err != nil {
		return nil, err
	}
	p.eatNewlines()
	var elseB []Stmt
	if p.eatIdent("elif") {
		nested, err := p.parseIfAfterCond()
		if err != nil {
			return nil, err
		}
		elseB = []Stmt{nested}
	} else if p.eatIdent("else") || p.eatIdent("otherwise") {
		p.eatNewlines()
		if p.eatIdent("if") || p.eatIdent("elif") {
			nested, err := p.parseIfAfterCond()
			if err != nil {
				return nil, err
			}
			elseB = []Stmt{nested}
		} else {
			if _, err := p.expect(TokLBrace, "{"); err != nil {
				return nil, err
			}
			p.eatNewlines()
			elseB, err = p.parseBlock()
			if err != nil {
				return nil, err
			}
			if _, err := p.expect(TokRBrace, "}"); err != nil {
				return nil, err
			}
		}
	}
	return &IfStmt{Cond: cond, Then: thenB, Else: elseB}, nil
}

func (p *Parser) parseExpr() (Expr, error) { return p.parseOr() }
func (p *Parser) parseOr() (Expr, error) {
	l, err := p.parseAnd()
	if err != nil {
		return nil, err
	}
	for p.isIdent("or") {
		p.pos++
		r, err := p.parseAnd()
		if err != nil {
			return nil, err
		}
		l = &BinaryExpr{Op: "or", L: l, R: r}
	}
	return l, nil
}
func (p *Parser) parseAnd() (Expr, error) {
	l, err := p.parseEquality()
	if err != nil {
		return nil, err
	}
	for p.isIdent("and") {
		p.pos++
		r, err := p.parseEquality()
		if err != nil {
			return nil, err
		}
		l = &BinaryExpr{Op: "and", L: l, R: r}
	}
	return l, nil
}
func (p *Parser) parseEquality() (Expr, error) {
	l, err := p.parseComparison()
	if err != nil {
		return nil, err
	}
	for p.cur().Kind == TokEqEq || p.cur().Kind == TokBangEq || p.isIdent("is") || p.isIdent("not") {
		op := "=="
		if p.cur().Kind == TokEqEq {
			op = "=="
			p.pos++
		} else if p.cur().Kind == TokBangEq {
			op = "!="
			p.pos++
		} else if p.isIdent("is") {
			p.pos++
			if p.isIdent("not") {
				p.pos++
				op = "!="
			} else {
				op = "=="
			}
		} else { // not
			p.pos++
			op = "!="
		}
		r, err := p.parseComparison()
		if err != nil {
			return nil, err
		}
		l = &BinaryExpr{Op: op, L: l, R: r}
	}
	return l, nil
}
func (p *Parser) parseComparison() (Expr, error) {
	l, err := p.parseAdd()
	if err != nil {
		return nil, err
	}
	for p.cur().Kind == TokLt || p.cur().Kind == TokLtEq || p.cur().Kind == TokGt || p.cur().Kind == TokGtEq {
		op := p.cur().Text
		p.pos++
		r, err := p.parseAdd()
		if err != nil {
			return nil, err
		}
		l = &BinaryExpr{Op: op, L: l, R: r}
	}
	return l, nil
}
func (p *Parser) parseAdd() (Expr, error) {
	l, err := p.parseMul()
	if err != nil {
		return nil, err
	}
	for p.cur().Kind == TokPlus || p.cur().Kind == TokMinus {
		op := p.cur().Text
		p.pos++
		r, err := p.parseMul()
		if err != nil {
			return nil, err
		}
		l = &BinaryExpr{Op: op, L: l, R: r}
	}
	return l, nil
}
func (p *Parser) parseMul() (Expr, error) {
	l, err := p.parseUnary()
	if err != nil {
		return nil, err
	}
	for p.cur().Kind == TokStar || p.cur().Kind == TokSlash || p.cur().Kind == TokPercent {
		op := p.cur().Text
		p.pos++
		r, err := p.parseUnary()
		if err != nil {
			return nil, err
		}
		l = &BinaryExpr{Op: op, L: l, R: r}
	}
	return l, nil
}
func (p *Parser) parseUnary() (Expr, error) {
	if p.cur().Kind == TokMinus || p.cur().Kind == TokBang {
		op := p.cur().Text
		p.pos++
		x, err := p.parseUnary()
		if err != nil {
			return nil, err
		}
		return &UnaryExpr{Op: op, X: x}, nil
	}
	if p.isIdent("not") {
		p.pos++
		x, err := p.parseUnary()
		if err != nil {
			return nil, err
		}
		return &UnaryExpr{Op: "not", X: x}, nil
	}
	return p.parsePostfix()
}
func (p *Parser) parsePostfix() (Expr, error) {
	x, err := p.parsePrimary()
	if err != nil {
		return nil, err
	}
	for {
		if p.eat(TokDot) {
			name, err := p.expect(TokIdent, "field name")
			if err != nil {
				return nil, err
			}
			x = &MemberExpr{X: x, Name: name.Text}
			continue
		}
		if p.eat(TokLParen) {
			var args []Expr
			p.eatNewlines()
			for p.cur().Kind != TokRParen && p.cur().Kind != TokEOF {
				a, err := p.parseExpr()
				if err != nil {
					return nil, err
				}
				args = append(args, a)
				p.eatNewlines()
				if !p.eat(TokComma) {
					p.eatNewlines()
					break
				}
				p.eatNewlines()
			}
			if _, err := p.expect(TokRParen, ")"); err != nil {
				return nil, err
			}
			x = &CallExpr{Callee: x, Args: args}
			continue
		}
		if p.eat(TokLBracket) {
			var start Expr = nil
			var end Expr = nil
			isSlice := false
			if p.cur().Kind != TokColon {
				st, err := p.parseExpr()
				if err != nil {
					return nil, err
				}
				start = st
			}
			if p.eat(TokColon) {
				isSlice = true
				if p.cur().Kind != TokRBracket {
					en, err := p.parseExpr()
					if err != nil {
						return nil, err
					}
					end = en
				}
			}
			if _, err := p.expect(TokRBracket, "]"); err != nil {
				return nil, err
			}
			if isSlice {
				x = &SliceExpr{X: x, Start: start, End: end}
			} else {
				x = &IndexExpr{X: x, Index: start}
			}
			continue
		}
		if p.cur().Kind == TokLBrace {
			if id, ok := x.(*Ident); ok && p.looksLikeStructLit() {
				// struct literal: Name{field: value, ...}
				p.pos++
				p.eatNewlines()
				var fields []StructLitField
				for p.cur().Kind != TokRBrace && p.cur().Kind != TokEOF {
					fname, err := p.expect(TokIdent, "field name")
					if err != nil {
						return nil, err
					}
					if _, err := p.expect(TokColon, ":"); err != nil {
						return nil, err
					}
					v, err := p.parseExpr()
					if err != nil {
						return nil, err
					}
					fields = append(fields, StructLitField{Name: fname.Text, Value: v})
					p.eatNewlines()
					if !p.eat(TokComma) {
						p.eatNewlines()
						break
					}
					p.eatNewlines()
				}
				if _, err := p.expect(TokRBrace, "}"); err != nil {
					return nil, err
				}
				x = &StructLit{Name: id.Name, Fields: fields}
				continue
			}
		}
		break
	}
	return x, nil
}
func (p *Parser) parsePrimary() (Expr, error) {
	t := p.cur()
	switch t.Kind {
	case TokNumber:
		p.pos++
		return &NumberLit{Text: t.Text}, nil
	case TokString:
		p.pos++
		return &StringLit{Text: t.Text}, nil
	case TokIdent:
		p.pos++
		if t.Text == "True" || t.Text == "true" || t.Text == "yes" {
			return &BoolLit{V: true}, nil
		}
		if t.Text == "False" || t.Text == "false" || t.Text == "no" {
			return &BoolLit{V: false}, nil
		}
		if t.Text == "nil" || t.Text == "None" || t.Text == "nothing" || t.Text == "none" {
			return &NilLit{}, nil
		}
		return &Ident{Name: t.Text}, nil
	case TokLParen:
		p.pos++
		e, err := p.parseExpr()
		if err != nil {
			return nil, err
		}
		_, err = p.expect(TokRParen, ")")
		return e, err
	case TokLBrace:
		// map literal: { "k": v, ... }
		p.pos++
		p.eatNewlines()
		var keys, vals []Expr
		for p.cur().Kind != TokRBrace && p.cur().Kind != TokEOF {
			k, err := p.parseExpr()
			if err != nil {
				return nil, err
			}
			if _, err := p.expect(TokColon, ":"); err != nil {
				return nil, err
			}
			v, err := p.parseExpr()
			if err != nil {
				return nil, err
			}
			keys = append(keys, k)
			vals = append(vals, v)
			p.eatNewlines()
			if !p.eat(TokComma) {
				p.eatNewlines()
				break
			}
			p.eatNewlines()
		}
		if _, err := p.expect(TokRBrace, "}"); err != nil {
			return nil, err
		}
		return &MapLit{Keys: keys, Vals: vals}, nil
	case TokLBracket:
		p.pos++
		var elems []Expr
		p.eatNewlines()
		for p.cur().Kind != TokRBracket && p.cur().Kind != TokEOF {
			e, err := p.parseExpr()
			if err != nil {
				return nil, err
			}
			elems = append(elems, e)
			p.eatNewlines()
			if !p.eat(TokComma) {
				p.eatNewlines()
				break
			}
			p.eatNewlines()
		}
		if _, err := p.expect(TokRBracket, "]"); err != nil {
			return nil, err
		}
		return &ListLit{Elems: elems}, nil
	default:
		return nil, fmt.Errorf("%s:%d:%d: unexpected token %q", p.file, t.Line, t.Col, t.Text)
	}
}
