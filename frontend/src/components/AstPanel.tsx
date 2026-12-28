import { useState } from 'react';
import type { AstNode } from '../api/types';

/**
 * Deeper nodes start collapsed and are not rendered until opened, because a
 * long chain such as 1 + 1 + 1 + … can be a thousand levels deep.
 */
export const OPEN_DEPTH = 12;

export function AstPanel({ ast }: { ast: AstNode }) {
  return (
    <ul className="tree">
      <TreeNode node={ast} depth={0} />
    </ul>
  );
}

function TreeNode({ node, depth }: { node: AstNode; depth: number }) {
  const [open, setOpen] = useState(depth < OPEN_DEPTH);
  const children = node.children ?? [];

  const title = (
    <>
      {node.type} {node.label && <span className="label">{node.label}</span>}
    </>
  );

  if (children.length === 0) {
    return <li className="leaf">{title}</li>;
  }
  return (
    <li>
      <button type="button" aria-expanded={open} onClick={() => setOpen(!open)}>
        {title}
      </button>
      {open && (
        <ul>
          {children.map((child, index) => (
            <TreeNode key={index} node={child} depth={depth + 1} />
          ))}
        </ul>
      )}
    </li>
  );
}
