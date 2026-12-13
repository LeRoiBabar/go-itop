package main

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"sort"
	"strconv"
	"strings"
)

type textEdit struct {
	start int
	end   int
	text  string
}

type structMergePlan struct {
	structName    string
	closingOffset int
	addAttrs      []AttributeSchema
	addClassName  bool
	className     string
}

type mergePlan struct {
	structUpdates []structMergePlan
	newClasses    []ClassSchema
	needsJSON     bool
	needsItop     bool
}

// mergeEntitiesSource merges remotely introspected iTop classes into an existing Go file.
// Existing structs keep their fields, types, tags, and comments; only missing JSON attributes
// are appended, while unseen classes are added at the end of the file.
func mergeEntitiesSource(
	existingSrc []byte,
	filePath, pkgName string,
	explicitPkg, selfPkg bool,
	classes []ClassSchema,
	knownReceivers map[string]struct{},
) ([]byte, error) {
	if len(bytes.TrimSpace(existingSrc)) == 0 {
		return renderEntities(pkgName, selfPkg, classes)
	}

	fset := token.NewFileSet()
	af, err := parser.ParseFile(fset, filePath, existingSrc, parser.ParseComments)
	if err != nil {
		return nil, fmt.Errorf("itopgen: parse existing %s: %w", filePath, err)
	}
	if explicitPkg && af.Name.Name != pkgName {
		return nil, fmt.Errorf("itopgen: existing file %s declares package %q, does not match -pkg %q", filePath, af.Name.Name, pkgName)
	}

	index := indexExistingFile(af, knownReceivers)

	plan, err := buildMergePlan(fset, af, filePath, selfPkg, classes, index)
	if err != nil {
		return nil, err
	}

	if len(plan.structUpdates) == 0 && len(plan.newClasses) == 0 {
		return existingSrc, nil
	}

	jsonPrefix, itopPrefix, newImports := resolveMergeImports(af, selfPkg, plan.needsJSON, plan.needsItop)

	var edits []textEdit
	if len(newImports) > 0 {
		edits = append(edits, buildImportEdits(fset, af, existingSrc, newImports)...)
	}
	for _, upd := range plan.structUpdates {
		if len(upd.addAttrs) == 0 {
			continue
		}
		var fieldBuf bytes.Buffer
		if upd.closingOffset > 0 && existingSrc[upd.closingOffset-1] != '\n' {
			fieldBuf.WriteByte('\n')
		}
		for _, attr := range upd.addAttrs {
			writeAttributeField(&fieldBuf, attr.GoName, attr.JSONName, attr.Kind, itopPrefix, jsonPrefix)
		}
		edits = append(edits, textEdit{
			start: upd.closingOffset,
			end:   upd.closingOffset,
			text:  fieldBuf.String(),
		})
	}

	merged := applyTextEdits(existingSrc, edits)

	var tailBuf bytes.Buffer
	for _, upd := range plan.structUpdates {
		if upd.addClassName {
			writeClassNameMethod(&tailBuf, upd.structName, upd.className)
		}
	}
	for _, cls := range plan.newClasses {
		writeEntityDecl(&tailBuf, cls, itopPrefix, jsonPrefix)
	}

	if tailBuf.Len() > 0 {
		merged = appendTailDecls(merged, tailBuf.Bytes())
	}

	formatted, err := format.Source(merged)
	if err != nil {
		return nil, fmt.Errorf("itopgen: format merged %s: %w\n%s", filePath, err, string(merged))
	}
	return formatted, nil
}

type existingFileIndex struct {
	types             map[string]*ast.TypeSpec
	classNameToStruct map[string]string
	receivers         map[string]struct{}
}

func indexExistingFile(af *ast.File, knownReceivers map[string]struct{}) existingFileIndex {
	idx := existingFileIndex{
		types:             make(map[string]*ast.TypeSpec),
		classNameToStruct: make(map[string]string),
		receivers:         make(map[string]struct{}, len(knownReceivers)),
	}
	for recv := range knownReceivers {
		idx.receivers[recv] = struct{}{}
	}

	for _, decl := range af.Decls {
		switch d := decl.(type) {
		case *ast.GenDecl:
			if d.Tok != token.TYPE {
				continue
			}
			for _, spec := range d.Specs {
				if ts, ok := spec.(*ast.TypeSpec); ok {
					idx.types[ts.Name.Name] = ts
				}
			}
		case *ast.FuncDecl:
			if d.Recv == nil || d.Name.Name != "ClassName" || len(d.Recv.List) != 1 || !returnsSingleString(d.Type) {
				continue
			}
			recv := receiverTypeName(d.Recv.List[0].Type)
			if recv == "" {
				continue
			}
			idx.receivers[recv] = struct{}{}
			if clsName, ok := extractStringReturn(d); ok {
				idx.classNameToStruct[clsName] = recv
			}
		}
	}
	return idx
}

