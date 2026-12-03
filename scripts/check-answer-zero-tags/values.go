package main

// What a value given to an answer may be: found through the package's own
// declarations alone (go/ast, no type checking), so a value only a method
// of another module or a closure's result makes is not followed.

import "go/ast"

// valueTypes are the types a value given to JSON may have, as far as the
// package's own declarations tell.
func (in *source) valueTypes(file *ast.File, function *ast.FuncDecl, value ast.Expr, depth int) []reference {
	if depth > 6 || value == nil {
		return nil
	}
	switch typed := value.(type) {
	case *ast.ParenExpr:
		return in.valueTypes(file, function, typed.X, depth+1)
	case *ast.UnaryExpr:
		return in.valueTypes(file, function, typed.X, depth+1)
	case *ast.StarExpr:
		return in.valueTypes(file, function, typed.X, depth+1)
	case *ast.CompositeLit:
		found := []reference{}
		if typed.Type != nil {
			found = append(found, reference{in, file, typed.Type})
		}
		// A map or list of anything holds what its elements are.
		for _, element := range typed.Elts {
			if pair, ok := element.(*ast.KeyValueExpr); ok {
				element = pair.Value
			}
			if _, literal := element.(*ast.CompositeLit); literal || isOpenType(typed.Type) {
				found = append(found, in.valueTypes(file, function, element, depth+1)...)
			}
		}
		return found
	case *ast.CallExpr:
		return in.callTypes(file, function, typed, 0, depth)
	case *ast.Ident:
		return in.variableTypes(file, function, typed.Name, depth)
	case *ast.SelectorExpr:
		found := []reference{}
		for _, holder := range in.valueTypes(file, function, typed.X, depth+1) {
			found = append(found, fieldType(holder, typed.Sel.Name)...)
		}
		return found
	case *ast.IndexExpr:
		found := []reference{}
		for _, holder := range in.valueTypes(file, function, typed.X, depth+1) {
			found = append(found, elementType(holder)...)
		}
		return found
	}
	return nil
}

// callTypes are the types a call's result at index gives: a package
// function's or a method's declared result, a conversion's type, or what
// make, new and append give.
func (in *source) callTypes(file *ast.File, function *ast.FuncDecl, call *ast.CallExpr, index, depth int) []reference {
	callee := call.Fun
	if instantiated, ok := callee.(*ast.IndexExpr); ok {
		callee = instantiated.X
	}
	switch typed := callee.(type) {
	case *ast.Ident:
		switch {
		case (typed.Name == "make" || typed.Name == "new") && len(call.Args) > 0:
			return []reference{{in, file, call.Args[0]}}
		case typed.Name == "append" && len(call.Args) > 0:
			return in.valueTypes(file, function, call.Args[0], depth+1)
		}
		return in.declaredResults(in, typed.Name, in.funcs[typed.Name], call, index)
	case *ast.SelectorExpr:
		if packageName, ok := typed.X.(*ast.Ident); ok {
			if owner := in.other(file, packageName.Name); owner != nil {
				return in.declaredResults(owner, typed.Sel.Name, owner.funcs[typed.Sel.Name], call, index)
			}
		}
		// A method: of the receiver's own type where that is known, else of any of the package's types.
		found := []reference{}
		for _, receiver := range in.valueTypes(file, function, typed.X, depth+1) {
			owner, name := receiver.in, ""
			switch receiverType := stripStar(receiver.expr).(type) {
			case *ast.Ident:
				name = receiverType.Name
			case *ast.SelectorExpr:
				if packageName, ok := receiverType.X.(*ast.Ident); ok && receiver.file != nil {
					owner, name = receiver.in.other(receiver.file, packageName.Name), receiverType.Sel.Name
				}
			}
			if owner != nil && name != "" {
				found = append(found, in.declaredResults(owner, "", owner.methods[name+"."+typed.Sel.Name], call, index)...)
			}
		}
		if len(found) == 0 {
			found = in.declaredResults(in, "", in.methods[typed.Sel.Name], call, index)
		}
		return found
	}
	return nil
}

// declaredResults are the result types at index of the functions a call may
// call, or, for a conversion, the type it names.
func (in *source) declaredResults(owner *source, name string, functions []*ast.FuncDecl, call *ast.CallExpr, index int) []reference {
	if _, isType := owner.types[name]; isType && len(call.Args) == 1 {
		return []reference{{owner, owner.fileOfType(name), ast.NewIdent(name)}}
	}
	found := []reference{}
	for _, declared := range functions {
		results := []ast.Expr{}
		if declared.Type.Results != nil {
			for _, result := range declared.Type.Results.List {
				for range max(1, len(result.Names)) {
					results = append(results, result.Type)
				}
			}
		}
		if index < len(results) && !isOpenType(results[index]) {
			found = append(found, reference{owner, owner.fileOf[declared], results[index]})
		}
	}
	return found
}

func stripStar(expr ast.Expr) ast.Expr {
	if star, ok := expr.(*ast.StarExpr); ok {
		return star.X
	}
	return expr
}

