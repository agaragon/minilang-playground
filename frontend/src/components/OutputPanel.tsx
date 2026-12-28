import type { Diagnostic, Execution, Position } from '../api/types';
import { excerptOf } from '../lib/position';

interface Props {
  source: string;
  result: Execution;
  onGoTo(position: Position): void;
}

export function OutputPanel({ source, result, onGoTo }: Props) {
  return (
    <>
      {result.diagnostic && <DiagnosticView source={source} diagnostic={result.diagnostic} onGoTo={onGoTo} />}

      <h2>Output</h2>
      {result.output.length > 0 ? (
        <pre className="console" data-testid="output">
          {result.output.join('\n')}
        </pre>
      ) : (
        <p className="hint">The program printed nothing.</p>
      )}

      {result.variables.length > 0 && (
        <>
          <h2>Variables</h2>
          <table>
            <tbody>
              {result.variables.map(({ name, value }) => (
                <tr key={name}>
                  <th scope="row">{name}</th>
                  <td className="number">{value}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </>
      )}
    </>
  );
}

const phaseTitles: Record<Diagnostic['phase'], string> = {
  lexer: 'Lexer error',
  parser: 'Syntax error',
  compiler: 'Compile error',
  runtime: 'Runtime error',
};

function DiagnosticView({ source, diagnostic, onGoTo }: Omit<Props, 'result'> & { diagnostic: Diagnostic }) {
  const { start } = diagnostic.span;
  const { before, highlighted, after } = excerptOf(source, diagnostic.span);

  return (
    <div className="diagnostic" role="alert">
      <p>
        <strong>{phaseTitles[diagnostic.phase]}:</strong> {diagnostic.message}
      </p>
      <pre>
        <span className="line-number">{start.line}</span>
        {before}
        <mark>{highlighted || ' '}</mark>
        {after}
      </pre>
      <button type="button" className="link" onClick={() => onGoTo(start)}>
        Go to line {start.line}, column {start.column}
      </button>
    </div>
  );
}
