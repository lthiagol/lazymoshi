package moshi

import "strings"

// noHostPairings is the whole of `host list` when nothing is paired.
const noHostPairings = "No host pairings."

// parseHostKeys reads `host list`. Each non-blank line is a key: its first
// field is the ID and the whole line is kept as Raw.
func parseHostKeys(b []byte) ([]HostKey, error) {
	var keys []HostKey
	for _, line := range nonBlankLines(b) {
		if line == noHostPairings {
			continue
		}
		keys = append(keys, HostKey{ID: strings.Fields(line)[0], Raw: line})
	}
	return keys, nil
}
