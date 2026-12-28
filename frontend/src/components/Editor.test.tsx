import { forEachDiagnostic } from '@codemirror/lint';
import { EditorView } from '@codemirror/view';
import { fireEvent, render, screen } from '@testing-library/react';
import { createRef } from 'react';
import { describe, expect, it, vi } from 'vitest';
import type { Diagnostic } from '../api/types';
import { Editor, type EditorHandle } from './Editor';

const diagnostic: Diagnostic = {
  phase: 'runtime',
  code: 'division_by_zero',
  message: 'division by zero',
  span: { start: { line: 2, column: 7 }, end: { line: 2, column: 12 } },
};
const code = '// 😀\nprint 1 / 0;';

const currentView = () => EditorView.findFromDOM(screen.getByLabelText('Code editor'))!;

const underlined = () => {
  const found: string[] = [];
  forEachDiagnostic(currentView().state, (_, from, to) => found.push(currentView().state.sliceDoc(from, to)));
  return found;
};

describe('Editor', () => {
  it('underlines the code that failed and clears it afterwards', () => {
    const props = { value: code, onChange: vi.fn(), onRun: vi.fn() };
    const { rerender } = render(<Editor {...props} diagnostic={diagnostic} />);
    expect(underlined()).toEqual(['1 / 0']);

    rerender(<Editor {...props} diagnostic={null} />);
    expect(underlined()).toEqual([]);
  });

  it('runs the latest callback with Ctrl+Enter, without inserting a line', () => {
    const [first, latest, onChange] = [vi.fn(), vi.fn(), vi.fn()];
    const { rerender } = render(<Editor value={code} diagnostic={null} onChange={onChange} onRun={first} />);
    rerender(<Editor value={code} diagnostic={null} onChange={onChange} onRun={latest} />);

    fireEvent.keyDown(screen.getByLabelText('Code editor'), { key: 'Enter', ctrlKey: true });

    expect(latest).toHaveBeenCalledOnce();
    expect(first).not.toHaveBeenCalled();
    expect(onChange).not.toHaveBeenCalled();
  });

  it('moves the cursor to a position', () => {
    const ref = createRef<EditorHandle>();
    render(<Editor ref={ref} value={code} diagnostic={null} onChange={vi.fn()} onRun={vi.fn()} />);

    ref.current!.goTo({ line: 2, column: 7 });

    expect(currentView().state.selection.main.head).toBe(code.indexOf('1 / 0'));
  });
});
