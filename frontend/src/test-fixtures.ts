import type { Execution, Span } from './api/types';

export const span: Span = { start: { line: 1, column: 7 }, end: { line: 1, column: 12 } };

export const completed: Execution = {
  status: 'completed',
  output: ['30', '7'],
  variables: [{ name: 'b', value: 30 }],
  stats: { tokens: 5, instructions: 4, steps: 4 },
  diagnostic: null,
  tokens: [{ kind: 'PRINT', lexeme: 'print', span }],
  ast: { type: 'Program', children: [{ type: 'Print', span, children: [{ type: 'Number', label: '30', span }] }] },
  bytecode: [
    { op: 'CONST', operand: 0, detail: '30', span },
    { op: 'PRINT', span },
  ],
};

export const failedAtRuntime: Execution = {
  ...completed,
  status: 'failed',
  output: ['10'],
  diagnostic: { phase: 'runtime', code: 'division_by_zero', message: 'division by zero', span },
};

export const failedAtLexer: Execution = {
  status: 'failed',
  output: [],
  variables: [],
  stats: { tokens: 0, instructions: 0, steps: 0 },
  diagnostic: { phase: 'lexer', code: 'unexpected_character', message: "unexpected character '@'", span },
};

export function jsonResponse(body: unknown, status = 200): Response {
  return new Response(JSON.stringify(body), { status, headers: { 'Content-Type': 'application/json' } });
}
