package main

import (
	"context"
	"strings"
	"unicode"
)

// FieldKind represents the inferred Go field category for an iTop attribute.
type FieldKind uint8

const (
	KindString FieldKind = iota
	KindInt
	KindFloat
	KindBool
	KindRaw
)

// GoType returns the Go type expression for this FieldKind.
// When itopPrefix is non-empty (outside package itop), integer attributes use "<itopPrefix>Int".
func (k FieldKind) GoType(itopPrefix string) string {
	return k.GoTypeWithPrefixes(itopPrefix, "json.")
}

// GoTypeWithPrefixes returns the Go type expression using explicit package selector prefixes
// for go-itop and encoding/json (each including any trailing dot, or empty for dot/self imports).
func (k FieldKind) GoTypeWithPrefixes(itopPrefix, jsonPrefix string) string {
	switch k {
	case KindInt:
		return itopPrefix + "Int"
	case KindFloat:
		return "float64"
	case KindBool:
		return "bool"
	case KindRaw:
		return jsonPrefix + "RawMessage"
	default:
		return "string"
	}
}

// AttributeSchema describes a single iTop attribute mapped to a Go struct field.
type AttributeSchema struct {
	JSONName string
	GoName   string
	Kind     FieldKind
}

// ClassSchema describes an introspected iTop class and its attributes.
type ClassSchema struct {
	ClassName  string
	GoName     string
	Attributes []AttributeSchema
}

// SchemaIntrospector retrieves iTop class schemas from a backing source (Hexagonal outbound port).
type SchemaIntrospector interface {
	InspectClasses(ctx context.Context, classes []string) ([]ClassSchema, error)
}

var commonAcronyms = map[string]string{
	"id":   "ID",
	"ip":   "IP",
	"cpu":  "CPU",
	"ram":  "RAM",
	"url":  "URL",
	"uri":  "URI",
	"os":   "OS",
	"vm":   "VM",
	"ci":   "CI",
	"kw":   "KW",
	"api":  "API",
	"http": "HTTP",
	"mac":  "MAC",
	"dns":  "DNS",
	"uuid": "UUID",
}

// toGoStructName converts an iTop class name (e.g. "lnkContactToFunctionalCI")
// into a valid exported Go struct identifier.
func toGoStructName(className string) string {
	name := toGoIdentifier(className)
	if name == "" {
		return "Entity"
	}
	return name
}

// toGoIdentifier converts an iTop snake_case or camelCase identifier into an exported Go identifier.
func toGoIdentifier(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}

	parts := splitIdentTokens(raw)
	if len(parts) == 0 {
		return ""
	}

	var b strings.Builder
	for _, part := range parts {
		lower := strings.ToLower(part)
		if acr, ok := commonAcronyms[lower]; ok {
			b.WriteString(acr)
			continue
		}
		runes := []rune(part)
		runes[0] = unicode.ToUpper(runes[0])
		b.WriteString(string(runes))
	}

	res := b.String()
	if res == "" {
		return ""
	}
	first := []rune(res)[0]
	if !unicode.IsLetter(first) && first != '_' {
		res = "Field" + res
	}
	return res
}

func splitIdentTokens(s string) []string {
	var tokens []string
	var cur []rune

	flush := func() {
		if len(cur) > 0 {
			tokens = append(tokens, string(cur))
			cur = cur[:0]
		}
	}

	runes := []rune(s)
	for i, r := range runes {
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) {
			flush()
			continue
		}
		if len(cur) > 0 && unicode.IsUpper(r) {
			prev := runes[i-1]
			nextIsLower := i+1 < len(runes) && unicode.IsLower(runes[i+1])
			if unicode.IsLower(prev) || unicode.IsDigit(prev) || (unicode.IsUpper(prev) && nextIsLower) {
				flush()
			}
		}
		cur = append(cur, r)
	}
	flush()
	return tokens
}
