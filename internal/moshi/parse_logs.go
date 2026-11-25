package moshi

import "strings"

// parseLogs reads `logs -n`. A leading "# <path>" line names the log file
// and is not a log line.
func parseLogs(b []byte) ([]string, error) {
	text := strings.TrimRight(string(b), "\n")
	if text == "" {
		return nil, nil
	}
	lines := strings.Split(text, "\n")
	if strings.HasPrefix(lines[0], "# ") {
		lines = lines[1:]
	}
	return lines, nil
}
