package httpapi

import (
	"fmt"

	"github.com/agaragon/minilang-playground/backend/internal/lang/ast"
	"github.com/agaragon/minilang-playground/backend/internal/lang/bytecode"
	"github.com/agaragon/minilang-playground/backend/internal/lang/diag"
	"github.com/agaragon/minilang-playground/backend/internal/lang/source"
	"github.com/agaragon/minilang-playground/backend/internal/lang/token"
	"github.com/agaragon/minilang-playground/backend/internal/lang/vm"
	"github.com/agaragon/minilang-playground/backend/internal/playground"
)

// The types below are the public JSON contract. They are separate from the
// language types so that the core can change without breaking clients.

type executionResponse struct {
	Status     string          `json:"status"`
	Output     []string        `json:"output"`
	Variables  []variableJSON  `json:"variables"`
	Stats      statsJSON       `json:"stats"`
	Diagnostic *diagnosticJSON `json:"diagnostic"`

	// Present only when requested and when the program got that far.
	Tokens   []tokenJSON       `json:"tokens,omitempty"`
	AST      *nodeJSON         `json:"ast,omitempty"`
	Bytecode []instructionJSON `json:"bytecode,omitempty"`
}

const (
	statusCompleted = "completed"
	statusFailed    = "failed"
)

type statsJSON struct {
	Tokens       int `json:"tokens"`
	Instructions int `json:"instructions"`
	Steps        int `json:"steps"`
}

type variableJSON struct {
	Name  string  `json:"name"`
	Value float64 `json:"value"`
}

type diagnosticJSON struct {
	Phase   string   `json:"phase"`
	Code    string   `json:"code"`
	Message string   `json:"message"`
	Span    spanJSON `json:"span"`
}

type tokenJSON struct {
	Kind   string   `json:"kind"`
	Lexeme string   `json:"lexeme"`
	Span   spanJSON `json:"span"`
}

// nodeJSON gives every tree node the same shape, so that clients can walk the
// tree without knowing each node type.
type nodeJSON struct {
	Type     string     `json:"type"`
	Label    string     `json:"label,omitempty"` // name, operator or number
	Span     *spanJSON  `json:"span,omitempty"`
	Children []nodeJSON `json:"children,omitempty"`
}

type instructionJSON struct {
	Op      string   `json:"op"`
	Operand *int     `json:"operand,omitempty"`
	Detail  string   `json:"detail,omitempty"` // the constant or variable that operand refers to
	Span    spanJSON `json:"span"`
}

type spanJSON struct {
	Start positionJSON `json:"start"`
	End   positionJSON `json:"end"`
}

type positionJSON struct {
	Line   int `json:"line"`
	Column int `json:"column"`
}

func newExecutionResponse(result playground.Result, include includes) executionResponse {
	response := executionResponse{
		Status:    statusCompleted,
		Output:    []string{},
		Variables: []variableJSON{},
		Stats:     statsJSON{Tokens: len(result.Tokens)},
	}

	if result.Diagnostic != nil {
		response.Status = statusFailed
		response.Diagnostic = newDiagnostic(*result.Diagnostic)
	}
	if result.Execution != nil {
		response.Output = append(response.Output, result.Execution.Output...)
		response.Variables = mapSlice(result.Execution.Variables, newVariable)
		response.Stats.Steps = result.Execution.Steps
	}
	if result.Bytecode != nil {
		response.Stats.Instructions = len(result.Bytecode.Instructions)
	}

	if include.tokens {
		response.Tokens = mapSlice(result.Tokens, newToken)
	}
	if include.ast && result.Program != nil {
		response.AST = &nodeJSON{Type: "Program", Children: mapSlice(result.Program.Statements, newStatement)}
	}
	if include.bytecode && result.Bytecode != nil {
		response.Bytecode = newBytecode(*result.Bytecode)
	}
	return response
}

func newVariable(v vm.Variable) variableJSON {
	return variableJSON{Name: v.Name, Value: v.Value}
}

func newDiagnostic(d diag.Diagnostic) *diagnosticJSON {
	return &diagnosticJSON{
		Phase:   string(d.Phase),
		Code:    string(d.Code),
		Message: d.Message,
		Span:    newSpan(d.Span),
	}
}

func newToken(t token.Token) tokenJSON {
	return tokenJSON{Kind: string(t.Kind), Lexeme: t.Lexeme, Span: newSpan(t.Span)}
}

func newStatement(stmt ast.Stmt) nodeJSON {
	switch s := stmt.(type) {
	case ast.Let:
		return newNode("Let", s.Name.Name, s.Span, newExpression(s.Value))
	case ast.Assign:
		return newNode("Assign", s.Name.Name, s.Span, newExpression(s.Value))
	case ast.Print:
		return newNode("Print", "", s.Span, newExpression(s.Value))
	case ast.While:
		return newNode("While", "", s.Span,
			newNode("Comparison", string(s.Condition.Op), s.Condition.Span,
				newExpression(s.Condition.Left), newExpression(s.Condition.Right)),
			newNode("Block", "", s.Body.Span, mapSlice(s.Body.Statements, newStatement)...),
		)
	default:
		panic(fmt.Sprintf("httpapi: unknown statement %T", stmt))
	}
}

func newExpression(expr ast.Expr) nodeJSON {
	switch e := expr.(type) {
	case ast.Number:
		return newNode("Number", vm.FormatNumber(e.Value), e.Span)
	case ast.Variable:
		return newNode("Variable", e.Name, e.Span)
	case ast.Negate:
		return newNode("Negate", "-", e.Span, newExpression(e.Operand))
	case ast.Binary:
		return newNode("Binary", string(e.Op), e.Span, newExpression(e.Left), newExpression(e.Right))
	default:
		panic(fmt.Sprintf("httpapi: unknown expression %T", expr))
	}
}

func newNode(kind, label string, span source.Span, children ...nodeJSON) nodeJSON {
	s := newSpan(span)
	return nodeJSON{Type: kind, Label: label, Span: &s, Children: children}
}

func newBytecode(program bytecode.Program) []instructionJSON {
	return mapSlice(program.Instructions, func(in bytecode.Instruction) instructionJSON {
		out := instructionJSON{Op: string(in.Op), Span: newSpan(in.Span)}
		if in.Op.HasOperand() {
			out.Operand = &in.Operand
		}
		switch in.Op {
		case bytecode.Const:
			out.Detail = vm.FormatNumber(program.Constants[in.Operand])
		case bytecode.Load, bytecode.Store:
			out.Detail = program.Variables[in.Operand].Name
		}
		return out
	})
}

func newSpan(s source.Span) spanJSON {
	return spanJSON{Start: newPosition(s.Start), End: newPosition(s.End)}
}

func newPosition(p source.Position) positionJSON {
	return positionJSON{Line: p.Line, Column: p.Column}
}

// mapSlice never returns nil, so that empty lists are encoded as [].
func mapSlice[T, U any](items []T, convert func(T) U) []U {
	mapped := make([]U, len(items))
	for i, item := range items {
		mapped[i] = convert(item)
	}
	return mapped
}
