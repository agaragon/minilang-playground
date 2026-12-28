import type { Position, Span } from '../api/types';

/**
 * Converts an API position into a string index. The API counts code points,
 * while JavaScript strings are indexed by UTF-16 units.
 */
export function toOffset(text: string, { line, column }: Position): number {
  const lines = text.split('\n');
  const before = lines.slice(0, line - 1).reduce((sum, l) => sum + l.length + 1, 0);
  const inLine = Array.from(lines[line - 1] ?? '').slice(0, column - 1).join('').length;
  return Math.min(before + inLine, text.length);
}

export interface Excerpt {
  before: string;
  highlighted: string;
  after: string;
}

/** Splits the line where span starts, so that the span can be highlighted. */
export function excerptOf(text: string, span: Span): Excerpt {
  const line = Array.from(text.split('\n')[span.start.line - 1] ?? '');
  const start = span.start.column - 1;
  const end = span.end.line === span.start.line ? span.end.column - 1 : line.length;
  return {
    before: line.slice(0, start).join(''),
    highlighted: line.slice(start, end).join(''),
    after: line.slice(end).join(''),
  };
}
