import { useEffect, useRef, useState, type ReactNode } from 'react';
import CodeMirror from '@uiw/react-codemirror';
import { json } from '@codemirror/lang-json';
import { javascript } from '@codemirror/lang-javascript';
import { yaml } from '@codemirror/lang-yaml';
import { parse, stringify } from 'yaml';

type Format = 'yaml' | 'json';

function serialize(value: unknown, format: Format): string {
  return format === 'json'
    ? JSON.stringify(value ?? {}, null, 2)
    : stringify(value ?? {});
}

export function StructuredEditor({
  value,
  onChange,
  onValidityChange,
  label,
  hideLabel = false,
  disabled = false,
  defaultFormat = 'yaml',
  minHeight = '240px',
}: {
  value: unknown;
  onChange: (value: unknown) => void;
  onValidityChange?: (valid: boolean) => void;
  label: string;
  hideLabel?: boolean;
  disabled?: boolean;
  defaultFormat?: Format;
  minHeight?: string;
}) {
  const [format, setFormat] = useState<Format>(defaultFormat);
  const [text, setText] = useState(() => serialize(value, defaultFormat));
  const [error, setError] = useState<string>();
  const lastValue = useRef(value);
  const lastFormat = useRef(format);

  useEffect(() => {
    if (value !== lastValue.current || format !== lastFormat.current) {
      setText(serialize(value, format));
      setError(undefined);
      onValidityChange?.(true);
    }
    lastValue.current = value;
    lastFormat.current = format;
  }, [value, format, onValidityChange]);

  function change(next: string) {
    setText(next);
    try {
      const parsed = format === 'json' ? JSON.parse(next) : parse(next);
      lastValue.current = parsed;
      setError(undefined);
      onValidityChange?.(true);
      onChange(parsed);
    } catch (caught) {
      setError(caught instanceof Error ? caught.message : 'Invalid document');
      onValidityChange?.(false);
    }
  }

  return (
    <div>
      <div className="mb-2 flex items-center justify-between gap-3">
        <span
          className={
            hideLabel ? 'sr-only' : 'text-sm font-medium text-slate-800'
          }
        >
          {label}
        </span>
        <div className="inline-flex rounded-md border border-slate-300 p-0.5">
          {(['yaml', 'json'] as const).map((option) => (
            <button
              aria-pressed={format === option}
              className={`rounded px-2 py-1 text-xs font-medium uppercase ${
                format === option
                  ? 'bg-slate-900 text-white'
                  : 'text-slate-600 hover:bg-slate-100'
              }`}
              key={option}
              onClick={() => setFormat(option)}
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
          editable={!disabled}
          extensions={[format === 'json' ? json() : yaml()]}
          minHeight={minHeight}
          onChange={change}
          value={text}
        />
      </div>
      {error ? (
        <p className="mt-1.5 text-sm text-red-700" role="alert">
          {error}
        </p>
      ) : null}
    </div>
  );
}

export function CodeEditor({
  value,
  onChange,
  label,
  disabled = false,
  javascriptMode = false,
  minHeight = '360px',
  readOnlyMaxHeight = '70vh',
  hint,
  editorClassName,
}: {
  value: string;
  onChange: (value: string) => void;
  label: string;
  disabled?: boolean;
  javascriptMode?: boolean;
  minHeight?: string;
  /** Read-only editors grow with their content up to this height, then scroll. */
  readOnlyMaxHeight?: string;
  hint?: ReactNode;
  editorClassName?: string;
}) {
  const readOnlySurfaceClass = disabled
    ? 'border-slate-200 bg-slate-200 [&_.cm-editor]:!min-h-full [&_.cm-editor]:h-full [&_.cm-editor]:bg-slate-200 [&_.cm-scroller]:!min-h-full [&_.cm-scroller]:h-full [&_.cm-scroller]:bg-slate-200 [&_.cm-content]:bg-slate-200'
    : '';

  return (
    <div>
      <label className="mb-2 block text-sm font-medium text-slate-800">
        {label}
      </label>
      <div
        className={`overflow-hidden rounded-md border border-slate-300 ${readOnlySurfaceClass} ${editorClassName ?? ''}`}
        style={disabled ? { minHeight } : undefined}
      >
        <CodeMirror
          aria-label={label}
          basicSetup={{ lineNumbers: !disabled, foldGutter: !disabled }}
          editable={!disabled}
          extensions={javascriptMode ? [javascript()] : []}
          maxHeight={disabled ? readOnlyMaxHeight : undefined}
          minHeight={minHeight}
          onChange={onChange}
          value={value}
        />
      </div>
      {hint ? <p className="mt-1.5 text-xs text-slate-500">{hint}</p> : null}
    </div>
  );
}
