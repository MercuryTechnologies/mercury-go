package mercury_test

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"net/url"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/MercuryTechnologies/mercury-go"
	"github.com/MercuryTechnologies/mercury-go/internal/apiquery"
)

const apiqueryImportPath = "github.com/MercuryTechnologies/mercury-go/internal/apiquery"

func TestURLQueryUsesRepeatArrayFormat(t *testing.T) {
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatalf("glob *.go: %v", err)
	}

	fset := token.NewFileSet()
	expectedParams := make(map[string]token.Position)
	checkedURLQuery := make(map[string]bool)

	for _, file := range files {
		if strings.HasSuffix(file, "_test.go") {
			continue
		}
		parsed, err := parser.ParseFile(fset, file, nil, 0)
		if err != nil {
			t.Fatalf("parse %s: %v", file, err)
		}

		apiqueryPkg := importName(parsed, apiqueryImportPath, "apiquery")
		urlPkg := importName(parsed, "net/url", "url")

		for _, decl := range parsed.Decls {
			switch d := decl.(type) {
			case *ast.GenDecl:
				if d.Tok != token.TYPE {
					continue
				}
				for _, spec := range d.Specs {
					ts, ok := spec.(*ast.TypeSpec)
					if !ok || !strings.HasSuffix(ts.Name.Name, "Params") {
						continue
					}
					st, ok := ts.Type.(*ast.StructType)
					if ok && hasQueryTaggedField(st) {
						expectedParams[ts.Name.Name] = fset.Position(ts.Pos())
					}
				}
			case *ast.FuncDecl:
				if d.Recv == nil || d.Name.Name != "URLQuery" {
					continue
				}
				if recvType := checkURLQueryMethod(t, fset, file, d, apiqueryPkg, urlPkg); recvType != "" {
					checkedURLQuery[recvType] = true
				}
			}
		}
	}

	if len(expectedParams) == 0 {
		t.Fatal("found no query-tagged *Params structs in root package")
	}

	paramNames := make([]string, 0, len(expectedParams))
	for name := range expectedParams {
		paramNames = append(paramNames, name)
	}
	slices.Sort(paramNames)
	for _, name := range paramNames {
		if !checkedURLQuery[name] {
			t.Errorf("%s: %s has query-tagged fields but no URLQuery() method", expectedParams[name], name)
		}
	}
}

func importName(parsed *ast.File, targetPath, defaultName string) string {
	for _, imp := range parsed.Imports {
		path, err := strconv.Unquote(imp.Path.Value)
		if err != nil || path != targetPath {
			continue
		}
		if imp.Name != nil {
			if imp.Name.Name == "_" || imp.Name.Name == "." {
				return ""
			}
			return imp.Name.Name
		}
		return defaultName
	}
	return ""
}

func hasQueryTaggedField(st *ast.StructType) bool {
	if st.Fields == nil {
		return false
	}
	for _, field := range st.Fields.List {
		if field.Tag == nil {
			continue
		}
		raw, err := strconv.Unquote(field.Tag.Value)
		if err != nil {
			continue
		}
		tag, ok := reflect.StructTag(raw).Lookup("query")
		if !ok {
			continue
		}
		name, opts, _ := strings.Cut(tag, ",")
		if name != "" && name != "-" {
			return true
		}
		if slices.Contains(strings.Split(opts, ","), "inline") {
			return true
		}
	}
	return false
}

