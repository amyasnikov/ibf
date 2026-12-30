import { useMemo, useState } from 'react';
import CodeMirror from '@uiw/react-codemirror';
import { json } from '@codemirror/lang-json';
import { yaml } from '@codemirror/lang-yaml';

import { formatJsonForView, formatYamlForView } from './json-file-view';

type Format = 'json' | 'yaml';

export function JsonFileViewer({
  value,
  label,
  minHeight = '360px',
  maxHeight = '70vh',
}: {
  value: unknown;
  label: string;
  minHeight?: string;
  maxHeight?: string;
}) {
  const [format, setFormat] = useState<Format>('json');
  const [yamlCache, setYamlCache] = useState<{
    source: unknown;
    text: string;
  } | null>(null);
  const jsonText = useMemo(() => formatJsonForView(value), [value]);
  const extensions = useMemo(
    () => [format === 'json' ? json() : yaml()],
    [format],
  );
  const text =
    format === 'json'
      ? jsonText
      : yamlCache && yamlCache.source === value
        ? yamlCache.text
        : '';

  function selectFormat(next: Format) {
    if (next === 'yaml' && yamlCache?.source !== value) {
      setYamlCache({ source: value, text: formatYamlForView(value) });
    }
    setFormat(next);
  }

  return (
    <div>
      <div className="mb-2 flex items-center justify-between gap-3">
        <span className="text-sm font-medium text-slate-800">{label}</span>
        <div className="inline-flex rounded-md border border-slate-300 p-0.5">
          {(['json', 'yaml'] as const).map((option) => (
            <button
              aria-pressed={format === option}
              className={`rounded px-2 py-1 text-xs font-medium uppercase ${
                format === option
                  ? 'bg-slate-900 text-white'
                  : 'text-slate-600 hover:bg-slate-100'
              }`}
              key={option}
              onClick={() => selectFormat(option)}
              type="button"
            >
              {option}
            </button>
          ))}
        </div>
      </div>
      <div className="overflow-hidden rounded-md border border-slate-300">
        <CodeMirror
          aria-label={label}
          basicSetup={{ lineNumbers: true, foldGutter: true }}
          editable={false}
          extensions={extensions}
          maxHeight={maxHeight}
          minHeight={minHeight}
          value={text}
        />
      </div>
    </div>
  );
}
