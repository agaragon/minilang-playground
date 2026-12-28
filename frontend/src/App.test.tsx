import { render, screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { App } from './App';
import { examples } from './examples';
import { toHash } from './lib/share';
import { completed, failedAtLexer, failedAtRuntime, jsonResponse } from './test-fixtures';

// CodeMirror has its own tests. A textarea is enough to test the page.
vi.mock('./components/Editor', () => ({
  Editor: ({ value, diagnostic, onChange }: import('react').ComponentProps<typeof import('./components/Editor').Editor>) => (
    <textarea
      aria-label="Code editor"
      aria-invalid={diagnostic !== null}
      value={value}
      onChange={(event) => onChange(event.target.value)}
    />
  ),
}));

let answer: () => Promise<Response>;

beforeEach(() => {
  window.history.replaceState(null, '', '/');
  answer = async () => jsonResponse(completed);
  vi.stubGlobal(
    'fetch',
    vi.fn((path: string) => (path.endsWith('/health') ? Promise.resolve(jsonResponse({ status: 'ok' })) : answer())),
  );
});

const editor = () => screen.getByLabelText('Code editor');
const runProgram = () => userEvent.click(screen.getByRole('button', { name: /^Run/ }));
const openTab = (name: string) => userEvent.click(screen.getByRole('tab', { name }));

describe('App', () => {
  it('shows output, variables and stats of a program', async () => {
    render(<App />);
    await runProgram();

    expect(await screen.findByTestId('output')).toHaveTextContent('30 7');
    expect(screen.getByRole('row', { name: 'b 30' })).toBeInTheDocument();
    expect(screen.getByText(/Tokens: 5 \| VM instructions: 4 \| Executed: 4 ops/)).toBeInTheDocument();
  });

  it('switches between the results of each phase', async () => {
    render(<App />);
    await runProgram();
    const panel = within(screen.getByRole('tabpanel'));

    await openTab('Tokens');
    expect(panel.getByRole('row', { name: 'PRINT print 1:7' })).toBeInTheDocument();
    await openTab('AST');
    expect(panel.getByRole('button', { name: 'Program' })).toBeInTheDocument();
    await openTab('Bytecode');
    expect(panel.getByRole('row', { name: '0 CONST 0 (30) 1:7' })).toBeInTheDocument();
  });

  it('switches tabs with the arrow keys', async () => {
    render(<App />);
    await openTab('Output');

    await userEvent.keyboard('{ArrowLeft}');
    expect(screen.getByRole('tab', { name: 'Bytecode' })).toHaveFocus();
    await userEvent.keyboard('{ArrowRight}');
    expect(screen.getByRole('tab', { name: 'Output' })).toHaveAttribute('aria-selected', 'true');
  });

  it('points at the error and keeps what was printed before it', async () => {
    answer = async () => jsonResponse(failedAtRuntime);
    window.history.replaceState(null, '', toHash('print 1 / 0;'));
    render(<App />);
    await runProgram();

    const alert = await screen.findByRole('alert');
    expect(alert).toHaveTextContent('Runtime error: division by zero');
    expect(within(alert).getByText('1 / 0')).toBeInTheDocument();
    expect(within(alert).getByRole('button', { name: 'Go to line 1, column 7' })).toBeInTheDocument();
    expect(screen.getByTestId('output')).toHaveTextContent('10');
    expect(editor()).toHaveAttribute('aria-invalid', 'true');
  });

  it('stops underlining the error once the code changes', async () => {
    answer = async () => jsonResponse(failedAtRuntime);
    render(<App />);
    await runProgram();
    await screen.findByRole('alert');

    await userEvent.type(editor(), ' ');
    expect(editor()).toHaveAttribute('aria-invalid', 'false');
  });

  it('says why a phase has no result', async () => {
    answer = async () => jsonResponse(failedAtLexer);
    render(<App />);
    await runProgram();
    await openTab('AST');
    expect(screen.getByText('Not available: the program failed in the lexer.')).toBeInTheDocument();
  });

  it('shows a loading state while the program runs', async () => {
    let finish = (_: Response) => {};
    answer = () => new Promise((resolve) => (finish = resolve));
    render(<App />);
    await runProgram();

    expect(screen.getByRole('button', { name: 'Running…' })).toBeDisabled();
    finish(jsonResponse(completed));
    expect(await screen.findByTestId('output')).toBeInTheDocument();
    expect(screen.getByRole('button', { name: /^Run/ })).toBeEnabled();
  });

  it('shows a request failure', async () => {
    answer = () => Promise.reject(new TypeError('Failed to fetch'));
    render(<App />);
    await runProgram();
    expect(await screen.findByRole('alert')).toHaveTextContent('Request failed: Could not reach the server');
  });

  it('survives an answer that is not JSON', async () => {
    answer = async () => new Response('<html>');
    render(<App />);
    await runProgram();
    expect(await screen.findByRole('alert')).toHaveTextContent('unexpected answer');
  });

  it('loads an example and discards the previous result', async () => {
    render(<App />);
    await runProgram();
    await screen.findByTestId('output');

    await userEvent.selectOptions(screen.getByLabelText('Examples:'), 'Fibonacci Sequence');

    expect(editor()).toHaveValue(examples.find(({ name }) => name === 'Fibonacci Sequence')!.source);
    expect(screen.queryByTestId('output')).not.toBeInTheDocument();
  });

  it('clears the editor', async () => {
    render(<App />);
    await userEvent.click(screen.getByRole('button', { name: 'Clear' }));
    expect(editor()).toHaveValue('');
  });

  it('copies a link that restores the code', async () => {
    const user = userEvent.setup(); // provides a clipboard
    const { unmount } = render(<App />);
    await user.clear(editor());
    await user.type(editor(), 'print 42;');
    await user.click(screen.getByRole('button', { name: 'Share Link' }));

    expect(await screen.findByText('Link copied')).toBeInTheDocument();
    expect(await navigator.clipboard.readText()).toBe(window.location.href);

    unmount();
    render(<App />);
    expect(editor()).toHaveValue('print 42;');
  });

  it('points at the address bar when the clipboard is blocked', async () => {
    const user = userEvent.setup();
    vi.spyOn(navigator.clipboard, 'writeText').mockRejectedValue(new Error('blocked'));
    render(<App />);
    await user.click(screen.getByRole('button', { name: 'Share Link' }));
    expect(await screen.findByText('Copy the link from the address bar')).toBeInTheDocument();
  });

  it('shows whether the backend is available', async () => {
    render(<App />);
    expect(await screen.findByText('Backend: Connected')).toBeInTheDocument();
  });
});
