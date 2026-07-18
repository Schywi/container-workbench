package containers

import "encoding/json"

type SessionDataRequest struct {
	Elements json.RawMessage `json:"elements" validate:"required"`
	AppState json.RawMessage `json:"appState" validate:"required"`
}

type SessionPayload struct {
	Elements string `validate:"required"`
	State    string `validate:"required"`
}
