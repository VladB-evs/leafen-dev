// Command check-dropped-reads fails when a database read's error is dropped
// with a blank identifier, or kept but folded into "none": tested together
// with what the read found, so a failed read takes the same way as a row
// that isn't there (folded.go). Either leaves its result empty both when
// nothing is there and when the read failed — a database another connection
// held for a moment read as "no such page", "no permission", "nothing to
// delete" — so the caller decided on what it never saw (2026-11-28: an
// outside review of the 0.2.0 sources counted over a hundred).
//
// A read goes through the read boundary instead (db_read.go: it tells a
// missing row from a failed read and tries a briefly busy database again
// before failing), or keeps its error and decides on it — sends it up, or
// answers a refusal only when the database didn't fail (storageFailure,
// refusedUnlessStorage). Where an empty result is right whatever the reason
// — a name shown beside a line, a count in a log, the narrower side of a
// check — the line says why with a comment that starts "dropped read:", on
// the line itself or the one above.
//
// A read is a query's Row, One, All, Column or Rows; a Scan; database/sql's
// Query and QueryRow; a record lookup (Find…, Count…, TableColumns …); and
// any function of the package returning an error whose own body reads and
// never writes. Dropping it is a blank identifier where its error goes, or
// calling it as a statement.
//
//	go run ./scripts/check-dropped-reads
package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

var sources = []string{"internal/app", "organization"}

// reasonMarker opens the comment that says why a dropped read is safe.
const reasonMarker = "dropped read:"

// queryReads are a query's methods that read its rows.
var queryReads = map[string]bool{"Row": true, "One": true, "All": true, "Column": true, "Rows": true}

// queryBuilders are the calls that start a query a read method may end.
var queryBuilders = map[string]bool{
	"NewQuery": true, "Select": true, "From": true, "Build": true, "Bind": true, "Where": true,
	"AndWhere": true, "OrderBy": true, "Limit": true, "RecordQuery": true, "CollectionQuery": true,
}

// sqlReads are database/sql's reads.
var sqlReads = map[string]bool{"Query": true, "QueryContext": true}

// lookups are PocketBase's record and table lookups.
var lookups = regexp.MustCompile(`^(Find[A-Z]|Count[A-Z]|TableColumns$|TableInfo$|TableIndexes$)`)

// notLookups are Find… methods that read no database: a regular
// expression's (regexp's and regexp2's), which search text, and a request's
// uploaded files.
var notLookups = regexp.MustCompile(`^(Find(All)?(String|Index|Submatch|Reader|Runes|Next)|FindUploadedFiles$)`)

// writes are calls that change the database: a function that makes one is
// not a read, whatever else it reads.
var writes = map[string]bool{
	"Execute": true, "Exec": true, "ExecContext": true, "Insert": true, "Upsert": true, "Update": true,
	"Delete": true, "Save": true, "SaveNoValidate": true, "SaveWithContext": true,
	"SaveNoValidateWithContext": true, "RunInTransaction": true, "CreateTable": true, "DropTable": true,
	"Truncate": true,
}

// commonMethods are method names the standard library's types share with
// the package's own (an error's Error, a builder's WriteString, a timer's
// Stop): a call of one is taken for none of the package's methods.
var commonMethods = map[string]bool{
	"Error": true, "String": true, "Write": true, "WriteString": true, "WriteByte": true, "WriteRune": true,
	"Read": true, "Close": true, "Stop": true, "Reset": true, "Lock": true, "Unlock": true, "RLock": true,
	"RUnlock": true, "Load": true, "Store": true, "LoadOrStore": true, "Delete": true, "Range": true,
	"Get": true, "Set": true, "Add": true, "Del": true, "Done": true, "Wait": true, "Err": true, "Next": true,
	"Len": true, "Flush": true, "Unwrap": true, "Is": true, "As": true, "Value": true, "Bytes": true,
	"Sum": true, "Seek": true, "Sync": true, "Name": true, "Cancel": true, "Encode": true, "Decode": true,
	"MatchString": true, "ReplaceAllString": true,
}

type function struct {
	name   string
	method bool
	errs   bool // its last result is an error
	body   *ast.BlockStmt
}

type set struct {
	imports   map[string]bool
	functions map[string][]*function
	methods   map[string][]*function
	reading   map[*function]bool
	writing   map[*function]bool
}

func main() {
	problems := []string{}
	for _, source := range sources {
		problems = append(problems, checkPackage(source)...)
	}
	if len(problems) > 0 {
		fail("Database reads whose error is dropped read as \"nothing there\" when the read failed — read through the read boundary (db_read.go) or keep the error; where empty is right whatever the cause, say why in a %q comment on the line (scripts/check-dropped-reads):\n%s", reasonMarker, strings.Join(problems, "\n"))
	}
	fmt.Println("No database read drops its error.")
}

