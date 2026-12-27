package main

func prepareLocals(fn *FuncDef) {
	seen := map[string]bool{}
	add := func(name string) {
		if name != "" && !seen[name] {
			seen[name] = true
			fn.LocalNames = append(fn.LocalNames, name)
		}
	}
	for _, p := range fn.Params {
		add(p.Name)
	}
	for _, c := range fn.Consts {
		add(c.Name)
	}
	collectLocalNames(fn.Body, add)
}

func collectLocalNames(stmts []Stmt, add func(string)) {
	for _, stmt := range stmts {
		switch s := stmt.(type) {
		case *LetStmt:
			for _, name := range s.Names {
				add(name)
			}
		case *AssignStmt:
			if target, ok := s.Target.(*Ident); ok {
				add(target.Name)
			}
		case *IfStmt:
			collectLocalNames(s.Then, add)
			collectLocalNames(s.Else, add)
		case *WhileStmt:
			collectLocalNames(s.Body, add)
		case *ForInStmt:
			add(s.Name)
			add(s.Name2)
			collectLocalNames(s.Body, add)
		case *TryStmt:
			add(s.Name)
			collectLocalNames(s.Body, add)
			collectLocalNames(s.Handler, add)
		}
	}
}
