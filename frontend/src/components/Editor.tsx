import { setDiagnostics } from '@codemirror/lint';
import { Prec } from '@codemirror/state';
import { EditorView, keymap } from '@codemirror/view';
import CodeMirror from '@uiw/react-codemirror';
import { useEffect, useMemo, useRef, useState, type Ref, useImperativeHandle } from 'react';
import type { Diagnostic, Position } from '../api/types';
import { miniLang } from '../lib/highlight';
import { toOffset } from '../lib/position';

export interface EditorHandle {
  /** Moves the cursor to position and focuses the editor. */
  goTo(position: Position): void;
}

interface Props {
  ref?: Ref<EditorHandle>;
  value: string;
  /** Error to underline. It must refer to the current value. */
  diagnostic: Diagnostic | null;
  onChange(value: string): void;
  onRun(): void;
}

export function Editor({ ref, value, diagnostic, onChange, onRun }: Props) {
  const [view, setView] = useState<EditorView | null>(null);

  // Lets the key binding call the latest onRun without rebuilding the editor.
  const latestOnRun = useRef(onRun);
  useEffect(() => {
    latestOnRun.current = onRun;
  }, [onRun]);

  const extensions = useMemo(() => {
    const run = () => {
      latestOnRun.current();
      return true;
    };
    return [
      miniLang,
      EditorView.contentAttributes.of({ 'aria-label': 'Code editor' }),
      Prec.highest(
        keymap.of([
          { key: 'Mod-Enter', run },
          { key: 'Ctrl-Enter', run },
        ]),
      ),
    ];
  }, []);

  useImperativeHandle(
    ref,
    () => ({
      goTo(position) {
        if (!view) return;
        const anchor = toOffset(view.state.doc.toString(), position);
        view.dispatch({ selection: { anchor }, scrollIntoView: true });
        view.focus();
      },
    }),
    [view],
  );

  useEffect(() => {
    if (!view) return;
    const text = view.state.doc.toString();
    const markers = diagnostic
      ? [
          {
            from: toOffset(text, diagnostic.span.start),
            to: toOffset(text, diagnostic.span.end),
            severity: 'error' as const,
            source: diagnostic.phase,
            message: diagnostic.message,
          },
        ]
      : [];
    view.dispatch(setDiagnostics(view.state, markers));
  }, [view, diagnostic]);

  return (
    <CodeMirror
      className="editor"
      value={value}
      theme="dark"
      height="100%"
      extensions={extensions}
      onChange={onChange}
      onCreateEditor={setView}
    />
  );
}
