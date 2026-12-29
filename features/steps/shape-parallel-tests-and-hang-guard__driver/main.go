package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

const wantProjectYAMLSHA256 = "6795cd7f1b3a5e5dc134896c4c526d052492b3c79d25860f7f62b3b39099be33"

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintf(os.Stderr, "usage: %s <repo-root> <check>\n", os.Args[0])
		os.Exit(2)
	}
	root, check := os.Args[1], os.Args[2]
	var err error
	switch check {
	case "fixture-reuse":
		err = checkFixtureReuse(root)
	case "clock-order":
		err = checkClockOrder(root)
	case "project-yaml":
		err = checkProjectYAML(root)
	default:
		err = fmt.Errorf("unknown check %q", check)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func parseFile(path string) (*ast.File, error) {
	fset := token.NewFileSet()
	return parser.ParseFile(fset, path, nil, 0)
}

func findFunc(file *ast.File, name string) *ast.FuncDecl {
	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if ok && fn.Name != nil && fn.Name.Name == name {
			return fn
		}
	}
	return nil
}

func stringLit(expr ast.Expr) (string, bool) {
	lit, ok := expr.(*ast.BasicLit)
	if !ok || lit.Kind != token.STRING {
		return "", false
	}
	s, err := strconv.Unquote(lit.Value)
	return s, err == nil
}

func callName(call *ast.CallExpr) string {
	switch fn := call.Fun.(type) {
	case *ast.Ident:
		return fn.Name
	case *ast.SelectorExpr:
		return fn.Sel.Name
	}
	return ""
}

func checkFixtureReuse(root string) error {
	path := filepath.Join(root, "shape", "helper_test.go")
	file, err := parseFile(path)
	if err != nil {
		return fmt.Errorf("parse %s: %w", path, err)
	}
	fn := findFunc(file, "newShpFxRun")
	if fn == nil || fn.Body == nil {
		return fmt.Errorf("newShpFxRun not found in %s", path)
	}
	var problems []string
	for _, stmt := range fn.Body.List {
		es, ok := stmt.(*ast.ExprStmt)
		if !ok {
			continue
		}
		call, ok := es.X.(*ast.CallExpr)
		if !ok || len(call.Args) == 0 {
			continue
		}
		sel, ok := call.Fun.(*ast.SelectorExpr)
		if !ok {
			continue
		}
		first, ok := stringLit(call.Args[0])
		if !ok {
			continue
		}
		switch sel.Sel.Name {
		case "git":
			if first == "init" || first == "add" || first == "commit" {
				problems = append(problems, fmt.Sprintf("newShpFxRun unconditionally calls git %q on every fixture", first))
			}
		case "write":
			if first == "accept.sh" {
				problems = append(problems, `newShpFxRun unconditionally writes "accept.sh" on every fixture`)
			}
		}
	}
	if len(problems) > 0 {
		return fmt.Errorf("fixture setup not shared:\n%s", strings.Join(problems, "\n"))
	}
	return nil
}

func funcUsesGlobalTraceCount(fn *ast.FuncDecl) bool {
	if fn == nil || fn.Body == nil {
		return false
	}
	readsTrace := false
	countsNewline := false
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		if n == nil {
			return false
		}
		if call, ok := n.(*ast.CallExpr); ok {
			name := callName(call)
			if name == "Join" {
				for _, arg := range call.Args {
					if s, ok := stringLit(arg); ok && s == "trace" {
						readsTrace = true
					}
				}
			}
			if name == "Count" && len(call.Args) >= 2 {
				if s, ok := stringLit(call.Args[1]); ok && s == "\n" {
					countsNewline = true
				}
			}
		}
		return true
	})
	return readsTrace && countsNewline
}

func checkClockOrder(root string) error {
	path := filepath.Join(root, "shape", "controls_time_cap_test.go")
	file, err := parseFile(path)
	if err != nil {
		return fmt.Errorf("parse %s: %w", path, err)
	}
	testFn := findFunc(file, "TestControlsTimeCapHungRunEndedAndNamed")
	if testFn == nil || testFn.Body == nil {
		return fmt.Errorf("TestControlsTimeCapHungRunEndedAndNamed not found in %s", path)
	}
	clockFn := findFunc(file, "controlsFakeClock")
	callsGlobalClock := false
	usesIsolated := false
	ast.Inspect(testFn.Body, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		switch callName(call) {
		case "controlsFakeClock":
			callsGlobalClock = true
		case "isolatedTmp":
			usesIsolated = true
		}
		return true
	})
	if callsGlobalClock && funcUsesGlobalTraceCount(clockFn) && !usesIsolated {
		return fmt.Errorf("TestControlsTimeCapHungRunEndedAndNamed calls controlsFakeClock which counts global Aux/trace newlines without isolation")
	}
	return nil
}

func checkProjectYAML(root string) error {
	path := filepath.Join(root, ".kogen", "project.yaml")
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read %s: %w", path, err)
	}
	sum := sha256.Sum256(data)
	got := hex.EncodeToString(sum[:])
	if got != wantProjectYAMLSHA256 {
		return fmt.Errorf(".kogen/project.yaml sha256 got %s, want %s", got, wantProjectYAMLSHA256)
	}
	return nil
}
