package main

import "go/ast"

// A function the body is handed to once the request is refused — inside a
// refusing branch, to say why (return scopeRefusal(input)) — makes the
// refusal; it doesn't decide it, so the checks it words the reason by need
// nothing (2026-11-30: an upload's refusal of a purpose without a page asked
// first whether the page was missing, and every upload read as needing one).

// refusingBranches are the steps' branches that refuse the request.
func refusingBranches(steps []ast.Stmt, flags map[string]bool) map[*ast.BlockStmt]bool {
	found := map[*ast.BlockStmt]bool{}
	for _, statement := range steps {
		switch statement := statement.(type) {
		case *ast.IfStmt:
			if refusingBlock(statement.Body, flags) {
				found[statement.Body] = true
			}
		}
	}
	return found
}