func checkPackage(source string) []string {
	paths, err := filepath.Glob(filepath.Join(source, "*.go"))
	if err != nil || len(paths) == 0 {
		fail("no Go source in %s", source)
	}
	sort.Strings(paths)
	fileSet := token.NewFileSet()
	files := []*ast.File{}
	known := &set{
		imports:   map[string]bool{},
		functions: map[string][]*function{},
		methods:   map[string][]*function{},
		reading:   map[*function]bool{},
		writing:   map[*function]bool{},
	}
	all := []*function{}
	for _, path := range paths {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(fileSet, path, nil, parser.ParseComments)
		if err != nil {
			fail("%v", err)
		}
		files = append(files, file)
		for _, imported := range file.Imports {
			name := strings.Trim(imported.Path.Value, `"`)
			name = name[strings.LastIndex(name, "/")+1:]
			if imported.Name != nil {
				name = imported.Name.Name
			}
			known.imports[name] = true
		}
		for _, declaration := range file.Decls {
			declared, ok := declaration.(*ast.FuncDecl)
			if !ok || declared.Body == nil {
				continue
			}
			each := &function{name: declared.Name.Name, method: declared.Recv != nil, errs: lastIsError(declared.Type), body: declared.Body}
			all = append(all, each)
			if each.method {
				known.methods[each.name] = append(known.methods[each.name], each)
			} else {
				known.functions[each.name] = append(known.functions[each.name], each)
			}
		}
	}
	known.settle(all)
	problems := []string{}
	for _, file := range files {
		reasons := reasonLines(fileSet, file)
		ast.Inspect(file, func(node ast.Node) bool {
			statement, ok := node.(ast.Stmt)
			if !ok {
				return true
			}
			call, dropped := droppedCall(statement)
			if !dropped || !known.reads(call) {
				return true
			}
			start, end := fileSet.Position(statement.Pos()).Line, fileSet.Position(statement.End()).Line
			for line := start - 1; line <= end; line++ {
				if reasons[line] {
					return true
				}
			}
			problems = append(problems, fmt.Sprintf("%s: %s", fileSet.Position(statement.Pos()), firstLine(fileSet, file, statement)))
			return true
		})
		for _, each := range known.foldedReads(file) {
			start, end := fileSet.Position(each.node.Pos()).Line, fileSet.Position(each.head()).Line
			if !covered(reasons, start, end) {
				problems = append(problems, fmt.Sprintf("%s: %s (folded: %s)", fileSet.Position(each.node.Pos()), firstLine(fileSet, file, each.node), each.shape))
			}
		}
	}
	return problems
}

// settle marks which functions read and which write, through the functions
// they call, until nothing changes.
func (known *set) settle(all []*function) {
	for changed := true; changed; {
		changed = false
		for _, each := range all {
			reads, writes := known.direct(each.body)
			if reads && !known.reading[each] {
				known.reading[each], changed = true, true
			}
			if writes && !known.writing[each] {
				known.writing[each], changed = true, true
			}
		}
	}
}

// direct is whether a body reads, and whether it writes, by its own calls or
// the package's functions it calls (closures included: what they do, the body
// does when it calls them). A method is known by its name alone, the same way
// reads knows a flagged call: a call of it reads only when every method so
// named reads — one type's set reaching the database does not make every
// caller of another type's set a read — and writes when any of them writes.
func (known *set) direct(body *ast.BlockStmt) (reads, writes bool) {
	ast.Inspect(body, func(node ast.Node) bool {
		call, ok := node.(*ast.CallExpr)
		if !ok {
			return true
		}
		if isWrite(call) {
			writes = true
		}
		if known.directRead(call) {
			reads = true
		}
		callees := known.callees(call)
		every := len(callees) > 0
		for _, callee := range callees {
			if !known.reading[callee] {
				every = false
			}
			if known.writing[callee] {
				writes = true
			}
		}
		if every {
			reads = true
		}
		return true
	})
	return reads, writes
}

// reads is whether a call is a read: one of the database's own, or a function
// of the package that returns an error, reads and never writes.
func (known *set) reads(call *ast.CallExpr) bool {
	if known.directRead(call) {
		return true
	}
	callees := known.callees(call)
	if len(callees) == 0 {
		return false
	}
	// A method is known by its name alone: it reads only when every method so
	// named does.
	for _, callee := range callees {
		if !callee.errs || !known.reading[callee] || known.writing[callee] {
			return false
		}
	}
	return true
}

