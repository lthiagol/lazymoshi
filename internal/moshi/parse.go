package moshi

import "strings"

// nonBlankLines returns the trimmed lines of b that are not empty.
func nonBlankLines(b []byte) []string {
	var lines []string
	for _, line := range strings.Split(string(b), "\n") {
		if line = strings.TrimSpace(line); line != "" {
			lines = append(lines, line)
		}
	}
	return lines
}
