package main

import (
	"go/ast"
	"go/token"
)

// A folded read keeps its error but lets a failed read take the same way as
// a row that isn't there: the first statement after the read that looks at
// the error tests it — `err != nil` (alone or `|| !found`) whose branch never
// uses the error and that nothing after answers, `err == nil` (alone or
// `&& …`) that nothing after answers — or makes a value of it
// (`found := err == nil`). A database busy for a moment then reads as "no
// such page" or "no permission", the same as a dropped one.

type folded struct {
	node  ast.Node
	shape string
}

// head is where a folded read's statement ends for its reason comment: an
// if statement's condition, not its body.
func (each folded) head() token.Pos {
	if conditional, ok := each.node.(*ast.IfStmt); ok {
		return conditional.Body.Lbrace
	}
	return each.node.End()
}

// foldedReads are a file's folded reads.
func (known *set) foldedReads(file *ast.File) []folded {
	found := []folded{}
	ast.Inspect(file, func(node ast.Node) bool {
		switch body := node.(type) {
		case *ast.FuncDecl:
			if body.Body != nil {
				known.foldedIn(body.Body.List, nil, &found)
			}
		case *ast.FuncLit:
			known.foldedIn(body.Body.List, nil, &found)
		}
		return true
	})
	return found
}

// foldedIn finds the folded reads of a list of statements; outer are the
// statements that run after the list in the blocks around it, where an
// error kept in a name declared outside may be answered.
func (known *set) foldedIn(list, outer []ast.Stmt, found *[]folded) {
	for at, statement := range list {
		rest := append(append([]ast.Stmt{}, list[at+1:]...), outer...)
		for _, inner := range innerLists(statement) {
			known.foldedIn(inner, rest, found)
		}
		if shape := known.foldsCall(statement); shape != "" {
			*found = append(*found, folded{statement, shape})
			continue
		}
		if conditional, ok := statement.(*ast.IfStmt); ok && conditional.Init != nil {
			if name, declared := known.readError(conditional.Init); name != "" {
				after := rest
				if declared {
					after = nil
				}
				if shape := foldsIf(conditional, name, after); shape != "" {
					*found = append(*found, folded{conditional, shape})
				}
			}
			continue
		}
		name, declared := known.readError(statement)
		if name == "" {
			continue
		}
		for next := at + 1; next < len(list); next++ {
			if !mentions(list[next], name) {
				continue
			}
			after := append(append([]ast.Stmt{}, list[next+1:]...), outer...)
			if declared {
				after = list[next+1:]
			}
			if shape := foldsAt(list[next], name, after); shape != "" {
				*found = append(*found, folded{list[next], shape})
			}
			break
		}
	}
}

// foldsCall is how a statement folds a read it tests in place, its error
// never kept: `read() != nil || …`, `read() == nil && …`, or a value of
// `read() == nil`.
func (known *set) foldsCall(statement ast.Stmt) string {
	switch typed := statement.(type) {
	case *ast.IfStmt:
		if either := operands(typed.Cond, token.LOR); len(either) > 1 && known.hasReadNilTest(either, token.NEQ) {
			return "read() != nil || …"
		}
		if both := operands(typed.Cond, token.LAND); len(both) > 1 && known.hasReadNilTest(both, token.EQL) {
			return "read() == nil && …"
		}
	case *ast.ReturnStmt, *ast.AssignStmt:
		value := false
		ast.Inspect(statement, func(node ast.Node) bool {
			if _, ok := node.(*ast.FuncLit); ok {
				return false
			}
			if expression, ok := node.(ast.Expr); ok && known.isReadNilTest(expression, token.EQL) {
				value = true
			}
			return !value
		})
		if value {
			return "a value made of read() == nil"
		}
	}
	return ""
}

func (known *set) hasReadNilTest(parts []ast.Expr, op token.Token) bool {
	for _, part := range parts {
		if known.isReadNilTest(part, op) {
			return true
		}
	}
	return false
}

