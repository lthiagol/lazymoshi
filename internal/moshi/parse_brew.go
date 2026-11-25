package moshi

import (
	"encoding/json"
	"errors"
	"fmt"
)

// brewService is the part of `brew services info <name> --json` that says
// how the service is managed.
type brewService struct {
	registered bool
	loaded     bool
}

// parseBrewServices reads `brew services info moshi-hook --json`, a JSON
// array with one entry for the service.
func parseBrewServices(b []byte) (brewService, error) {
	var w []struct {
		Registered bool `json:"registered"`
		Loaded     bool `json:"loaded"`
	}
	if err := json.Unmarshal(b, &w); err != nil {
		return brewService{}, fmt.Errorf("parse brew services: %w", err)
	}
	if len(w) == 0 {
		return brewService{}, errors.New("parse brew services: no service in output")
	}
	return brewService{registered: w[0].Registered, loaded: w[0].Loaded}, nil
}
