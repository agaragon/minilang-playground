import type { ReactNode } from 'react';
import type { Position } from '../api/types';
import type { ExecutionState } from '../hooks/useExecution';
import { AstPanel } from './AstPanel';
import { BytecodePanel, TokensPanel } from './ListPanels';
import { OutputPanel } from './OutputPanel';
import { Tabs } from './Tabs';

interface Props {
  state: ExecutionState;
  onGoTo(position: Position): void;
}

export function Results({ state, onGoTo }: Props) {
  const { output, tokens, ast, bytecode } = panelContents(state, onGoTo);

  return (
    <Tabs
      label="Results"
      tabs={[
        { id: 'output', label: 'Output', content: output },
        { id: 'tokens', label: 'Tokens', content: tokens },
        { id: 'ast', label: 'AST', content: ast },
        { id: 'bytecode', label: 'Bytecode', content: bytecode },
      ]}
    />
  );
}

type PanelContents = Record<'output' | 'tokens' | 'ast' | 'bytecode', ReactNode>;

function panelContents(state: ExecutionState, onGoTo: Props['onGoTo']): PanelContents {
  switch (state.status) {
    case 'idle':
      return everywhere(<p className="hint">Run the program to see its result.</p>);
    case 'loading':
      return everywhere(
        <p className="hint" role="status">
          Running…
        </p>,
      );
    case 'error':
      return everywhere(
        <div className="diagnostic" role="alert">
          <p>
            <strong>Request failed:</strong> {state.message}
          </p>
        </div>,
      );
    case 'done': {
      const { source, result } = state;
      const missing = <p className="hint">Not available: the program failed in the {result.diagnostic?.phase}.</p>;
      return {
        output: <OutputPanel source={source} result={result} onGoTo={onGoTo} />,
        tokens: result.tokens ? <TokensPanel tokens={result.tokens} /> : missing,
        ast: result.ast ? <AstPanel ast={result.ast} /> : missing,
        bytecode: result.bytecode ? <BytecodePanel bytecode={result.bytecode} /> : missing,
      };
    }
  }
}

function everywhere(content: ReactNode): PanelContents {
  return { output: content, tokens: content, ast: content, bytecode: content };
}
