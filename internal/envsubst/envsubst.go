// Package envsubst expands environment variable references in user-supplied
// config without destroying `$` characters that were never meant as variables.
package envsubst

import (
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
)

// Expand replaces `$NAME` and `${NAME}` with the value lookup returns for NAME.
// A reference lookup does not resolve is left exactly as written, and `$$` is
// a literal `$`. Missing holds the unresolved names, sorted and deduplicated.
func Expand(s string, lookup func(string) (string, bool)) (string, []string) {
	missing := map[string]struct{}{}
	out := expand(s, lookup, missing)
	return out, sortedKeys(missing)
}

// ExpandEnv is [Expand] against the process environment.
func ExpandEnv(s string) (string, []string) {
	return Expand(s, os.LookupEnv)
}

// ExpandEnvValue expands every string and map key inside v, which must be
// built from JSON-shaped values (map[string]any, []any, scalars).
func ExpandEnvValue(v any) (any, []string) {
	missing := map[string]struct{}{}
	out := expandValue(v, os.LookupEnv, missing)
	return out, sortedKeys(missing)
}

// WarnMissing tells the user which references were left untouched, so a typo
// or an unexported variable doesn't ship silently.
func WarnMissing(w io.Writer, source string, missing []string) {
	if w == nil || len(missing) == 0 {
		return
	}
	refs := make([]string, len(missing))
	for i, name := range missing {
		refs[i] = "$" + name
	}
	fmt.Fprintf(w, "warning: %s references %s, which %s not set in the environment; left as written. Use $$ for a literal $.\n",
		source, strings.Join(refs, ", "), pluralIs(len(missing)))
}

func pluralIs(n int) string {
	if n == 1 {
		return "is"
	}
	return "are"
}

func expandValue(v any, lookup func(string) (string, bool), missing map[string]struct{}) any {
	switch t := v.(type) {
	case string:
		return expand(t, lookup, missing)
	case map[string]any:
		out := make(map[string]any, len(t))
		for k, val := range t {
			out[expand(k, lookup, missing)] = expandValue(val, lookup, missing)
		}
		return out
	case []any:
		out := make([]any, len(t))
		for i, val := range t {
			out[i] = expandValue(val, lookup, missing)
		}
		return out
	default:
		return v
	}
}

func expand(s string, lookup func(string) (string, bool), missing map[string]struct{}) string {
	if !strings.Contains(s, "$") {
		return s
	}
	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(s); {
		if s[i] != '$' || i+1 >= len(s) {
			b.WriteByte(s[i])
			i++
			continue
		}
		next := s[i+1]
		switch {
		case next == '$':
			b.WriteByte('$')
			i += 2
		case next == '{':
			end := strings.IndexByte(s[i+2:], '}')
			if end < 0 || !isName(s[i+2:i+2+end]) {
				b.WriteByte('$')
				i++
				continue
			}
			name := s[i+2 : i+2+end]
			raw := s[i : i+3+end]
			b.WriteString(resolve(name, raw, lookup, missing))
			i += 3 + end
		case isNameStart(next):
			j := i + 2
			for j < len(s) && isNameChar(s[j]) {
				j++
			}
			name := s[i+1 : j]
			b.WriteString(resolve(name, s[i:j], lookup, missing))
			i = j
		default:
			b.WriteByte('$')
			i++
		}
	}
	return b.String()
}

func resolve(name, raw string, lookup func(string) (string, bool), missing map[string]struct{}) string {
	if val, ok := lookup(name); ok {
		return val
	}
	missing[name] = struct{}{}
	return raw
}

func isName(s string) bool {
	if s == "" || !isNameStart(s[0]) {
		return false
	}
	for i := 1; i < len(s); i++ {
		if !isNameChar(s[i]) {
			return false
		}
	}
	return true
}

func isNameStart(c byte) bool {
	return c == '_' || ('a' <= c && c <= 'z') || ('A' <= c && c <= 'Z')
}

func isNameChar(c byte) bool {
	return isNameStart(c) || ('0' <= c && c <= '9')
}

func sortedKeys(m map[string]struct{}) []string {
	if len(m) == 0 {
		return nil
	}
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
