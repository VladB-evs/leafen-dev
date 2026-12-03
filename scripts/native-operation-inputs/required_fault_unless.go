package main

import (
	"go/ast"
	"go/token"
	"strings"
)

// A function answering a fault unless a check holds — if input.RequestID !=
// "" && … { return nil } and then return []apiErrorField{{Name:
// "requestId", …}} — refuses what that check finds missing, as one whose
// branch for it missing answers the fault does: each field the check finds
// given, among checks joined by &&, is needed (2026-12-03: a teamspace
// change's requestId check moved into such a helper, and the operation list
// stopped saying it was needed).

// faultUnless is the check a function's last steps answer a fault unless it
// holds: if check { return nil } and then a fault; nil for any other end.
func faultUnless(steps []ast.Stmt) ast.Expr {
	if len(steps) < 2 {
		return nil
	}
	check, isIf := steps[len(steps)-2].(*ast.IfStmt)
	last, isReturn := steps[len(steps)-1].(*ast.ReturnStmt)
	if !isIf || !isReturn || check.Init != nil || check.Else != nil || len(check.Body.List) != 1 {
		return nil
	}
	accepted, isAccepted := check.Body.List[0].(*ast.ReturnStmt)
	if !isAccepted || len(accepted.Results) == 0 || len(accepted.Results) != len(last.Results) {
		return nil
	}
	faulted := false
	for index, result := range accepted.Results {
		if !noFault(result) {
			return nil
		}
		faulted = faulted || answersFault(last.Results[index])
	}
	if !faulted {
		return nil
	}
	return check.Cond
}

// noFault is an answer of no fault: nil, or an empty list.
func noFault(expression ast.Expr) bool {
	if literal, isLiteral := expression.(*ast.CompositeLit); isLiteral {
		return len(literal.Elts) == 0
	}
	return identOf(expression) == "nil"
}

// answersFault is an answer of a fault: a refusal made where it is written
// or named (errTeamspaceInvalid, not a plain err that may be nil), a field
// at fault, or a list of fields at fault written out.
func answersFault(expression ast.Expr) bool {
	if madeFault(expression) {
		return true
	}
	if fault, isIdent := expression.(*ast.Ident); isIdent {
		return fault.Name != "err" && strings.HasPrefix(fault.Name, "err")
	}
	literal, isLiteral := expression.(*ast.CompositeLit)
	if !isLiteral || len(literal.Elts) == 0 {
		return false
	}
	list, isList := literal.Type.(*ast.ArrayType)
	return isList && typeIdent(list.Elt) == "apiErrorField"
}

// faultUnlessNeeds are the fields the check a function answers a fault
// unless finds given.
func faultUnlessNeeds(body *ast.BlockStmt, variable string) []string {
	condition := faultUnless(ownSteps(body))
	if condition == nil {
		return nil
	}
	needed := []string{}
	for _, term := range joined(condition, token.LAND) {
		if name := presentField(term, variable); name != "" {
			needed = append(needed, name)
		}
	}
	return needed
}