func checkURLQueryMethod(t *testing.T, fset *token.FileSet, file string, fn *ast.FuncDecl, apiqueryPkg, urlPkg string) string {
	t.Helper()
	if len(fn.Recv.List) != 1 {
		t.Errorf("%s:%d: URLQuery has unexpected receiver list", file, fset.Position(fn.Pos()).Line)
		return ""
	}
	recvField := fn.Recv.List[0]
	var recvType string
	switch rt := recvField.Type.(type) {
	case *ast.Ident:
		recvType = rt.Name
	case *ast.StarExpr:
		if ident, ok := rt.X.(*ast.Ident); ok {
			recvType = ident.Name
		}
		t.Errorf("%s:%d: %s.URLQuery must use a value receiver so %s satisfies apiquery.Queryer", file, fset.Position(fn.Pos()).Line, recvType, recvType)
		return recvType
	default:
		t.Errorf("%s:%d: URLQuery receiver type %s is not an identifier", file, fset.Position(fn.Pos()).Line, formatExpr(fset, recvField.Type))
		return ""
	}

	failf := func(pos token.Pos, format string, args ...any) string {
		t.Helper()
		t.Errorf("%s:%d: %s.URLQuery %s", file, fset.Position(pos).Line, recvType, fmt.Sprintf(format, args...))
		return recvType
	}

	if fn.Type.Params != nil && fn.Type.Params.NumFields() != 0 {
		return failf(fn.Pos(), "must take no parameters to satisfy apiquery.Queryer")
	}
	if !returnsURLValuesAndError(fn.Type.Results, urlPkg) {
		return failf(fn.Pos(), "must return (url.Values, error) to satisfy apiquery.Queryer")
	}
	if len(recvField.Names) != 1 {
		return failf(fn.Pos(), "must name its receiver")
	}
	recvVar := recvField.Names[0].Name

	if fn.Body == nil || len(fn.Body.List) != 1 {
		return failf(fn.Pos(), "must consist of a single return apiquery.MarshalWithSettings(...) statement")
	}
	ret, ok := fn.Body.List[0].(*ast.ReturnStmt)
	if !ok || len(ret.Results) != 1 {
		return failf(fn.Pos(), "must return a single apiquery.MarshalWithSettings(...) call")
	}
	call, ok := ret.Results[0].(*ast.CallExpr)
	if !ok || !isSelector(call.Fun, apiqueryPkg, "MarshalWithSettings") || len(call.Args) != 2 {
		return failf(fn.Pos(), "must return apiquery.MarshalWithSettings(%s, apiquery.QuerySettings{...})", recvVar)
	}
	if arg0, ok := call.Args[0].(*ast.Ident); !ok || arg0.Name != recvVar {
		return failf(fn.Pos(), "must pass receiver %s to MarshalWithSettings, got %s", recvVar, formatExpr(fset, call.Args[0]))
	}
	settingsLit, ok := call.Args[1].(*ast.CompositeLit)
	if !ok || !isSelector(settingsLit.Type, apiqueryPkg, "QuerySettings") {
		return failf(fn.Pos(), "must pass an apiquery.QuerySettings composite literal, got %s", formatExpr(fset, call.Args[1]))
	}

	foundArrayFormat := false
	for _, elt := range settingsLit.Elts {
		kv, ok := elt.(*ast.KeyValueExpr)
		if !ok {
			return failf(elt.Pos(), "QuerySettings literal must use keyed fields")
		}
		key, ok := kv.Key.(*ast.Ident)
		if !ok || key.Name != "ArrayFormat" {
			continue
		}
		foundArrayFormat = true
		if !isSelector(kv.Value, apiqueryPkg, "ArrayQueryFormatRepeat") {
			return failf(kv.Pos(), "ArrayFormat = %s, want %s.ArrayQueryFormatRepeat", formatExpr(fset, kv.Value), apiqueryPkg)
		}
	}
	if !foundArrayFormat {
		return failf(settingsLit.Pos(), "does not set ArrayFormat: %s.ArrayQueryFormatRepeat", apiqueryPkg)
	}
	return recvType
}

func returnsURLValuesAndError(results *ast.FieldList, urlPkg string) bool {
	if results == nil || results.NumFields() != 2 || len(results.List) != 2 {
		return false
	}
	if !isSelector(results.List[0].Type, urlPkg, "Values") {
		return false
	}
	errIdent, ok := results.List[1].Type.(*ast.Ident)
	return ok && errIdent.Name == "error"
}

func isSelector(expr ast.Expr, pkg, name string) bool {
	if pkg == "" {
		return false
	}
	sel, ok := expr.(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != name {
		return false
	}
	ident, ok := sel.X.(*ast.Ident)
	return ok && ident.Name == pkg
}

func formatExpr(fset *token.FileSet, expr ast.Expr) string {
	var buf bytes.Buffer
	if err := format.Node(&buf, fset, expr); err != nil {
		return "<expr>"
	}
	return buf.String()
}

func TestSliceQueryParamsRepeatKeys(t *testing.T) {
	cases := []struct {
		name   string
		params apiquery.Queryer
		want   url.Values
	}{
		{
			name: "CardListParams",
			params: mercury.CardListParams{
				AccountID: []string{"acc-1", "acc-2"},
				Kind:      []string{"debit", "credit"},
				Status:    []string{"active", "frozen"},
				Type:      []string{"virtual", "physical"},
			},
			want: url.Values{
				"accountId": {"acc-1", "acc-2"},
				"kind":      {"debit", "credit"},
				"status":    {"active", "frozen"},
				"type":      {"virtual", "physical"},
			},
		},
		{
			name: "TransactionListParams",
			params: mercury.TransactionListParams{
				AccountID:        []string{"acc-1", "acc-2"},
				AccountingStatus: []string{"pending", "reviewed"},
				CardID:           []string{"card-1", "card-2"},
				Status:           []string{"pending", "sent"},
			},
			want: url.Values{
				"accountId":        {"acc-1", "acc-2"},
				"accountingStatus": {"pending", "reviewed"},
				"cardId":           {"card-1", "card-2"},
				"status":           {"pending", "sent"},
			},
		},
		{
			name: "WebhookListParams",
			params: mercury.WebhookListParams{
				Status: []string{"active", "paused"},
			},
			want: url.Values{
				"status": {"active", "paused"},
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := tc.params.URLQuery()
			if err != nil {
				t.Fatalf("URLQuery() error: %v", err)
			}
			for key, wantVals := range tc.want {
				if !reflect.DeepEqual(got[key], wantVals) {
					t.Errorf("query[%q] = %#v, want repeated keys %#v (encoded: %s)", key, got[key], wantVals, got.Encode())
				}
			}
		})
	}
}
