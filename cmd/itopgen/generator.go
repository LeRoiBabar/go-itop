package main

import (
	"bytes"
	"errors"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/printer"
	"go/token"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strconv"
	"strings"
)

const goItopImportPath = "github.com/LeRoiBabar/go-itop"

type options struct {
	file  string
	types []string
}

type entitySpec struct {
	name   string
	fields []fieldSpec
}

type fieldSpec struct {
	goName    string
	jsonName  string
	typeExpr  string
	patchExpr string
	usedPkgs  []string
}

type importSpec struct {
	alias string
	path  string
}

func generateFromDir(dir string, opts options) ([]byte, error) {
	fset := token.NewFileSet()
	pkgName, parsedFiles, err := parsePackageFiles(fset, dir)
	if err != nil {
		return nil, err
	}

	entityClasses := collectClassNameReceivers(parsedFiles)
	typeFilter := makeTypeFilter(opts.types)

	var targetNames []string
	if opts.file != "" {
		if _, ok := parsedFiles[opts.file]; !ok {
			return nil, fmt.Errorf("target file %q not found in %s", opts.file, dir)
		}
		targetNames = []string{opts.file}
	} else {
		for name := range parsedFiles {
			targetNames = append(targetNames, name)
		}
		sort.Strings(targetNames)
	}

	var entities []entitySpec
	fileImports := make(map[string]importSpec)
	for _, fname := range targetNames {
		af := parsedFiles[fname]
		collectFileImports(af, fileImports)
		entities = append(entities, extractEntities(fset, af, entityClasses, typeFilter)...)
	}

	if len(entities) == 0 {
		return nil, errors.New("itopgen: no Entity structs (implementing ClassName() string) found")
	}

	selfPkg := isSelfPackage(dir, pkgName)
	return renderCode(pkgName, selfPkg, entities, fileImports)
}

func parsePackageFiles(fset *token.FileSet, dir string) (string, map[string]*ast.File, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return "", nil, fmt.Errorf("read directory %s: %w", dir, err)
	}

	var pkgName string
	parsedFiles := make(map[string]*ast.File)
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		if !strings.HasSuffix(name, ".go") ||
			strings.HasSuffix(name, "_test.go") ||
			strings.HasSuffix(name, "_itop_gen.go") {
			continue
		}

		fullPath := filepath.Join(dir, name)
		af, err := parser.ParseFile(fset, fullPath, nil, parser.ParseComments)
		if err != nil {
			return "", nil, fmt.Errorf("parse %s: %w", fullPath, err)
		}
		if pkgName == "" {
			pkgName = af.Name.Name
		} else if pkgName != af.Name.Name {
			continue
		}
		parsedFiles[name] = af
	}

	if pkgName == "" {
		return "", nil, fmt.Errorf("no Go source files found in %s", dir)
	}
	return pkgName, parsedFiles, nil
}

func collectDirClassNameReceivers(dir string) (map[string]struct{}, error) {
	fset := token.NewFileSet()
	_, parsedFiles, err := parsePackageFiles(fset, dir)
	if err != nil {
		return nil, err
	}
	return collectClassNameReceivers(parsedFiles), nil
}

func collectClassNameReceivers(files map[string]*ast.File) map[string]struct{} {
	out := make(map[string]struct{})
	for _, af := range files {
		for _, decl := range af.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Recv == nil || fn.Name.Name != "ClassName" || len(fn.Recv.List) != 1 {
				continue
			}
			if !returnsSingleString(fn.Type) {
				continue
			}
			if recvName := receiverTypeName(fn.Recv.List[0].Type); recvName != "" {
				out[recvName] = struct{}{}
			}
		}
	}
	return out
}

func returnsSingleString(ft *ast.FuncType) bool {
	if ft.Params != nil && len(ft.Params.List) != 0 {
		return false
	}
	if ft.Results == nil || len(ft.Results.List) != 1 {
		return false
	}
	ident, ok := ft.Results.List[0].Type.(*ast.Ident)
	return ok && ident.Name == "string"
}

func receiverTypeName(expr ast.Expr) string {
	if star, ok := expr.(*ast.StarExpr); ok {
		expr = star.X
	}
	if ident, ok := expr.(*ast.Ident); ok {
		return ident.Name
	}
	return ""
}

func makeTypeFilter(types []string) map[string]struct{} {
	if len(types) == 0 {
		return nil
	}
	filter := make(map[string]struct{}, len(types))
	for _, t := range types {
		if trimmed := strings.TrimSpace(t); trimmed != "" {
			filter[trimmed] = struct{}{}
		}
	}
	return filter
}