// isReadNilTest is whether an expression is `read() op nil`.
func (known *set) isReadNilTest(expression ast.Expr, op token.Token) bool {
	binary, ok := unparen(expression).(*ast.BinaryExpr)
	if !ok || binary.Op != op {
		return false
	}
	call, callOK := unparen(binary.X).(*ast.CallExpr)
	right, rightOK := unparen(binary.Y).(*ast.Ident)
	return callOK && rightOK && right.Name == "nil" && known.reads(call)
}

// innerLists are the statement lists a statement holds, function literals
// aside (foldedReads takes each on its own).
func innerLists(statement ast.Stmt) [][]ast.Stmt {
	lists := [][]ast.Stmt{}
	switch typed := statement.(type) {
	case *ast.BlockStmt:
		lists = append(lists, typed.List)
	case *ast.IfStmt:
		lists = append(lists, typed.Body.List)
		if typed.Else != nil {
			lists = append(lists, []ast.Stmt{typed.Else})
		}
	case *ast.ForStmt:
		lists = append(lists, typed.Body.List)
	case *ast.RangeStmt:
		lists = append(lists, typed.Body.List)
	case *ast.SwitchStmt:
		for _, clause := range typed.Body.List {
			lists = append(lists, clause.(*ast.CaseClause).Body)
		}
	case *ast.TypeSwitchStmt:
		for _, clause := range typed.Body.List {
			lists = append(lists, clause.(*ast.CaseClause).Body)
		}
	case *ast.SelectStmt:
		for _, clause := range typed.Body.List {
			lists = append(lists, clause.(*ast.CommClause).Body)
		}
	case *ast.LabeledStmt:
		lists = append(lists, []ast.Stmt{typed.Stmt})
	}
	return lists
}

// readError is the name a read's error is kept in by an assignment, or "",
// and whether the assignment declares it.
func (known *set) readError(statement ast.Stmt) (string, bool) {
	assign, ok := statement.(*ast.AssignStmt)
	if !ok || len(assign.Rhs) != 1 || len(assign.Lhs) == 0 {
		return "", false
	}
	call, ok := unparen(assign.Rhs[0]).(*ast.CallExpr)
	if !ok || !known.reads(call) {
		return "", false
	}
	last, ok := assign.Lhs[len(assign.Lhs)-1].(*ast.Ident)
	if !ok || last.Name == "_" {
		return "", false
	}
	return last.Name, assign.Tok == token.DEFINE
}

// foldsAt is how the first statement that looks at a read's error folds it,
// or "" when it doesn't.
func foldsAt(statement ast.Stmt, name string, after []ast.Stmt) string {
	switch typed := statement.(type) {
	case *ast.IfStmt:
		if typed.Init != nil && mentions(typed.Init, name) {
			return ""
		}
		return foldsIf(typed, name, after)
	case *ast.ReturnStmt, *ast.AssignStmt, *ast.DeclStmt:
		if comparesToNil(statement, name, token.EQL) && !mentionsBesideNilTests(statement, name) && !answered(nil, name, after) {
			return "a value made of err == nil"
		}
	}
	return ""
}

// foldsIf is how an if statement right after a read folds its error.
func foldsIf(conditional *ast.IfStmt, name string, after []ast.Stmt) string {
	condition := unparen(conditional.Cond)
	if either := operands(condition, token.LOR); len(either) > 1 && hasNilTest(either, name, token.NEQ) && !mentions(conditional.Body, name) {
		return "err != nil || … without the error"
	}
	if both := operands(condition, token.LAND); len(both) > 1 && hasNilTest(both, name, token.EQL) && !answered(conditional.Else, name, after) {
		return "err == nil && … with no answer to the error"
	}
	if isNilTest(condition, name, token.NEQ) && !mentions(conditional.Body, name) && !answered(nil, name, after) {
		return "err != nil without the error"
	}
	if isNilTest(condition, name, token.EQL) && !answered(conditional.Else, name, after) {
		return "err == nil with no answer to the error"
	}
	return ""
}

