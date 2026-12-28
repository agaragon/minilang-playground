package httpapi

import (
	"encoding/json"
	"fmt"
	"net/http"
)

// apiError is a problem with the request or the service. Errors in the user's
// program are not apiErrors: they are reported inside a successful response.
type apiError struct {
	status  int
	Code    string `json:"code"`
	Message string `json:"message"`
}

func (e *apiError) Error() string { return e.Message }

func newAPIError(status int, code, message string) *apiError {
	return &apiError{status: status, Code: code, Message: message}
}

func writeError(w http.ResponseWriter, err *apiError) {
	writeJSON(w, err.status, map[string]*apiError{"error": err})
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	// Encode before sending the status, so that a failure can still become a
	// 500 in withRecovery. It would be a bug, since every body is ours.
	encoded, err := json.Marshal(body)
	if err != nil {
		panic(fmt.Sprintf("httpapi: encode response: %v", err))
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, _ = w.Write(encoded) // fails only when the client went away
}