func collectFileImports(af *ast.File, out map[string]importSpec) {
	for _, imp := range af.Imports {
		path, err := strconv.Unquote(imp.Path.Value)
		if err != nil {
			continue
		}
		var pkgIdent string
		var alias string
		if imp.Name != nil {
			alias = imp.Name.Name
			pkgIdent = alias
		} else if path == goItopImportPath {
			pkgIdent = "itop"
		} else {
			parts := strings.Split(path, "/")
			pkgIdent = parts[len(parts)-1]
		}
		if pkgIdent == "_" || pkgIdent == "." {
			continue
		}
		out[pkgIdent] = importSpec{alias: alias, path: path}
	}
}

func extractEntities(
	fset *token.FileSet,
	af *ast.File,
	entityClasses map[string]struct{},
	typeFilter map[string]struct{},
) []entitySpec {
	var entities []entitySpec
	for _, decl := range af.Decls {
		gd, ok := decl.(*ast.GenDecl)
		if !ok || gd.Tok != token.TYPE {
			continue
		}
		for _, spec := range gd.Specs {
			ts, ok := spec.(*ast.TypeSpec)
			if !ok {
				continue
			}
			st, ok := ts.Type.(*ast.StructType)
			if !ok {
				continue
			}
			name := ts.Name.Name
			if !ast.IsExported(name) {
				continue
			}
			if _, isEntity := entityClasses[name]; !isEntity {
				continue
			}
			if typeFilter != nil {
				if _, ok := typeFilter[name]; !ok {
					continue
				}
			}
			fields := extractFields(fset, st)
			if len(fields) == 0 {
				continue
			}
			entities = append(entities, entitySpec{name: name, fields: fields})
		}
	}
	return entities
}

func extractFields(fset *token.FileSet, st *ast.StructType) []fieldSpec {
	var fields []fieldSpec
	if st.Fields == nil {
		return nil
	}
	for _, f := range st.Fields.List {
		if len(f.Names) == 0 {
			continue
		}
		jsonName, skip := parseJSONTag(f.Tag)
		if skip {
			continue
		}

		typeStr := formatExpr(fset, f.Type)
		patchStr := patchTypeExpr(f.Type, typeStr)
		usedPkgs := collectSelectorPackages(f.Type)

		for _, ident := range f.Names {
			if !ast.IsExported(ident.Name) {
				continue
			}
			effectiveJSON := jsonName
			if effectiveJSON == "" {
				effectiveJSON = ident.Name
			}
			fields = append(fields, fieldSpec{
				goName:    ident.Name,
				jsonName:  effectiveJSON,
				typeExpr:  typeStr,
				patchExpr: patchStr,
				usedPkgs:  usedPkgs,
			})
		}
	}
	return fields
}

func parseJSONTag(lit *ast.BasicLit) (name string, skip bool) {
	if lit == nil {
		return "", false
	}
	raw, err := strconv.Unquote(lit.Value)
	if err != nil {
		return "", false
	}
	tag := reflect.StructTag(raw).Get("json")
	if tag == "-" {
		return "", true
	}
	n, _, _ := strings.Cut(tag, ",")
	return n, false
}

func formatExpr(fset *token.FileSet, expr ast.Expr) string {
	var buf bytes.Buffer
	_ = printer.Fprint(&buf, fset, expr)
	return buf.String()
}

func patchTypeExpr(expr ast.Expr, typeStr string) string {
	switch expr.(type) {
	case *ast.StarExpr, *ast.ArrayType, *ast.MapType:
		return typeStr
	default:
		return "*" + typeStr
	}
}

func collectSelectorPackages(expr ast.Expr) []string {
	var pkgs []string
	ast.Inspect(expr, func(n ast.Node) bool {
		sel, ok := n.(*ast.SelectorExpr)
		if !ok {
			return true
		}
		if ident, ok := sel.X.(*ast.Ident); ok {
			pkgs = append(pkgs, ident.Name)
		}
		return true
	})
	return pkgs
}

func isSelfPackage(dir, pkgName string) bool {
	if pkgName != "itop" || strings.TrimSpace(dir) == "" {
		return false
	}
	absDir, err := filepath.Abs(dir)
	if err != nil {
		return false
	}
	modPath, ok := readModulePath(filepath.Join(absDir, "go.mod"))
	return ok && modPath == goItopImportPath
}

