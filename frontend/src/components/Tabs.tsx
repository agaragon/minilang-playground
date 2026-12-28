import { useId, useState, type KeyboardEvent, type ReactNode } from 'react';

export interface Tab {
  id: string;
  label: string;
  content: ReactNode;
}

export function Tabs({ label, tabs }: { label: string; tabs: [Tab, ...Tab[]] }) {
  const prefix = useId();
  const [selectedId, setSelectedId] = useState(tabs[0].id);
  const selected = tabs.find(({ id }) => id === selectedId) ?? tabs[0];

  const onKeyDown = (event: KeyboardEvent) => {
    const step = { ArrowRight: 1, ArrowLeft: -1 }[event.key];
    if (!step) return;
    const next = tabs.at((tabs.indexOf(selected) + step) % tabs.length)!;
    setSelectedId(next.id);
    document.getElementById(`${prefix}-tab-${next.id}`)?.focus();
  };

  return (
    <>
      <div className="tabs" role="tablist" aria-label={label} onKeyDown={onKeyDown}>
        {tabs.map(({ id, label: tabLabel }) => (
          <button
            key={id}
            type="button"
            role="tab"
            id={`${prefix}-tab-${id}`}
            aria-controls={`${prefix}-panel`}
            aria-selected={id === selected.id}
            tabIndex={id === selected.id ? 0 : -1}
            onClick={() => setSelectedId(id)}
          >
            {tabLabel}
          </button>
        ))}
      </div>
      <div
        className="tab-panel"
        role="tabpanel"
        id={`${prefix}-panel`}
        aria-labelledby={`${prefix}-tab-${selected.id}`}
        tabIndex={0}
      >
        {selected.content}
      </div>
    </>
  );
}
