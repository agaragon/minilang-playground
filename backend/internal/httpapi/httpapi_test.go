package httpapi_test

import (
	"encoding/json"
	"errors"
	"log/slog"
	"math"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/agaragon/minilang-playground/backend/internal/httpapi"
	"github.com/agaragon/minilang-playground/backend/internal/lang/parser"
	"github.com/agaragon/minilang-playground/backend/internal/lang/source"
	"github.com/agaragon/minilang-playground/backend/internal/lang/vm"
	"github.com/agaragon/minilang-playground/backend/internal/playground"
)

const executions = "/api/v1/executions"

func TestHealth(t *testing.T) {
	response := send(t, realRunner(), http.MethodGet, "/api/v1/health", "")
	assertJSON(t, response, http.StatusOK, `{"status":"ok"}`)
}

func TestCreateExecution(t *testing.T) {
	tests := []struct {
		name string
		body string
		want string
	}{
		{"only what was asked for", `{"source":"let a = 2;\nprint a * 3;"}`, `{
			"status": "completed",
			"output": ["6"],
			"variables": [{"name": "a", "value": 2}],
			"stats": {"tokens": 11, "instructions": 7, "steps": 7},
			"diagnostic": null
		}`},
		{"empty program", `{"source":""}`, `{
			"status": "completed", "output": [], "variables": [],
			"stats": {"tokens": 1, "instructions": 1, "steps": 1},
			"diagnostic": null
		}`},
		{"every phase", `{"source":"print -1;","include":["tokens","ast","bytecode"]}`, `{
			"status": "completed", "output": ["-1"], "variables": [],
			"stats": {"tokens": 5, "instructions": 4, "steps": 4},
			"diagnostic": null,
			"tokens": [
				{"kind": "PRINT", "lexeme": "print", "span": {"start": {"line": 1, "column": 1}, "end": {"line": 1, "column": 6}}},
				{"kind": "MINUS", "lexeme": "-", "span": {"start": {"line": 1, "column": 7}, "end": {"line": 1, "column": 8}}},
				{"kind": "NUMBER", "lexeme": "1", "span": {"start": {"line": 1, "column": 8}, "end": {"line": 1, "column": 9}}},
				{"kind": "SEMICOLON", "lexeme": ";", "span": {"start": {"line": 1, "column": 9}, "end": {"line": 1, "column": 10}}},
				{"kind": "EOF", "lexeme": "", "span": {"start": {"line": 1, "column": 10}, "end": {"line": 1, "column": 10}}}
			],
			"ast": {"type": "Program", "children": [
				{"type": "Print", "span": {"start": {"line": 1, "column": 1}, "end": {"line": 1, "column": 10}}, "children": [
					{"type": "Negate", "label": "-", "span": {"start": {"line": 1, "column": 7}, "end": {"line": 1, "column": 9}}, "children": [
						{"type": "Number", "label": "1", "span": {"start": {"line": 1, "column": 8}, "end": {"line": 1, "column": 9}}}
					]}
				]}
			]},
			"bytecode": [
				{"op": "CONST", "operand": 0, "detail": "1", "span": {"start": {"line": 1, "column": 8}, "end": {"line": 1, "column": 9}}},
				{"op": "NEG", "span": {"start": {"line": 1, "column": 7}, "end": {"line": 1, "column": 9}}},
				{"op": "PRINT", "span": {"start": {"line": 1, "column": 1}, "end": {"line": 1, "column": 10}}},
				{"op": "HALT", "span": {"start": {"line": 1, "column": 10}, "end": {"line": 1, "column": 10}}}
			]
		}`},
		{"program error is a successful response", `{"source":"print x;","include":["bytecode"]}`, `{
			"status": "failed", "output": [], "variables": [],
			"stats": {"tokens": 4, "instructions": 0, "steps": 0},
			"diagnostic": {
				"phase": "compiler", "code": "undeclared_variable", "message": "variable 'x' is not declared",
				"span": {"start": {"line": 1, "column": 7}, "end": {"line": 1, "column": 8}}
			}
		}`},
		{"output before a runtime error is kept", `{"source":"let a = 1; print a; print a / 0;"}`, `{
			"status": "failed", "output": ["1"], "variables": [{"name": "a", "value": 1}],
			"stats": {"tokens": 14, "instructions": 9, "steps": 7},
			"diagnostic": {
				"phase": "runtime", "code": "division_by_zero", "message": "division by zero",
				"span": {"start": {"line": 1, "column": 27}, "end": {"line": 1, "column": 32}}
			}
		}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assertJSON(t, send(t, realRunner(), http.MethodPost, executions, tt.body), http.StatusOK, tt.want)
		})
	}
}

func TestCreateExecutionDescribesEveryNode(t *testing.T) {
	response := send(t, realRunner(), http.MethodPost, executions,
		`{"source":"let i = 0; while (i < 1) { i = i + 1; }","include":["ast"]}`)

	var body struct{ AST node }
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	want := "Program(Let:i(Number:0) While(Comparison:<(Variable:i Number:1) Block(Assign:i(Binary:+(Variable:i Number:1)))))"
	if got := body.AST.String(); got != want {
		t.Errorf("ast = %s\nwant %s", got, want)
	}
}

func TestCreateExecutionEncodesTheDeepestTree(t *testing.T) {
	const loop = "while (1 < 2) { "
	blocks := parser.MaxNesting / 2
	parens := parser.MaxNesting - blocks
	code := strings.Repeat(loop, blocks) +
		"print " + strings.Repeat("(", parens) + "1" + strings.Repeat(")", parens) +
		strings.Repeat("+1", parser.MaxOperators) + ";" + strings.Repeat("}", blocks)

	response := send(t, realRunner(), http.MethodPost, executions, `{"source":"`+code+`","include":["ast"]}`)

	var body struct{ AST node }
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if response.Code != http.StatusOK || body.AST.Type != "Program" {
		t.Errorf("response = %d with root %q, want 200 with the tree", response.Code, body.AST.Type)
	}
}

func TestUnencodableResultIsAnInternalError(t *testing.T) {
	runner := runnerFunc(func(string) (playground.Result, error) {
		infinite := []vm.Variable{{Name: "x", Value: math.Inf(1)}}
		return playground.Result{Execution: &vm.Execution{Variables: infinite}}, nil
	})
	response := send(t, runner, http.MethodPost, executions, `{"source":""}`)
	assertError(t, response, http.StatusInternalServerError, "internal_error")
}

func TestRequestErrors(t *testing.T) {
	tests := []struct {
		name   string
		method string
		path   string
		body   string
		status int
		code   string
	}{
		{"broken JSON", http.MethodPost, executions, `{"source":`, http.StatusBadRequest, "invalid_json"},
		{"empty body", http.MethodPost, executions, "", http.StatusBadRequest, "invalid_json"},
		{"wrong type", http.MethodPost, executions, `{"source":42}`, http.StatusBadRequest, "invalid_json"},
		{"unknown field", http.MethodPost, executions, `{"source":"","x":1}`, http.StatusBadRequest, "invalid_json"},
		{"trailing data", http.MethodPost, executions, `{"source":""} {}`, http.StatusBadRequest, "invalid_json"},
		{"invalid UTF-8", http.MethodPost, executions, "{\"source\":\"\xff\"}", http.StatusBadRequest, "invalid_json"},
		{"missing source", http.MethodPost, executions, `{}`, http.StatusBadRequest, "invalid_request"},
		{"unknown include", http.MethodPost, executions, `{"source":"","include":["x"]}`, http.StatusBadRequest, "invalid_request"},
		{"source too large", http.MethodPost, executions, sourceOf(source.MaxBytes + 1), http.StatusRequestEntityTooLarge, "source_too_large"},
		{"body too large", http.MethodPost, executions, sourceOf(10 * source.MaxBytes), http.StatusRequestEntityTooLarge, "source_too_large"},
		{"wrong method", http.MethodGet, executions, "", http.StatusMethodNotAllowed, "method_not_allowed"},
		{"wrong method on health", http.MethodPost, "/api/v1/health", "", http.StatusMethodNotAllowed, "method_not_allowed"},
		{"unknown path", http.MethodGet, "/api/v1/nope", "", http.StatusNotFound, "not_found"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assertError(t, send(t, realRunner(), tt.method, tt.path, tt.body), tt.status, tt.code)
		})
	}
}

func TestRequiresJSONContentType(t *testing.T) {
	request := httptest.NewRequest(http.MethodPost, executions, strings.NewReader(`{"source":""}`))
	request.Header.Set("Content-Type", "text/plain")
	assertError(t, serve(realRunner(), request), http.StatusUnsupportedMediaType, "unsupported_media_type")
}

func TestMethodNotAllowedListsAllowedMethods(t *testing.T) {
	response := send(t, realRunner(), http.MethodDelete, executions, "")
	if got := response.Header().Get("Allow"); got != "POST" {
		t.Errorf("Allow = %q, want POST", got)
	}
}

func TestInternalErrorsHideDetails(t *testing.T) {
	runners := map[string]runnerFunc{
		"error": func(string) (playground.Result, error) { return playground.Result{}, errors.New("secret detail") },
		"panic": func(string) (playground.Result, error) { panic("secret detail") },
	}

	for name, runner := range runners {
		t.Run(name, func(t *testing.T) {
			response := send(t, runner, http.MethodPost, executions, `{"source":""}`)
			assertError(t, response, http.StatusInternalServerError, "internal_error")
			if strings.Contains(response.Body.String(), "secret") {
				t.Errorf("body leaks details: %s", response.Body)
			}
		})
	}
}

type runnerFunc func(string) (playground.Result, error)

func (f runnerFunc) Run(code string) (playground.Result, error) { return f(code) }

func realRunner() httpapi.Runner { return playground.NewService(playground.DefaultLimits) }

type node struct {
	Type     string
	Label    string
	Children []node
}

func (n node) String() string {
	text := n.Type
	if n.Label != "" {
		text += ":" + n.Label
	}
	if len(n.Children) == 0 {
		return text
	}
	children := make([]string, len(n.Children))
	for i, child := range n.Children {
		children[i] = child.String()
	}
	return text + "(" + strings.Join(children, " ") + ")"
}

func sourceOf(size int) string { return `{"source":"` + strings.Repeat("a", size) + `"}` }

func send(t *testing.T, runner httpapi.Runner, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	request := httptest.NewRequest(method, path, strings.NewReader(body))
	request.Header.Set("Content-Type", "application/json")
	return serve(runner, request)
}

func serve(runner httpapi.Runner, request *http.Request) *httptest.ResponseRecorder {
	response := httptest.NewRecorder()
	httpapi.NewHandler(runner, slog.New(slog.DiscardHandler)).ServeHTTP(response, request)
	return response
}

func assertError(t *testing.T, response *httptest.ResponseRecorder, status int, code string) {
	t.Helper()
	var body struct {
		Error struct{ Code, Message string }
	}
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
		t.Fatalf("body is not JSON: %v\n%s", err, response.Body)
	}
	if response.Code != status || body.Error.Code != code || body.Error.Message == "" {
		t.Errorf("response = %d %+v, want %d %s with a message", response.Code, body.Error, status, code)
	}
}

func assertJSON(t *testing.T, response *httptest.ResponseRecorder, status int, want string) {
	t.Helper()
	if response.Code != status {
		t.Errorf("status = %d, want %d", response.Code, status)
	}
	if got := response.Header().Get("Content-Type"); got != "application/json" {
		t.Errorf("Content-Type = %q, want application/json", got)
	}
	if got, want := canonical(t, response.Body.String()), canonical(t, want); got != want {
		t.Errorf("body = %s\nwant   %s", got, want)
	}
}

// canonical normalizes whitespace and key order.
func canonical(t *testing.T, text string) string {
	t.Helper()
	var value any
	if err := json.Unmarshal([]byte(text), &value); err != nil {
		t.Fatalf("invalid JSON: %v\n%s", err, text)
	}
	encoded, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	return string(encoded)
}