func extractStringReturn(fn *ast.FuncDecl) (string, bool) {
	if fn.Body == nil || len(fn.Body.List) != 1 {
		return "", false
	}
	ret, ok := fn.Body.List[0].(*ast.ReturnStmt)
	if !ok || len(ret.Results) != 1 {
		return "", false
	}
	lit, ok := ret.Results[0].(*ast.BasicLit)
	if !ok || lit.Kind != token.STRING {
		return "", false
	}
	val, err := strconv.Unquote(lit.Value)
	if err != nil {
		return "", false
	}
	return val, true
}

func buildMergePlan(
	fset *token.FileSet,
	af *ast.File,
	filePath string,
	selfPkg bool,
	classes []ClassSchema,
	idx existingFileIndex,
) (mergePlan, error) {
	var plan mergePlan

	for _, cls := range classes {
		targetName := cls.GoName
		if mapped, ok := idx.classNameToStruct[cls.ClassName]; ok {
			targetName = mapped
		}

		ts, exists := idx.types[targetName]
		if !exists {
			plan.newClasses = append(plan.newClasses, cls)
			j, i := requiredEntityImports([]ClassSchema{cls}, selfPkg)
			plan.needsJSON = plan.needsJSON || j
			plan.needsItop = plan.needsItop || i
			continue
		}

		st, ok := ts.Type.(*ast.StructType)
		if !ok {
			return mergePlan{}, fmt.Errorf("itopgen: symbol %s in %s is not a struct", targetName, filePath)
		}

		existingJSON, existingGoNames := collectStructFieldKeys(st)
		var addAttrs []AttributeSchema
		for _, attr := range cls.Attributes {
			if _, seen := existingJSON[attr.JSONName]; seen {
				continue
			}
			goName := disambiguateFieldName(attr.GoName, existingGoNames)
			existingGoNames[goName] = struct{}{}
			existingJSON[attr.JSONName] = struct{}{}

			attrCopy := attr
			attrCopy.GoName = goName
			addAttrs = append(addAttrs, attrCopy)

			if attrCopy.Kind == KindRaw {
				plan.needsJSON = true
			}
			if attrCopy.Kind == KindInt && !selfPkg {
				plan.needsItop = true
			}
		}

		_, hasClassName := idx.receivers[targetName]
		if len(addAttrs) > 0 || !hasClassName {
			plan.structUpdates = append(plan.structUpdates, structMergePlan{
				structName:    targetName,
				closingOffset: fset.Position(st.Fields.Closing).Offset,
				addAttrs:      addAttrs,
				addClassName:  !hasClassName,
				className:     cls.ClassName,
			})
		}
	}

	return plan, nil
}

func collectStructFieldKeys(st *ast.StructType) (jsonNames, goNames map[string]struct{}) {
	jsonNames = make(map[string]struct{})
	goNames = make(map[string]struct{})
	if st.Fields == nil {
		return jsonNames, goNames
	}

	for _, f := range st.Fields.List {
		if len(f.Names) == 0 {
			if name := embeddedFieldName(f.Type); name != "" {
				goNames[name] = struct{}{}
			}
			continue
		}
		tagJSON, skip := parseJSONTag(f.Tag)
		for _, ident := range f.Names {
			goNames[ident.Name] = struct{}{}
			if skip {
				continue
			}
			effectiveJSON := tagJSON
			if effectiveJSON == "" {
				effectiveJSON = ident.Name
			}
			jsonNames[effectiveJSON] = struct{}{}
		}
	}
	return jsonNames, goNames
}

func embeddedFieldName(expr ast.Expr) string {
	if star, ok := expr.(*ast.StarExpr); ok {
		expr = star.X
	}
	switch e := expr.(type) {
	case *ast.Ident:
		return e.Name
	case *ast.SelectorExpr:
		return e.Sel.Name
	default:
		return ""
	}
}

func disambiguateFieldName(base string, used map[string]struct{}) string {
	if _, taken := used[base]; !taken {
		return base
	}
	for i := 2; ; i++ {
		candidate := fmt.Sprintf("%s%d", base, i)
		if _, taken := used[candidate]; !taken {
			return candidate
		}
	}
}

