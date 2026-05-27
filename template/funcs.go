package template

import (
	"regexp"
	"text/template"
)

var safeNameBlacklist = map[string]string{}
var blacklist = map[string]int{}

// taken from golint @ https://github.com/golang/lint/blob/master/lint.go#L702
var commonInitialisms = map[string]bool{
	"API":   true,
	"ASCII": true,
	"CPU":   true,
	"CSS":   true,
	"DNS":   true,
	"EOF":   true,
	"GUID":  true,
	"HTML":  true,
	"HTTP":  true,
	"HTTPS": true,
	"ID":    true,
	"IP":    true,
	"JSON":  true,
	"LHS":   true,
	"QPS":   true,
	"RAM":   true,
	"RHS":   true,
	"RPC":   true,
	"SLA":   true,
	"SMTP":  true,
	"SQL":   true,
	"SSH":   true,
	"TCP":   true,
	"TLS":   true,
	"TTL":   true,
	"UDP":   true,
	"UI":    true,
	"UID":   true,
	"UUID":  true,
	"URI":   true,
	"URL":   true,
	"UTF8":  true,
	"VM":    true,
	"XML":   true,
	"XSRF":  true,
	"XSS":   true,
}

var r = regexp.MustCompile(`[^a-zA-Z0-9]`)

var funcsTemplate = template.FuncMap{
	"exported":         exported,
	"buildTags":        buildTags,
	"exportedTitle":    exportedTitle,
	"buildSafeVarName": buildSafeVarName,
}

var unexported bool

// SetUnexported variables, functions and types
func SetUnexported(e bool) { _ = "STUB: not implemented"; return }

func exported(field string) string { _ = "STUB: not implemented"; return "" }

func exportedTitle(field string) string { _ = "STUB: not implemented"; return "" }

func buildSafeVarName(path string) string { _ = "STUB: not implemented"; return "" }

// check for uppercase words

// avoid redeclaring variables
//
// _file.txt
// file.txt

func buildTags(tags string) string { _ = "STUB: not implemented"; return "" }
