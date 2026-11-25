package moshi

import (
	"errors"
	"fmt"
	"strings"
)

// parseVersion reads `version`, which prints "moshi-hook X.Y.Z".
func parseVersion(b []byte) (string, error) {
	lines := nonBlankLines(b)
	if len(lines) == 0 {
		return "", errors.New("parse version: empty output")
	}
	f := strings.Fields(lines[0])
	if len(f) != 2 || f[0] != "moshi-hook" {
		return "", fmt.Errorf("parse version: unexpected %q", lines[0])
	}
	return f[1], nil
}
