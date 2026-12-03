package main

import (
	"go/ast"
	"strings"
)

// A body's checks are read however deep they sit in the functions it is
// handed to. A handler hands its body on to the functions that do its work
// as well as to those that check it, and a check met in the work — inside
// an action's own step, a few calls down — holds for that action alone, so
// past handedOnDepth calls only a validator is read: a function named
// valid…, or one whose false answer the function calling it refuses
// (required_refused_unless.go). A validator is read whole wherever it sits,
// with every function it hands the body to — its helpers count as the
// validator itself, never as a call deeper (2026-12-03: saying every field
// at fault at once moved a site publish's and a teamspace change's checks
// into helpers a call below their validators, and the operation list lost
// what each field takes without a word).

// handedOnDepth is how many calls deep past the handler the functions it
// hands the body to are read, a validator and its helpers aside.
const handedOnDepth = 2

// validatorsOf tells the functions a body hands its checks to: one named
// valid…, or one whose false answer the body's steps refuse (none for a body
// not a function's).
func validatorsOf(body *ast.BlockStmt) func(name string) bool {
	refused := map[string]bool{}
	if body != nil {
		refused = refusedUnless(steppedThrough(body), refusingFlags(body))
	}
	return func(name string) bool {
		return strings.Contains(strings.ToLower(name), "valid") || refused[name]
	}
}

// stepCalls are the calls a function's own steps make, those every request
// goes through, in the order they are written: in a step, an if's or a
// switch's head and a check-only switch's cases — not a branch's body, which
// holds for that branch alone.
func stepCalls(body *ast.BlockStmt) []*ast.CallExpr {
	calls := []*ast.CallExpr{}
	var visit func(node ast.Node)
	visit = func(node ast.Node) {
		if node == nil {
			return
		}
		ast.Inspect(node, func(node ast.Node) bool {
			switch node := node.(type) {
			case *ast.BlockStmt, *ast.FuncLit, *ast.ForStmt, *ast.RangeStmt, *ast.SelectStmt, *ast.TypeSwitchStmt:
				return false
			case *ast.IfStmt:
				visit(node.Init)
				visit(node.Cond)
				return false
			case *ast.SwitchStmt:
				visit(node.Init)
				visit(node.Tag)
				for _, clause := range node.Body.List {
					if clause, isClause := clause.(*ast.CaseClause); isClause && node.Tag == nil {
						for _, condition := range clause.List {
							visit(condition)
						}
					}
				}
				return false
			case *ast.CallExpr:
				calls = append(calls, node)
			}
			return true
		})
	}
	for _, step := range steppedThrough(body) {
		visit(step)
	}
	return calls
}

// searchValidators follows a call that hands the body on whole past
// handedOnDepth, and through every such call the steps below it make, to
// the validators it reaches, read reading each with its parameter. What it
// searches through is not read; searched keeps it from searching a function
// twice.
func (code source) searchValidators(call *ast.CallExpr, variable string, caller *ast.BlockStmt, searched map[string]bool,
	read func(function *ast.FuncDecl, name, parameter string)) {
	name := calledName(call)
	function := code.functions[name]
	if function == nil || function.Body == nil || function.Type.Params == nil || searched[name] {
		return
	}
	for index, argument := range call.Args {
		parameter := parameterName(function, index)
		if handed, isIdent := unstarred(argument).(*ast.Ident); !isIdent || handed.Name != variable || parameter == "" || searched[name] {
			continue
		}
		searched[name] = true
		if validatorsOf(caller)(name) {
			read(function, name, parameter)
			continue
		}
		for _, inner := range stepCalls(function.Body) {
			code.searchValidators(inner, parameter, function.Body, searched, read)
		}
	}
}
