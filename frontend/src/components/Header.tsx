import type { Example } from '../examples';
import type { Health } from '../hooks/useHealth';

const healthLabels: Record<Health, string> = {
  checking: 'Backend: Checking…',
  connected: 'Backend: Connected',
  offline: 'Backend: Offline',
};

interface Props {
  health: Health;
  examples: Example[];
  running: boolean;
  shareMessage: string;
  onSelectExample(example: Example): void;
  onRun(): void;
  onClear(): void;
  onShare(): void;
}

export function Header(props: Props) {
  return (
    <header className="header">
      <div className="brand">
        <img src="/favicon.svg" alt="" width="32" height="32" />
        <div>
          <h1>MiniLang</h1>
          <p>Playground &amp; VM Visualizer</p>
        </div>
        <span className={`badge badge-${props.health}`} role="status">
          {healthLabels[props.health]}
        </span>
      </div>

      <div className="actions">
        <label>
          <span>Examples:</span>
          <select
            value=""
            onChange={(event) => {
              const example = props.examples.find(({ name }) => name === event.target.value);
              if (example) props.onSelectExample(example);
            }}
          >
            <option value="" disabled>
              Load an example…
            </option>
            {props.examples.map(({ name }) => (
              <option key={name}>{name}</option>
            ))}
          </select>
        </label>
        <button type="button" className="primary" onClick={props.onRun} disabled={props.running}>
          {props.running ? 'Running…' : 'Run (Ctrl+Enter)'}
        </button>
        <button type="button" onClick={props.onClear}>
          Clear
        </button>
        <button type="button" onClick={props.onShare}>
          Share Link
        </button>
        <span className="share-message" role="status">
          {props.shareMessage}
        </span>
      </div>
    </header>
  );
}
