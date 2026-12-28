import { useRef, useState } from 'react';
import { Editor, type EditorHandle } from './components/Editor';
import { Header } from './components/Header';
import { Results } from './components/Results';
import { examples, type Example } from './examples';
import { useExecution } from './hooks/useExecution';
import { useHealth } from './hooks/useHealth';
import { fromHash, toHash } from './lib/share';

export function App() {
  const [code, setCode] = useState(() => fromHash(window.location.hash) ?? examples[0].source);
  const [shareMessage, setShareMessage] = useState('');
  const { state, run, reset } = useExecution();
  const health = useHealth();
  const editor = useRef<EditorHandle>(null);

  // Editing moves the code away from the positions of the last run.
  const diagnostic = state.status === 'done' && state.source === code ? state.result.diagnostic : null;

  const changeCode = (next: string) => {
    setCode(next);
    setShareMessage('');
  };

  const replaceCode = (next: string) => {
    changeCode(next);
    reset();
  };

  const share = async () => {
    window.history.replaceState(null, '', toHash(code));
    try {
      await navigator.clipboard.writeText(window.location.href);
      setShareMessage('Link copied');
    } catch {
      setShareMessage('Copy the link from the address bar');
    }
  };

  return (
    <>
      <Header
        health={health}
        examples={examples}
        running={state.status === 'loading'}
        shareMessage={shareMessage}
        onSelectExample={({ source }: Example) => replaceCode(source)}
        onRun={() => void run(code)}
        onClear={() => replaceCode('')}
        onShare={() => void share()}
      />
      <main>
        <section className="card" aria-label="Code">
          <h2 className="card-title">Code Editor</h2>
          <Editor
            ref={editor}
            value={code}
            diagnostic={diagnostic}
            onChange={changeCode}
            onRun={() => void run(code)}
          />
          <footer>{state.status === 'done' ? <Stats {...state.result.stats} /> : 'Ready'}</footer>
        </section>
        <section className="card" aria-label="Results">
          <Results state={state} onGoTo={(position) => editor.current?.goTo(position)} />
        </section>
      </main>
    </>
  );
}

function Stats({ tokens, instructions, steps }: { tokens: number; instructions: number; steps: number }) {
  return `Tokens: ${tokens} | VM instructions: ${instructions} | Executed: ${steps} ops`;
}
