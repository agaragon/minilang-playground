package httpapi

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"unicode/utf8"

	"github.com/agaragon/minilang-playground/backend/internal/lang/source"
)

// maxBodyBytes leaves room for JSON escaping, which can turn one byte of
// source into six.
const maxBodyBytes = 6*source.MaxBytes + 1024

type executionRequest struct {
	Source  *string  `json:"source"`
	Include []string `json:"include"`
}

// includes says which intermediate results the client wants.
type includes struct {
	tokens   bool
	ast      bool
	bytecode bool
}

func decodeExecutionRequest(w http.ResponseWriter, r *http.Request) (string, includes, *apiError) {
	mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || mediaType != "application/json" {
		return "", includes{}, newAPIError(http.StatusUnsupportedMediaType,
			"unsupported_media_type", "Content-Type must be application/json")
	}

	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxBodyBytes))
	if err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			return "", includes{}, sourceTooLarge()
		}
		return "", includes{}, newAPIError(http.StatusBadRequest, "unreadable_body", "request body could not be read")
	}

	// encoding/json would silently replace invalid bytes.
	if !utf8.Valid(body) {
		return "", includes{}, newAPIError(http.StatusBadRequest, "invalid_json", "request body is not valid UTF-8")
	}

	var request executionRequest
	if err := decodeStrict(body, &request); err != nil {
		return "", includes{}, newAPIError(http.StatusBadRequest, "invalid_json", err.Error())
	}
	if request.Source == nil {
		return "", includes{}, newAPIError(http.StatusBadRequest, "invalid_request", "field \"source\" is required")
	}
	include, apiErr := parseIncludes(request.Include)
	if apiErr != nil {
		return "", includes{}, apiErr
	}
	return *request.Source, include, nil
}

// decodeStrict rejects unknown fields and anything after the JSON value.
func decodeStrict(body []byte, target any) error {
	decoder := json.NewDecoder(bytes.NewReader(body))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		if errors.Is(err, io.EOF) {
			return errors.New("request body is empty")
		}
		return err
	}
	if _, err := decoder.Token(); !errors.Is(err, io.EOF) {
		return errors.New("request body must contain a single JSON object")
	}
	return nil
}

func parseIncludes(names []string) (includes, *apiError) {
	var include includes
	for _, name := range names {
		switch name {
		case "tokens":
			include.tokens = true
		case "ast":
			include.ast = true
		case "bytecode":
			include.bytecode = true
		default:
			return includes{}, newAPIError(http.StatusBadRequest, "invalid_request",
				fmt.Sprintf("unknown value %q in \"include\": use tokens, ast or bytecode", name))
		}
	}
	return include, nil
}

func sourceTooLarge() *apiError {
	return newAPIError(http.StatusRequestEntityTooLarge, "source_too_large",
		fmt.Sprintf("source code must have at most %d bytes", source.MaxBytes))
}