func resolveMergeImports(af *ast.File, selfPkg, needsJSON, needsItop bool) (jsonPrefix, itopPrefix string, toAdd []importSpec) {
	usedIdents := make(map[string]struct{})
	pathToIdent := make(map[string]string)

	for _, imp := range af.Imports {
		path, err := strconv.Unquote(imp.Path.Value)
		if err != nil {
			continue
		}
		var ident string
		if imp.Name != nil {
			ident = imp.Name.Name
		} else if path == goItopImportPath {
			ident = "itop"
		} else {
			parts := strings.Split(path, "/")
			ident = parts[len(parts)-1]
		}
		if ident == "_" {
			continue
		}
		if ident == "." {
			pathToIdent[path] = ""
			continue
		}
		usedIdents[ident] = struct{}{}
		pathToIdent[path] = ident
	}

	jsonPrefix = "json."
	if needsJSON {
		if ident, ok := pathToIdent["encoding/json"]; ok {
			if ident == "" {
				jsonPrefix = ""
			} else {
				jsonPrefix = ident + "."
			}
		} else {
			ident := pickAvailableIdent(usedIdents, "json", "stdjson")
			usedIdents[ident] = struct{}{}
			alias := ""
			if ident != "json" {
				alias = ident
			}
			toAdd = append(toAdd, importSpec{alias: alias, path: "encoding/json"})
			jsonPrefix = ident + "."
		}
	}

	if !selfPkg {
		itopPrefix = "itop."
		if needsItop {
			if ident, ok := pathToIdent[goItopImportPath]; ok {
				if ident == "" {
					itopPrefix = ""
				} else {
					itopPrefix = ident + "."
				}
			} else {
				ident := pickAvailableIdent(usedIdents, "itop", "goitop")
				usedIdents[ident] = struct{}{}
				alias := ""
				if ident != "itop" {
					alias = ident
				}
				toAdd = append(toAdd, importSpec{alias: alias, path: goItopImportPath})
				itopPrefix = ident + "."
			}
		}
	}

	sort.Slice(toAdd, func(i, j int) bool {
		return toAdd[i].path < toAdd[j].path
	})
	return jsonPrefix, itopPrefix, toAdd
}

func pickAvailableIdent(used map[string]struct{}, preferred, fallback string) string {
	if _, taken := used[preferred]; !taken {
		return preferred
	}
	if _, taken := used[fallback]; !taken {
		return fallback
	}
	for i := 2; ; i++ {
		candidate := fmt.Sprintf("%s%d", fallback, i)
		if _, taken := used[candidate]; !taken {
			return candidate
		}
	}
}

func buildImportEdits(fset *token.FileSet, af *ast.File, src []byte, newImports []importSpec) []textEdit {
	var linesBuf bytes.Buffer
	for _, imp := range newImports {
		if imp.alias != "" {
			fmt.Fprintf(&linesBuf, "\t%s %q\n", imp.alias, imp.path)
		} else {
			fmt.Fprintf(&linesBuf, "\t%q\n", imp.path)
		}
	}
	importLines := linesBuf.String()

	var lastImportDecl *ast.GenDecl
	for _, decl := range af.Decls {
		if gd, ok := decl.(*ast.GenDecl); ok && gd.Tok == token.IMPORT {
			lastImportDecl = gd
		}
	}

	if lastImportDecl == nil {
		insertAt := lineEndOffset(src, fset.Position(af.Name.End()).Offset)
		return []textEdit{{
			start: insertAt,
			end:   insertAt,
			text:  "\n\nimport (\n" + importLines + ")",
		}}
	}

	if lastImportDecl.Lparen.IsValid() {
		rparenOffset := fset.Position(lastImportDecl.Rparen).Offset
		prefix := ""
		if rparenOffset > 0 && src[rparenOffset-1] != '\n' {
			prefix = "\n"
		}
		return []textEdit{{
			start: rparenOffset,
			end:   rparenOffset,
			text:  prefix + importLines,
		}}
	}

	spec := lastImportDecl.Specs[0].(*ast.ImportSpec)
	importKeywordEnd := fset.Position(lastImportDecl.TokPos).Offset + len("import")
	specStart := fset.Position(spec.Pos()).Offset
	specEnd := fset.Position(spec.End()).Offset
	if spec.Comment != nil {
		specEnd = fset.Position(spec.Comment.End()).Offset
	}

	return []textEdit{
		{
			start: importKeywordEnd,
			end:   specStart,
			text:  " (\n\t",
		},
		{
			start: specEnd,
			end:   specEnd,
			text:  "\n" + importLines + ")",
		},
	}
}

func lineEndOffset(src []byte, start int) int {
	for i := start; i < len(src); i++ {
		if src[i] == '\n' {
			return i
		}
	}
	return len(src)
}

func applyTextEdits(src []byte, edits []textEdit) []byte {
	if len(edits) == 0 {
		return src
	}
	sorted := make([]textEdit, len(edits))
	copy(sorted, edits)
	sort.Slice(sorted, func(i, j int) bool {
		if sorted[i].start != sorted[j].start {
			return sorted[i].start > sorted[j].start
		}
		return sorted[i].end > sorted[j].end
	})

	out := make([]byte, len(src))
	copy(out, src)
	for _, ed := range sorted {
		next := make([]byte, 0, len(out)-(ed.end-ed.start)+len(ed.text))
		next = append(next, out[:ed.start]...)
		next = append(next, ed.text...)
		next = append(next, out[ed.end:]...)
		out = next
	}
	return out
}

func appendTailDecls(src, tail []byte) []byte {
	trimmed := bytes.TrimRight(src, " \t\r\n")
	var out bytes.Buffer
	out.Write(trimmed)
	out.WriteString("\n\n")
	out.Write(tail)
	return out.Bytes()
}
