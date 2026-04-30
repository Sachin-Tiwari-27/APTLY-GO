package nodes

import (
	"encoding/json"
	"fmt"
	"strings"
)

// validateAndParse strips markdown fences and parses JSON.
// All AI responses must be validated before persistence (PRD §18).
func validateAndParse(raw string, target any) error {
	clean := strings.TrimSpace(raw)
	// Strip ```json ... ``` fences if the model returns them despite instructions
	if strings.HasPrefix(clean, "```") {
		lines := strings.Split(clean, "\n")
		if len(lines) >= 3 {
			clean = strings.Join(lines[1:len(lines)-1], "\n")
		}
	}
	if err := json.Unmarshal([]byte(clean), target); err != nil {
		return fmt.Errorf("schema validation: %w (raw: %.200s)", err, raw)
	}
	return nil
}