func (known *set) directRead(call *ast.CallExpr) bool {
	selector, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	name := selector.Sel.Name
	switch {
	case queryReads[name]:
		return chainHas(selector.X, queryBuilders)
	case name == "Scan":
		return !known.isPackage(selector.X)
	case sqlReads[name], name == "QueryRow", name == "QueryRowContext":
		return !known.isPackage(selector.X)
	case lookups.MatchString(name):
		return !known.isPackage(selector.X) && !notLookups.MatchString(name)
	}
	return false
}

// callees are the package's functions a call may call: a function by its
// name, a method by its name on any value that isn't a package.
func (known *set) callees(call *ast.CallExpr) []*function {
	fun := call.Fun
	if index, ok := fun.(*ast.IndexExpr); ok {
		fun = index.X
	}
	if index, ok := fun.(*ast.IndexListExpr); ok {
		fun = index.X
	}
	switch called := fun.(type) {
	case *ast.Ident:
		if called.Obj != nil && called.Obj.Kind != ast.Fun {
			return nil
		}
		return known.functions[called.Name]
	case *ast.SelectorExpr:
		if known.isPackage(called.X) || commonMethods[called.Sel.Name] {
			return nil
		}
		return known.methods[called.Sel.Name]
	}
	return nil
}

func (known *set) isPackage(expression ast.Expr) bool {
	ident, ok := expression.(*ast.Ident)
	return ok && ident.Obj == nil && known.imports[ident.Name]
}

func isWrite(call *ast.CallExpr) bool {
	selector, ok := call.Fun.(*ast.SelectorExpr)
	return ok && writes[selector.Sel.Name]
}

// chainHas is whether a chain of calls holds one of names.
func chainHas(expression ast.Expr, names map[string]bool) bool {
	for {
		switch typed := expression.(type) {
		case *ast.CallExpr:
			if selector, ok := typed.Fun.(*ast.SelectorExpr); ok {
				if names[selector.Sel.Name] {
					return true
				}
				expression = selector.X
				continue
			}
			return false
		case *ast.SelectorExpr:
			expression = typed.X
		case *ast.ParenExpr:
			expression = typed.X
		case *ast.Ident:
			// A query kept in a variable.
			return strings.Contains(strings.ToLower(typed.Name), "query")
		default:
			return false
		}
	}
}

// droppedCall is the call whose error a statement drops: a blank identifier
// last on the left of a single call, or a call made as a statement.
func droppedCall(statement ast.Stmt) (*ast.CallExpr, bool) {
	switch typed := statement.(type) {
	case *ast.AssignStmt:
		if len(typed.Rhs) != 1 || len(typed.Lhs) == 0 {
			return nil, false
		}
		call, ok := unparen(typed.Rhs[0]).(*ast.CallExpr)
		if !ok {
			return nil, false
		}
		last, ok := typed.Lhs[len(typed.Lhs)-1].(*ast.Ident)
		return call, ok && last.Name == "_"
	case *ast.ExprStmt:
		call, ok := unparen(typed.X).(*ast.CallExpr)
		return call, ok
	}
	return nil, false
}

func lastIsError(kind *ast.FuncType) bool {
	if kind.Results == nil || len(kind.Results.List) == 0 {
		return false
	}
	last, ok := kind.Results.List[len(kind.Results.List)-1].Type.(*ast.Ident)
	return ok && last.Name == "error"
}

// reasonLines are the lines a comment saying "dropped read:" covers, from
// its first line to its last.
func reasonLines(fileSet *token.FileSet, file *ast.File) map[int]bool {
	lines := map[int]bool{}
	for _, group := range file.Comments {
		if !strings.Contains(group.Text(), reasonMarker) {
			continue
		}
		for line := fileSet.Position(group.Pos()).Line; line <= fileSet.Position(group.End()).Line; line++ {
			lines[line] = true
		}
	}
	return lines
}

func firstLine(fileSet *token.FileSet, file *ast.File, node ast.Node) string {
	source, err := os.ReadFile(fileSet.Position(file.Pos()).Filename)
	if err != nil {
		return ""
	}
	start, end := fileSet.Position(node.Pos()).Offset, fileSet.Position(node.End()).Offset
	text := string(source[start:end])
	if newline := strings.IndexByte(text, '\n'); newline >= 0 {
		text = text[:newline]
	}
	return strings.TrimSpace(text)
}

func unparen(expression ast.Expr) ast.Expr {
	for {
		paren, ok := expression.(*ast.ParenExpr)
		if !ok {
			return expression
		}
		expression = paren.X
	}
}

func fail(format string, values ...any) {
	fmt.Fprintf(os.Stderr, format+"\n", values...)
	os.Exit(1)
}