func readModulePath(goModPath string) (string, bool) {
	data, err := os.ReadFile(goModPath)
	if err != nil {
		return "", false
	}
	for _, line := range strings.Split(string(data), "\n") {
		if idx := strings.Index(line, "//"); idx >= 0 {
			line = line[:idx]
		}
		fields := strings.Fields(line)
		if len(fields) >= 2 && fields[0] == "module" {
			mod := fields[1]
			if unquoted, err := strconv.Unquote(mod); err == nil {
				mod = unquoted
			}
			return mod, true
		}
	}
	return "", false
}

func resolveItopImport(neededImports, availableImports map[string]importSpec) string {
	var existingIdents []string
	for ident, imp := range neededImports {
		if imp.path == goItopImportPath {
			existingIdents = append(existingIdents, ident)
		}
	}
	if len(existingIdents) > 0 {
		sort.Strings(existingIdents)
		return existingIdents[0] + "."
	}

	var availableIdents []string
	for ident, imp := range availableImports {
		if imp.path == goItopImportPath {
			if _, taken := neededImports[ident]; !taken {
				availableIdents = append(availableIdents, ident)
			}
		}
	}
	if len(availableIdents) > 0 {
		sort.Strings(availableIdents)
		ident := availableIdents[0]
		neededImports[ident] = availableImports[ident]
		return ident + "."
	}

	if _, taken := neededImports["itop"]; !taken {
		neededImports["itop"] = importSpec{path: goItopImportPath}
		return "itop."
	}

	alias := "goitop"
	for i := 2; ; i++ {
		if _, taken := neededImports[alias]; !taken {
			neededImports[alias] = importSpec{alias: alias, path: goItopImportPath}
			return alias + "."
		}
		alias = fmt.Sprintf("goitop%d", i)
	}
}

func renderCode(pkgName string, selfPkg bool, entities []entitySpec, availableImports map[string]importSpec) ([]byte, error) {
	var buf bytes.Buffer
	buf.WriteString("// Code generated by itopgen. DO NOT EDIT.\n\n")
	fmt.Fprintf(&buf, "package %s\n\n", pkgName)

	neededImports := make(map[string]importSpec)
	for _, ent := range entities {
		for _, f := range ent.fields {
			for _, p := range f.usedPkgs {
				if imp, ok := availableImports[p]; ok {
					neededImports[p] = imp
				}
			}
		}
	}

	itopPrefix := ""
	if !selfPkg {
		itopPrefix = resolveItopImport(neededImports, availableImports)
	}

	if len(neededImports) > 0 {
		paths := make([]importSpec, 0, len(neededImports))
		for _, imp := range neededImports {
			paths = append(paths, imp)
		}
		sort.Slice(paths, func(i, j int) bool {
			return paths[i].path < paths[j].path
		})

		buf.WriteString("import (\n")
		for _, imp := range paths {
			if imp.alias != "" {
				fmt.Fprintf(&buf, "\t%s %q\n", imp.alias, imp.path)
			} else {
				fmt.Fprintf(&buf, "\t%q\n", imp.path)
			}
		}
		buf.WriteString(")\n\n")
	}

	for _, ent := range entities {
		fmt.Fprintf(&buf, "// %sPatch defines optional pointer fields for partial %s updates.\n", ent.name, ent.name)
		fmt.Fprintf(&buf, "type %sPatch struct {\n", ent.name)
		for _, f := range ent.fields {
			fmt.Fprintf(&buf, "\t%s %s `json:\"%s,omitempty\"`\n", f.goName, f.patchExpr, f.jsonName)
		}
		buf.WriteString("}\n\n")

		fmt.Fprintf(&buf, "// %sFields provides compile-time checked field descriptors for %s.\n", ent.name, ent.name)
		fmt.Fprintf(&buf, "var %sFields = struct {\n", ent.name)
		for _, f := range ent.fields {
			fmt.Fprintf(&buf, "\t%s %sField[%s, %s]\n", f.goName, itopPrefix, ent.name, f.typeExpr)
		}
		buf.WriteString("}{\n")
		for _, f := range ent.fields {
			fmt.Fprintf(&buf, "\t%s: %sNewField[%s, %s](%q),\n", f.goName, itopPrefix, ent.name, f.typeExpr, f.jsonName)
		}
		buf.WriteString("}\n\n")
	}

	formatted, err := format.Source(buf.Bytes())
	if err != nil {
		return nil, fmt.Errorf("format generated source: %w\n%s", err, buf.String())
	}
	return formatted, nil
}
