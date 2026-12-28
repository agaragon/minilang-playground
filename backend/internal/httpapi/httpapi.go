// Package httpapi exposes the playground as a JSON API over HTTP.
package httpapi

import (
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"runtime/debug"
	"time"

	"github.com/agaragon/minilang-playground/backend/internal/lang/source"
	"github.com/agaragon/minilang-playground/backend/internal/playground"
)

// Runner executes user programs.
type Runner interface {
	Run(code string) (playground.Result, error)
}

// NewHandler returns the API routes. Requests are logged without their source
// code.
func NewHandler(runner Runner, logger *slog.Logger) http.Handler {
	api := &api{runner: runner, logger: logger}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/health", api.health)
	mux.HandleFunc("POST /api/v1/executions", api.createExecution)

	// ServeMux would answer these cases in plain text.
	mux.HandleFunc("/api/v1/health", methodNotAllowed("GET, HEAD"))
	mux.HandleFunc("/api/v1/executions", methodNotAllowed("POST"))
	mux.HandleFunc("/", notFound)

	return api.withLogging(api.withRecovery(mux))
}

type api struct {
	runner Runner
	logger *slog.Logger
}

func (a *api) health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (a *api) createExecution(w http.ResponseWriter, r *http.Request) {
	code, include, apiErr := decodeExecutionRequest(w, r)
	if apiErr != nil {
		writeError(w, apiErr)
		return
	}

	result, err := a.runner.Run(code)
	switch {
	case errors.Is(err, source.ErrTooLarge):
		writeError(w, sourceTooLarge())
	case err != nil:
		a.logger.Error("execution failed", "error", err)
		writeError(w, internalError())
	default:
		writeJSON(w, http.StatusOK, newExecutionResponse(result, include))
	}
}

func methodNotAllowed(allowed string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Allow", allowed)
		writeError(w, newAPIError(http.StatusMethodNotAllowed, "method_not_allowed",
			fmt.Sprintf("method %s is not allowed here: use %s", r.Method, allowed)))
	}
}

func notFound(w http.ResponseWriter, _ *http.Request) {
	writeError(w, newAPIError(http.StatusNotFound, "not_found", "resource not found"))
}

func internalError() *apiError {
	return newAPIError(http.StatusInternalServerError, "internal_error", "unexpected error")
}

// withRecovery turns a panic into a regular error response.
func (a *api) withRecovery(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if cause := recover(); cause != nil {
				a.logger.Error("panic", "cause", cause, "stack", string(debug.Stack()))
				writeError(w, internalError())
			}
		}()
		next.ServeHTTP(w, r)
	})
}

func (a *api) withLogging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		recorder := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(recorder, r)
		a.logger.Info("request",
			"method", r.Method, "path", r.URL.Path, "status", recorder.status, "duration", time.Since(start))
	})
}

// statusRecorder remembers the status code for the log.
type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(status int) {
	r.status = status
	r.ResponseWriter.WriteHeader(status)
}
