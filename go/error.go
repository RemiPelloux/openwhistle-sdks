package openwhistle

import (
	"encoding/json"
	"fmt"
)

// Error is returned when the API responds with a non-success status.
type Error struct {
	StatusCode int
	Message    string
	Detail     json.RawMessage
}

func (e *Error) Error() string {
	return fmt.Sprintf("openwhistle: %s (HTTP %d)", e.Message, e.StatusCode)
}