// answered is whether an else branch or the statements after look at the
// error again (before giving the name a new value).
func answered(otherwise ast.Stmt, name string, after []ast.Stmt) bool {
	if otherwise != nil && mentions(otherwise, name) && !redeclares(otherwise, name) {
		return true
	}
	for _, statement := range after {
		if !mentions(statement, name) {
			continue
		}
		if assign, ok := statement.(*ast.AssignStmt); ok {
			for _, left := range assign.Lhs {
				if ident, ok := left.(*ast.Ident); ok && ident.Name == name {
					return false
				}
			}
		}
		return true
	}
	return false
}

// redeclares is whether an else-if declares a name of its own in its
// statement: its error is another read's.
func redeclares(otherwise ast.Stmt, name string) bool {
	conditional, ok := otherwise.(*ast.IfStmt)
	if !ok {
		return false
	}
	assign, ok := conditional.Init.(*ast.AssignStmt)
	if !ok || assign.Tok != token.DEFINE {
		return false
	}
	for _, left := range assign.Lhs {
		if ident, ok := left.(*ast.Ident); ok && ident.Name == name {
			return true
		}
	}
	return false
}

// operands are an expression's parts joined by op, or the expression alone.
func operands(expression ast.Expr, op token.Token) []ast.Expr {
	binary, ok := unparen(expression).(*ast.BinaryExpr)
	if !ok || binary.Op != op {
		return []ast.Expr{expression}
	}
	return append(operands(binary.X, op), operands(binary.Y, op)...)
}

func hasNilTest(parts []ast.Expr, name string, op token.Token) bool {
	for _, part := range parts {
		if isNilTest(part, name, op) {
			return true
		}
	}
	return false
}

// isNilTest is whether an expression is `name op nil`.
func isNilTest(expression ast.Expr, name string, op token.Token) bool {
	binary, ok := unparen(expression).(*ast.BinaryExpr)
	if !ok || binary.Op != op {
		return false
	}
	left, leftOK := unparen(binary.X).(*ast.Ident)
	right, rightOK := unparen(binary.Y).(*ast.Ident)
	return leftOK && rightOK && left.Name == name && right.Name == "nil"
}

// comparesToNil is whether a statement compares name to nil with op outside
// any function literal in it.
func comparesToNil(node ast.Node, name string, op token.Token) bool {
	found := false
	ast.Inspect(node, func(each ast.Node) bool {
		if found {
			return false
		}
		if _, ok := each.(*ast.FuncLit); ok {
			return false
		}
		if expression, ok := each.(ast.Expr); ok && isNilTest(expression, name, op) {
			found = true
		}
		return !found
	})
	return found
}

// mentionsBesideNilTests is whether a node uses name other than to compare
// it to nil — a statement that also returns the error lets its caller tell.
func mentionsBesideNilTests(node ast.Node, name string) bool {
	found := false
	ast.Inspect(node, func(each ast.Node) bool {
		if found {
			return false
		}
		if expression, ok := each.(ast.Expr); ok && (isNilTest(expression, name, token.EQL) || isNilTest(expression, name, token.NEQ)) {
			return false
		}
		if ident, ok := each.(*ast.Ident); ok && ident.Name == name {
			found = true
		}
		return !found
	})
	return found
}

// mentions is whether a node uses name.
func mentions(node ast.Node, name string) bool {
	if node == nil {
		return false
	}
	found := false
	ast.Inspect(node, func(each ast.Node) bool {
		if ident, ok := each.(*ast.Ident); ok && ident.Name == name {
			found = true
		}
		return !found
	})
	return found
}

// covered is whether a "dropped read:" comment covers any line from the one
// above start to end.
func covered(reasons map[int]bool, start, end int) bool {
	for line := start - 1; line <= end; line++ {
		if reasons[line] {
			return true
		}
	}
	return false
}
