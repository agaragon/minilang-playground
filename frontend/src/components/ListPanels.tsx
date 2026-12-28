import type { ReactNode } from 'react';
import type { Instruction, Span, Token } from '../api/types';

/** Keeps the page responsive for the largest programs. */
export const MAX_ROWS = 500;

export function TokensPanel({ tokens }: { tokens: Token[] }) {
  return (
    <ListTable
      headings={['Kind', 'Lexeme', 'Position']}
      items={tokens}
      renderCells={(token) => [token.kind, token.lexeme, formatStart(token.span)]}
    />
  );
}

export function BytecodePanel({ bytecode }: { bytecode: Instruction[] }) {
  return (
    <ListTable
      headings={['Address', 'Instruction', 'Position']}
      items={bytecode}
      renderCells={(instruction, index) => [index, <InstructionText {...instruction} />, formatStart(instruction.span)]}
    />
  );
}

function InstructionText({ op, operand, detail }: Instruction) {
  return (
    <>
      <span className="op">{op}</span> {operand}{' '}
      {detail !== undefined && <span className="hint">({detail})</span>}
    </>
  );
}

interface ListTableProps<T> {
  headings: string[];
  items: T[];
  renderCells(item: T, index: number): ReactNode[];
}

function ListTable<T>({ headings, items, renderCells }: ListTableProps<T>) {
  return (
    <>
      <table className="code">
        <thead>
          <tr>
            {headings.map((heading) => (
              <th key={heading} scope="col">
                {heading}
              </th>
            ))}
          </tr>
        </thead>
        <tbody>
          {items.slice(0, MAX_ROWS).map((item, index) => (
            <tr key={index}>
              {renderCells(item, index).map((cell, column) => (
                <td key={column}>{cell}</td>
              ))}
            </tr>
          ))}
        </tbody>
      </table>
      {items.length > MAX_ROWS && (
        <p className="hint">
          Showing the first {MAX_ROWS} of {items.length} rows.
        </p>
      )}
    </>
  );
}

function formatStart({ start }: Span): string {
  return `${start.line}:${start.column}`;
}
