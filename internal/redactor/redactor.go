// Package redactor removes common secrets from text before it is written
// to the on-screen log or persisted to the SQLite session dump.
package redactor

import (
	"regexp"
	"strings"
)

// Pattern describes a single secret-detection rule.
type Pattern struct {
	Name  string
	Regex *regexp.Regexp
	Repl  string // replacement template; "***" by default
}

// Default patterns cover common API key formats, bearer tokens, and
// generic password pairs (the README's documented redaction surface).
// More specific families (anthropic, github_pat) run before the generic
// sk-/ghp_ rules so their markers survive. Patterns anchor on a word
// boundary so text like "flask-2024…" or "disk-…" is never mangled.
var defaults = []Pattern{
	{
		Name:  "anthropic_key",
		Regex: regexp.MustCompile(`\bsk-ant-[A-Za-z0-9-]{20,}`),
		Repl:  "sk-ant-***",
	},
	{
		Name:  "openai_key",
		Regex: regexp.MustCompile(`\bsk-[A-Za-z0-9_-]{16,}`),
		Repl:  "sk-***",
	},
	{
		Name:  "bearer",
		Regex: regexp.MustCompile(`(?i)\bbearer\s+[A-Za-z0-9._\-]{16,}`),
		Repl:  "Bearer ***",
	},
	{
		Name:  "github_pat",
		Regex: regexp.MustCompile(`\bgithub_pat_[A-Za-z0-9_]{20,}`),
		Repl:  "github_pat_***",
	},
	{
		Name:  "github_token",
		Regex: regexp.MustCompile(`\b(gh[pousr])_[A-Za-z0-9]{20,}`),
		Repl:  "${1}_***",
	},
	{
		Name:  "aws_access_key",
		Regex: regexp.MustCompile(`\bAKIA[0-9A-Z]{16}\b`),
		Repl:  "AKIA***",
	},
	{
		Name:  "google_api_key",
		Regex: regexp.MustCompile(`\bAIza[0-9A-Za-z\-_]{35}`),
		Repl:  "AIza***",
	},
	{
		Name:  "password_quoted",
		Regex: regexp.MustCompile(`(?i)\b(password|passwd|pwd)("?\s*[=:]\s*)"[^"]*"`),
		Repl:  `${1}${2}"***"`,
	},
	{
		Name:  "password_pair",
		Regex: regexp.MustCompile(`(?i)\b(password|passwd|pwd)("?\s*[=:]\s*)[^"\s]\S*`),
		Repl:  `${1}${2}***`,
	},
}

// Redactor holds an ordered list of patterns applied to text.
type Redactor struct {
	patterns []Pattern
}

// New returns a Redactor with the default patterns enabled.
func New() *Redactor {
	r := &Redactor{}
	r.patterns = append(r.patterns, defaults...)
	return r
}

// Add appends a custom pattern.
func (r *Redactor) Add(p Pattern) {
	r.patterns = append(r.patterns, p)
}

// Apply returns a copy of s with any matching secrets replaced.
func (r *Redactor) Apply(s string) string {
	if r == nil {
		return s
	}
	out := s
	for _, p := range r.patterns {
		out = p.Regex.ReplaceAllString(out, p.Repl)
	}
	return out
}

// MaskHeader scrubs an HTTP header value while preserving the name.
func (r *Redactor) MaskHeader(name, value string) string {
	lower := strings.ToLower(name)
	if lower == "authorization" || lower == "x-api-key" || lower == "api-key" {
		return "***"
	}
	return r.Apply(value)
}
