import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import type { AstNode } from '../api/types';
import { span } from '../test-fixtures';
import { AstPanel, OPEN_DEPTH } from './AstPanel';
import { BytecodePanel, MAX_ROWS, TokensPanel } from './ListPanels';

describe('BytecodePanel', () => {
  it('shows address, operand and what the operand means', () => {
    render(<BytecodePanel bytecode={[{ op: 'LOAD', operand: 2, detail: 'rate', span }, { op: 'HALT', span }]} />);

    expect(screen.getByRole('row', { name: '0 LOAD 2 (rate) 1:7' })).toBeInTheDocument();
    expect(screen.getByRole('row', { name: '1 HALT 1:7' })).toBeInTheDocument();
  });
});

describe('TokensPanel', () => {
  it('limits how many rows it renders', () => {
    const tokens = Array.from({ length: MAX_ROWS + 1 }, () => ({ kind: 'PLUS', lexeme: '+', span }));
    render(<TokensPanel tokens={tokens} />);

    expect(screen.getAllByRole('row')).toHaveLength(MAX_ROWS + 1); // plus the heading, minus the hidden one
    expect(screen.getByText(`Showing the first ${MAX_ROWS} of ${MAX_ROWS + 1} rows.`)).toBeInTheDocument();
  });
});

describe('AstPanel', () => {
  it('collapses and expands a node', async () => {
    render(<AstPanel ast={{ type: 'Program', children: [{ type: 'Number', label: '7' }] }} />);
    const program = screen.getByRole('button', { name: 'Program' });
    expect(screen.getByText('7')).toBeInTheDocument();

    await userEvent.click(program);
    expect(screen.queryByText('7')).not.toBeInTheDocument();

    await userEvent.click(program);
    expect(screen.getByText('7')).toBeInTheDocument();
  });

  it('does not render the inside of very deep trees', () => {
    let ast: AstNode = { type: 'Number', label: 'deepest' };
    for (let i = 0; i < 5_000; i++) ast = { type: 'Binary', children: [ast] };
    render(<AstPanel ast={ast} />);

    expect(screen.getAllByRole('button')).toHaveLength(OPEN_DEPTH + 1);
    expect(screen.queryByText('deepest')).not.toBeInTheDocument();
  });
});
