package gui

import (
	"regexp"
	"strings"
)

// secretMask stands in for a secret's value on screen. Its width is fixed, so
// the screen does not show how long the value is.
const secretMask = "••••••"

// secretKey matches a key name that holds a secret, case-insensitively.
const secretKey = `[\w.-]*(?:token|secret|passw(?:or)?d|api[_-]?key|private[_-]?key|auth|credential|cookie|session[_-]?key)[\w.-]*`

// secretKeyPrefix matches a secret key and the separator after it, in the forms
// the Config file shows: JSON "KEY": "value", TOML KEY = "value", YAML KEY: value,
// and env KEY=value or export KEY=value. The match ends where the value starts.
var secretKeyPrefix = regexp.MustCompile(`(?i)(?:^|[^\w.-])"?` + secretKey + `"?[ \t]*[=:][ \t]*`)

// bearerToken matches a bearer token anywhere in a line. Group 1 is the word
// Bearer and its space, kept as they are.
var bearerToken = regexp.MustCompile(`(?i)(\bbearer[ \t]+)[^\s"',;]+`)

// bearerValue matches a value that is a bearer token the bearer token rule has
// already masked, with an optional closing quote. Any other value is masked whole.
var bearerValue = regexp.MustCompile(`(?i)^bearer[ \t]+` + secretMask + `["']?$`)

// trailingComment matches the space before a YAML, TOML or env comment.
var trailingComment = regexp.MustCompile(`[ \t]+#`)

// maskSecrets returns line with each secret value replaced by secretMask: the
// value of a secret-named key, and a bearer token. The key, the punctuation and
// every other part of the line are kept. A line with no secret is returned
// unchanged.
func maskSecrets(line string) string {
	line = bearerToken.ReplaceAllString(line, "${1}"+secretMask)
	var b strings.Builder
	last := 0
	for _, m := range secretKeyPrefix.FindAllStringIndex(line, -1) {
		if m[0] < last {
			continue // inside a value already masked
		}
		jsonKey := strings.HasSuffix(strings.TrimRight(line[m[0]:m[1]], " \t=:"), `"`)
		end := m[1] + secretValueEnd(line[m[1]:], jsonKey)
		b.WriteString(line[last:m[1]])
		b.WriteString(maskValue(line[m[1]:end]))
		last = end
	}
	b.WriteString(line[last:])
	return b.String()
}

// secretValueEnd returns the length of the value at the start of s, the text
// after a secret key's separator. A quoted string ends at its closing quote, and
// a value that starts with [ or { ends at its matching bracket on the line. A bare
// value runs to the end of the line, keeping a trailing " # comment". After a JSON
// key, a bare value ends at the first , } or ].
func secretValueEnd(s string, jsonKey bool) int {
	if s == "" || s[0] == '#' {
		return 0
	}
	switch s[0] {
	case '"':
		for i := 1; i < len(s); i++ {
			switch s[i] {
			case '\\':
				i++
			case '"':
				return i + 1
			}
		}
		return len(s)
	case '\'':
		for i := 1; i < len(s); i++ {
			if s[i] != '\'' {
				continue
			}
			if i+1 < len(s) && s[i+1] == '\'' {
				i++ // '' is an escaped quote in YAML
				continue
			}
			return i + 1
		}
		return len(s)
	case '[', '{':
		depth := 0
		for i := 0; i < len(s); i++ {
			switch s[i] {
			case '"':
				for i++; i < len(s) && s[i] != '"'; i++ {
					if s[i] == '\\' {
						i++
					}
				}
			case '[', '{':
				depth++
			case ']', '}':
				depth--
				if depth == 0 {
					return i + 1
				}
			}
		}
		return len(s)
	}
	if jsonKey {
		if i := strings.IndexAny(s, ",}]"); i >= 0 {
			return len(strings.TrimRight(s[:i], " \t"))
		}
		return len(strings.TrimRight(s, " \t"))
	}
	if loc := trailingComment.FindStringIndex(s); loc != nil {
		return loc[0]
	}
	return len(strings.TrimRight(s, " \t"))
}

// maskValue hides a value, keeping its quotes. An empty value has nothing to hide,
// and a value that is a bearer token already masked by the bearer token rule is kept.
func maskValue(v string) string {
	if v == "" || v == `""` || v == "''" || bearerValue.MatchString(v) {
		return v
	}
	if q := v[:1]; q == `"` || q == "'" {
		if len(v) > 1 && strings.HasSuffix(v, q) {
			return q + secretMask + q
		}
		return q + secretMask
	}
	return secretMask
}
