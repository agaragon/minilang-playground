package httpapi

import (
	"encoding/json"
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
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	// The status is already sent, so a failed write can only mean that the
	// client went away.
	_ = json.NewEncoder(w).Encode(body)
}
