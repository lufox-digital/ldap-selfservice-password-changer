package rpchandler

import "fmt"

// ErrInvalidArgumentCount indicates that the RPC method received an incorrect number of parameters.
// It wraps the userError in a distinct value, so errors.Is matches this
// sentinel and not every error that happens to carry the same text.
var ErrInvalidArgumentCount = fmt.Errorf("%w", userError(msgBadRequest))

// Request represents a JSON-RPC 2.0 request with method name and string parameters.
type Request struct {
	Method         string   `json:"method"`
	Params         []string `json:"params"`
	TurnstileToken string   `json:"turnstileToken,omitempty"`
}

// Response represents a JSON-RPC 2.0 response with success status and data payload.
type Response struct {
	Success bool     `json:"success"`
	Data    []string `json:"data"`
}
