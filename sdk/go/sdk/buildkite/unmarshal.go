package buildkite

import (
	"bytes"
	"encoding/json"
	"fmt"
)

// UnmarshalJSON decodes concurrency from either an integer or an object.
func (e *CommandStepConcurrency) UnmarshalJSON(data []byte) error {
	if bytes.Equal(data, []byte("null")) {
		return nil
	}
	if len(data) > 0 && data[0] == '{' {
		var v CommandStepConcurrencyObject
		if err := json.Unmarshal(data, &v); err != nil {
			return err
		}
		*e = CommandStepConcurrency{CommandStepConcurrency: &v}
		return nil
	}
	var v int
	if err := json.Unmarshal(data, &v); err != nil {
		return fmt.Errorf("concurrency must be an integer or an object: %w", err)
	}
	*e = CommandStepConcurrency{Int: &v}
	return nil
}