// variableTypes are the types a function's variable (or parameter) is given
// anywhere in it; an any parameter takes the arguments its callers give.
func (in *source) variableTypes(file *ast.File, function *ast.FuncDecl, name string, depth int) []reference {
	if function == nil || name == "nil" || name == "true" || name == "false" {
		return nil
	}
	found := []reference{}
	if function.Type.Params != nil {
		position := 0
		for _, parameter := range function.Type.Params.List {
			for _, parameterName := range parameter.Names {
				if parameterName.Name == name {
					if isOpenType(parameter.Type) {
						found = append(found, in.callerArguments(function.Name.Name, position, depth)...)
					} else {
						found = append(found, reference{in, file, parameter.Type})
					}
				}
				position++
			}
		}
	}
	ast.Inspect(function.Body, func(node ast.Node) bool {
		switch typed := node.(type) {
		case *ast.AssignStmt:
			for position, left := range typed.Lhs {
				if ident, ok := left.(*ast.Ident); !ok || ident.Name != name {
					continue
				}
				if len(typed.Rhs) == len(typed.Lhs) {
					found = append(found, in.valueTypes(file, function, typed.Rhs[position], depth+1)...)
				} else if call, ok := typed.Rhs[0].(*ast.CallExpr); ok {
					found = append(found, in.callTypes(file, function, call, position, depth+1)...)
				}
			}
		case *ast.ValueSpec:
			for position, valueName := range typed.Names {
				if valueName.Name != name {
					continue
				}
				if typed.Type != nil && !isOpenType(typed.Type) {
					found = append(found, reference{in, file, typed.Type})
				} else if position < len(typed.Values) {
					found = append(found, in.valueTypes(file, function, typed.Values[position], depth+1)...)
				}
			}
		}
		return true
	})
	return found
}

// callerArguments are the types the package's calls of a function give at a position.
func (in *source) callerArguments(name string, position, depth int) []reference {
	found := []reference{}
	for _, file := range in.files {
		for _, declaration := range file.Decls {
			caller, ok := declaration.(*ast.FuncDecl)
			if !ok || caller.Body == nil {
				continue
			}
			ast.Inspect(caller.Body, func(node ast.Node) bool {
				call, ok := node.(*ast.CallExpr)
				if ident, named := callName(call, ok); named && ident == name && position < len(call.Args) {
					found = append(found, in.valueTypes(file, caller, call.Args[position], depth+1)...)
				}
				return true
			})
		}
	}
	return found
}

func callName(call *ast.CallExpr, ok bool) (string, bool) {
	if !ok {
		return "", false
	}
	ident, named := call.Fun.(*ast.Ident)
	if !named {
		return "", false
	}
	return ident.Name, true
}

func (in *source) fileOfType(name string) *ast.File {
	if declared := in.types[name]; len(declared) > 0 {
		return in.fileOf[declared[0]]
	}
	return nil
}

// isOpenType tells a type that names nothing of its own: any or an empty interface.
func isOpenType(expr ast.Expr) bool {
	switch typed := expr.(type) {
	case *ast.Ident:
		return typed.Name == "any"
	case *ast.InterfaceType:
		return true
	case *ast.MapType:
		return isOpenType(typed.Value)
	case *ast.ArrayType:
		return isOpenType(typed.Elt)
	}
	return false
}

// resolve gives the declarations a named type stands for.
func resolve(at reference) []reference {
	switch typed := at.expr.(type) {
	case *ast.Ident:
		found := []reference{}
		for _, declared := range at.in.types[typed.Name] {
			found = append(found, reference{at.in, at.in.fileOf[declared], declared})
		}
		return found
	case *ast.SelectorExpr:
		packageName, ok := typed.X.(*ast.Ident)
		if !ok || at.file == nil {
			return nil
		}
		if owner := at.in.other(at.file, packageName.Name); owner != nil {
			return resolve(reference{owner, nil, typed.Sel})
		}
	}
	return []reference{at}
}

// fieldType gives the type of a struct's field by name.
func fieldType(holder reference, name string) []reference {
	found := []reference{}
	for _, at := range resolve(holder) {
		switch typed := at.expr.(type) {
		case *ast.StarExpr:
			found = append(found, fieldType(reference{at.in, at.file, typed.X}, name)...)
		case *ast.StructType:
			for _, field := range typed.Fields.List {
				for _, fieldName := range field.Names {
					if fieldName.Name == name {
						found = append(found, reference{at.in, at.file, field.Type})
					}
				}
			}
		}
	}
	return found
}

// elementType gives what a list or a map holds.
func elementType(holder reference) []reference {
	found := []reference{}
	for _, at := range resolve(holder) {
		switch typed := at.expr.(type) {
		case *ast.ArrayType:
			found = append(found, reference{at.in, at.file, typed.Elt})
		case *ast.MapType:
			found = append(found, reference{at.in, at.file, typed.Value})
		}
	}
	return found
}
