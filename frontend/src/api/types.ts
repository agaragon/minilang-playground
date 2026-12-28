/** 1-based location. Columns count Unicode code points. */
export interface Position {
  line: number;
  column: number;
}

/** Region from start up to, but not including, end. */
export interface Span {
  start: Position;
  end: Position;
}

export type Phase = 'lexer' | 'parser' | 'compiler' | 'runtime';

/** An error in the user's program. */
export interface Diagnostic {
  phase: Phase;
  code: string;
  message: string;
  span: Span;
}

export interface Token {
  kind: string;
  lexeme: string;
  span: Span;
}

export interface AstNode {
  type: string;
  label?: string;
  span?: Span;
  children?: AstNode[];
}

export interface Instruction {
  op: string;
  operand?: number;
  detail?: string;
  span: Span;
}

export interface Variable {
  name: string;
  value: number;
}

export interface Execution {
  status: 'completed' | 'failed';
  output: string[];
  variables: Variable[];
  stats: { tokens: number; instructions: number; steps: number };
  diagnostic: Diagnostic | null;
  tokens?: Token[];
  ast?: AstNode;
  bytecode?: Instruction[];
}
