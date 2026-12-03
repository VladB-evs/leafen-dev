// Command check-answer-zero-tags fails when a hand-written answer leaves a
// number or a bool to omitempty. PocketBase writes answers (event.JSON) with
// encoding/json/v2, whose omitempty leaves out only what writes as "", [],
// {} or null: a 0 or a false stays, while encoding/json — what is stored and
// what MCP tools hand back — leaves those out too. So a field written
// thinking "absent when zero" answers 0 or false (2026-12-03: a kept agent
// connection's answer said expiresAt 0 for a key whose end had not moved;
// 2026-11-22 the same for 591 fields at once, scripts/wire-field-tag.mjs).
//
// An answer is what a request event's JSON writes: the value given, and
// every struct its fields hold, found through the package's own types,
// functions and the function's own variables (a helper that hands its
// argument on to JSON takes its callers' arguments). A number or bool field
// of one says omitzero to be left out at zero; one whose 0 or false means
// something read as such (a count of none, a canEdit false the screen reads)
// keeps omitempty and says why in its comment, after "zero kept:" (on the
// field's line, the one above, or in its doc comment). Generated files take their tags from their
// contracts (keepsZero) and are not read.
//
//	go run ./scripts/check-answer-zero-tags
package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strconv"
	"strings"
)

var sources = []string{"internal/app", "organization"}

// reasonMarker opens the comment that says why an answer field keeps its zero.
const reasonMarker = "zero kept:"

// modulePath is the module the sources' imports name each other by.
const modulePath = "leafen.org/leafen/"

// scalars are the Go types a zero of which v2's omitempty writes.
var scalars = map[string]bool{
	"bool": true, "int": true, "int8": true, "int16": true, "int32": true, "int64": true, "uint": true,
	"uint8": true, "uint16": true, "uint32": true, "uint64": true, "float32": true, "float64": true,
}

// source is one package: its files, types, functions and imports by name.
type source struct {
	dir       string
	fileSet   *token.FileSet
	files     []*ast.File
	generated map[*ast.File]bool
	types     map[string][]ast.Expr
	funcs     map[string][]*ast.FuncDecl
	imports   map[*ast.File]map[string]string // a file's import names → package dirs
	fileOf    map[ast.Node]*ast.File
	// methods are the package's methods by "Type.Name", and by name alone.
	methods map[string][]*ast.FuncDecl
	// writesItself are the types with their own MarshalJSON: their fields' tags aren't what an answer reads.
	writesItself map[string]bool
}

// reference is a type expression and the package it is read in.
type reference struct {
	in   *source
	file *ast.File
	expr ast.Expr
}

var packages = map[string]*source{}

func main() {
	for _, dir := range sources {
		packages[dir] = load(dir)
	}
	problems := map[string]bool{}
	for _, dir := range sources {
		in := packages[dir]
		for _, file := range in.files {
			ast.Inspect(file, func(node ast.Node) bool {
				declared, ok := node.(*ast.FuncDecl)
				if !ok || declared.Body == nil {
					return true
				}
				ast.Inspect(declared.Body, func(node ast.Node) bool {
					call, ok := node.(*ast.CallExpr)
					if !ok || len(call.Args) != 2 {
						return true
					}
					if selector, ok := call.Fun.(*ast.SelectorExpr); ok && selector.Sel.Name == "JSON" {
						for _, answer := range in.valueTypes(file, declared, call.Args[1], 0) {
							checkType(answer, map[string]bool{}, problems)
						}
					}
					return true
				})
				return false
			})
		}
	}
	if len(problems) > 0 {
		listed := make([]string, 0, len(problems))
		for problem := range problems {
			listed = append(listed, problem)
		}
		sort.Strings(listed)
		fail("Answer fields of numbers or bools say omitempty, which the answer's encoding/json/v2 doesn't take for zero — they answer 0 or false; say omitzero to leave the zero out, or say why it stays in a %q comment (scripts/check-answer-zero-tags):\n%s", reasonMarker, strings.Join(listed, "\n"))
	}
	fmt.Println("No answer leaves a number or bool's zero to omitempty.")
}

func load(dir string) *source {
	paths, err := filepath.Glob(filepath.Join(dir, "*.go"))
	if err != nil || len(paths) == 0 {
		fail("no Go source in %s", dir)
	}
	sort.Strings(paths)
	in := &source{
		dir: dir, fileSet: token.NewFileSet(), generated: map[*ast.File]bool{}, types: map[string][]ast.Expr{},
		funcs: map[string][]*ast.FuncDecl{}, imports: map[*ast.File]map[string]string{}, fileOf: map[ast.Node]*ast.File{},
		writesItself: map[string]bool{}, methods: map[string][]*ast.FuncDecl{},
	}
	for _, path := range paths {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(in.fileSet, path, nil, parser.ParseComments)
		if err != nil {
			fail("%v", err)
		}
		in.files = append(in.files, file)
		in.generated[file] = ast.IsGenerated(file)
		named := map[string]string{}
		for _, imported := range file.Imports {
			path, _ := strconv.Unquote(imported.Path.Value)
			if !strings.HasPrefix(path, modulePath) {
				continue
			}
			name := path[strings.LastIndex(path, "/")+1:]
			if imported.Name != nil {
				name = imported.Name.Name
			}
			named[name] = strings.TrimPrefix(path, modulePath)
		}
		in.imports[file] = named
		ast.Inspect(file, func(node ast.Node) bool {
			switch typed := node.(type) {
			case *ast.TypeSpec:
				in.types[typed.Name.Name] = append(in.types[typed.Name.Name], typed.Type)
				in.fileOf[typed.Type] = file
			case *ast.FuncDecl:
				if typed.Recv == nil {
					in.funcs[typed.Name.Name] = append(in.funcs[typed.Name.Name], typed)
					in.fileOf[typed] = file
				} else {
					receiver := stripStar(typed.Recv.List[0].Type)
					if generic, ok := receiver.(*ast.IndexExpr); ok {
						receiver = generic.X
					}
					in.methods[typeName(receiver)+"."+typed.Name.Name] = append(in.methods[typeName(receiver)+"."+typed.Name.Name], typed)
					in.methods[typed.Name.Name] = append(in.methods[typed.Name.Name], typed)
					in.fileOf[typed] = file
					if name := typed.Name.Name; name == "MarshalJSON" || name == "MarshalJSONTo" {
						in.writesItself[typeName(receiver)] = true
					}
				}
			}
			return true
		})
	}
	return in
}

