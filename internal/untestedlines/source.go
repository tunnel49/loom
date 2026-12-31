package untestedlines

import (
	"go/ast"
	"go/parser"
	"go/scanner"
	"go/token"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// pos is where a statement begins.
type pos struct{ Line, Col, AltLine, AltCol int }

// codeLines parses a Go file and returns, for each of the wanted lines that holds code of a statement, where
// the statements that the line belongs to begin. A line that holds no code is not in the result.
func codeLines(name string, src []byte, wanted map[int]bool) (map[int][]pos, error) { //nolint:gocognit // older than the limit
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, name, src, parser.SkipObjectResolution)
	if err != nil {
		return nil, err
	}
	where := func(p token.Pos) pos {
		q := fset.PositionFor(p, false)
		return pos{Line: q.Line, Col: q.Column}
	}
	var stmts []ast.Stmt
	type span struct{ from, to token.Pos }
	var headers []span
	skip := map[ast.Stmt]bool{}
	// A loop's post statement has no block of its own when a function literal comes before it in the header. Then
	// it is looked up at the first code of the body instead, which every pass goes through before it.
	through := map[ast.Stmt]token.Pos{}
	ast.Inspect(f, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.FuncDecl:
			if onlyCallsMain(f, n) {
				return false
			}
		case *ast.CaseClause:
			headers = append(headers, span{n.Case, n.Colon})
		case *ast.CommClause:
			headers = append(headers, span{n.Case, n.Colon})
			if n.Comm != nil {
				skip[n.Comm] = true
			}
		case *ast.LabeledStmt:
			// The label is no code; the statement after it is visited by itself.
			headers = append(headers, span{n.Pos(), n.Colon})
		case *ast.ForStmt:
			if n.Post != nil {
				through[n.Post] = n.Pos()
				if p, ok := firstCode(n.Body.List); ok {
					through[n.Post] = p
				}
			}
			stmts = append(stmts, n)
		case *ast.BlockStmt, *ast.EmptyStmt:
		case ast.Stmt:
			if !skip[n] {
				stmts = append(stmts, n)
			}
		}
		return true
	})

	tf := token.NewFileSet().AddFile(name, -1, len(src))
	var s scanner.Scanner
	s.Init(tf, src, nil, 0)
	// Positions in tf and in fset are the same offsets of the same file.
	base := fset.File(f.Pos())
	result := map[int][]pos{}
	for {
		p, tok, lit := s.Scan()
		if tok == token.EOF {
			break
		}
		switch tok {
		case token.LBRACE, token.RBRACE, token.LPAREN, token.RPAREN, token.LBRACK, token.RBRACK,
			token.COMMA, token.SEMICOLON, token.ELSE:
			continue
		}
		first := tf.PositionFor(p, false).Line
		last := first
		if tok == token.STRING {
			for _, c := range lit {
				if c == '\n' {
					last++
				}
			}
		}
		tp := base.Pos(tf.Offset(p))
		var inner ast.Stmt
		for _, st := range stmts {
			if st.Pos() <= tp && tp < st.End() {
				inner = st
			}
		}
		if inner == nil {
			continue
		}
		inHeader := false
		for _, h := range headers {
			if h.from <= tp && tp <= h.to && inner.Pos() < h.from {
				inHeader = true
			}
		}
		if inHeader {
			continue
		}
		for l := first; l <= last; l++ {
			if !wanted[l] {
				continue
			}
			b := where(inner.Pos())
			if t, ok := through[inner]; ok {
				a := where(t)
				b.AltLine, b.AltCol = a.Line, a.Col
			}
			if !containsPos(result[l], b) {
				result[l] = append(result[l], b)
			}
		}
	}
	for _, ps := range result {
		sort.Slice(ps, func(i, j int) bool {
			return ps[i].Line < ps[j].Line || ps[i].Line == ps[j].Line && ps[i].Col < ps[j].Col
		})
	}
	return result, nil
}

// firstCode gives the beginning of the first statement in the list that Go's cover has a block for: it goes into
// a block and past a label. It says false when there is none.
func firstCode(list []ast.Stmt) (token.Pos, bool) {
	for _, st := range list {
		switch st := st.(type) {
		case *ast.EmptyStmt:
		case *ast.BlockStmt:
			if p, ok := firstCode(st.List); ok {
				return p, true
			}
		case *ast.LabeledStmt:
			if p, ok := firstCode([]ast.Stmt{st.Stmt}); ok {
				return p, true
			}
		default:
			return st.Pos(), true
		}
		// A block or label with no code of its own: the next statement is the first.
	}
	return token.NoPos, false
}

func containsPos(ps []pos, p pos) bool {
	for _, q := range ps {
		if q == p {
			return true
		}
	}
	return false
}

// onlyCallsMain says whether fn is the function main of a package main, and all it does is call a function
// Main of another package, by itself or within os.Exit, with no function written among the arguments.
func onlyCallsMain(f *ast.File, fn *ast.FuncDecl) bool {
	if f.Name.Name != "main" || fn.Name.Name != "main" || fn.Recv != nil || fn.Body == nil || len(fn.Body.List) != 1 {
		return false
	}
	es, ok := fn.Body.List[0].(*ast.ExprStmt)
	if !ok {
		return false
	}
	call, ok := es.X.(*ast.CallExpr)
	if !ok {
		return false
	}
	if isQualified(call.Fun, "os", "Exit") && imports(f, "os") {
		if len(call.Args) != 1 {
			return false
		}
		call, ok = call.Args[0].(*ast.CallExpr)
		if !ok {
			return false
		}
	}
	if sel, ok := call.Fun.(*ast.SelectorExpr); !ok || sel.Sel.Name != "Main" {
		return false
	} else if id, ok := sel.X.(*ast.Ident); !ok || !imports(f, id.Name) {
		return false
	}
	written := false
	for _, a := range call.Args {
		ast.Inspect(a, func(n ast.Node) bool {
			if _, ok := n.(*ast.FuncLit); ok {
				written = true
			}
			return !written
		})
	}
	return !written
}

func isQualified(e ast.Expr, pkg, name string) bool {
	sel, ok := e.(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != name {
		return false
	}
	id, ok := sel.X.(*ast.Ident)
	return ok && id.Name == pkg
}

// imports says whether the file imports a package under the name.
func imports(f *ast.File, name string) bool {
	for _, imp := range f.Imports {
		local := ""
		if imp.Name != nil {
			local = imp.Name.Name
		} else if p, err := strconv.Unquote(imp.Path.Value); err == nil {
			parts := strings.Split(p, "/")
			local = parts[len(parts)-1]
			if len(parts) > 1 && majorVersion.MatchString(local) {
				local = parts[len(parts)-2]
			}
		}
		if local == name {
			return true
		}
	}
	return false
}

var majorVersion = regexp.MustCompile(`^v\d+$`)
