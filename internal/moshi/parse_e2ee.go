package moshi

import (
	"errors"
	"strings"
)

// parseE2EE reads `e2ee status`: an "e2ee: <policy>" line, then any other
// lines, kept as they are.
func parseE2EE(b []byte) (E2EE, error) {
	var e E2EE
	found := false
	for _, line := range nonBlankLines(b) {
		if policy, ok := strings.CutPrefix(line, "e2ee:"); ok && !found {
			e.Policy = strings.TrimSpace(policy)
			e.On = e.Policy == "on"
			found = true
			continue
		}
		e.Lines = append(e.Lines, line)
	}
	if !found {
		return E2EE{}, errors.New(`parse e2ee: no "e2ee:" line`)
	}
	return e, nil
}