// other is the package a file names by an import's name, if it is one of the sources.
func (in *source) other(file *ast.File, name string) *source {
	if dir, ok := in.imports[file][name]; ok {
		return packages[dir]
	}
	return nil
}

// checkType walks an answer's type and every struct its fields hold.
func checkType(at reference, seen map[string]bool, problems map[string]bool) {
	switch typed := at.expr.(type) {
	case *ast.Ident, *ast.SelectorExpr:
		key := at.in.dir + "." + typeName(typed)
		if seen[key] || scalars[typeName(typed)] || at.in.writesItself[typeName(typed)] {
			return
		}
		seen[key] = true
		for _, declared := range resolve(at) {
			if declared.expr != at.expr {
				checkType(declared, seen, problems)
			}
		}
	case *ast.StarExpr:
		checkType(reference{at.in, at.file, typed.X}, seen, problems)
	case *ast.ArrayType:
		checkType(reference{at.in, at.file, typed.Elt}, seen, problems)
	case *ast.MapType:
		checkType(reference{at.in, at.file, typed.Value}, seen, problems)
	case *ast.IndexExpr:
		checkType(reference{at.in, at.file, typed.X}, seen, problems)
		checkType(reference{at.in, at.file, typed.Index}, seen, problems)
	case *ast.StructType:
		for _, field := range typed.Fields.List {
			if at.file != nil && !at.in.generated[at.file] && keepsZeroByOmitempty(at, field) {
				position := at.in.fileSet.Position(field.Pos())
				problems[fmt.Sprintf("%s:%d: %s", position.Filename, position.Line, fieldNames(field))] = true
			}
			checkType(reference{at.in, at.file, field.Type}, seen, problems)
		}
	}
}

func typeName(expr ast.Expr) string {
	switch typed := expr.(type) {
	case *ast.Ident:
		return typed.Name
	case *ast.SelectorExpr:
		return typeName(typed.X) + "." + typed.Sel.Name
	}
	return ""
}

// keepsZeroByOmitempty tells a number or bool field whose json tag says
// omitempty and not omitzero, with no reason given beside it.
func keepsZeroByOmitempty(at reference, field *ast.Field) bool {
	if field.Tag == nil || !isScalar(at, field.Type) {
		return false
	}
	tag, err := strconv.Unquote(field.Tag.Value)
	if err != nil {
		return false
	}
	options := strings.Split(reflect.StructTag(tag).Get("json"), ",")
	if len(options) < 2 || options[0] == "-" {
		return false
	}
	omitempty, omitzero := false, false
	for _, option := range options[1:] {
		omitempty = omitempty || option == "omitempty"
		omitzero = omitzero || option == "omitzero"
	}
	return omitempty && !omitzero && !reasonGiven(at, field)
}

// isScalar tells a number or bool, by its own name or a package type standing for one.
func isScalar(at reference, expr ast.Expr) bool {
	ident, ok := expr.(*ast.Ident)
	if !ok {
		return false
	}
	if scalars[ident.Name] {
		return true
	}
	for _, declared := range at.in.types[ident.Name] {
		if inner, ok := declared.(*ast.Ident); ok && scalars[inner.Name] {
			return true
		}
	}
	return false
}

func reasonGiven(at reference, field *ast.Field) bool {
	line := at.in.fileSet.Position(field.Pos()).Line
	for _, group := range at.file.Comments {
		for _, comment := range group.List {
			commentLine := at.in.fileSet.Position(comment.Pos()).Line
			text := strings.TrimSpace(strings.TrimPrefix(strings.TrimPrefix(comment.Text, "//"), "/*"))
			if (commentLine == line || commentLine == line-1) && strings.HasPrefix(text, reasonMarker) {
				return true
			}
		}
	}
	if field.Doc != nil {
		for _, comment := range field.Doc.List {
			if strings.Contains(comment.Text, reasonMarker) {
				return true
			}
		}
	}
	return false
}

func fieldNames(field *ast.Field) string {
	names := []string{}
	for _, name := range field.Names {
		names = append(names, name.Name)
	}
	if len(names) == 0 {
		return "(embedded)"
	}
	return strings.Join(names, ", ")
}

func fail(format string, values ...any) {
	fmt.Fprintf(os.Stderr, format+"\n", values...)
	os.Exit(1)
}
