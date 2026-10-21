import { useState } from 'react';
import { LockKeyhole } from 'lucide-react';

import type { AuditChange, AuditEntry } from '../../api/types';
import { EmptyState } from '../../components/page';
import {
  changeLines,
  classifyChanges,
  collapseContext,
  formatPath,
  parsePointer,
  type DiffLine,
} from './diff';
import { objectTypeLabel } from './model';

const lineStyles = {
  context: { gutter: ' ', row: 'text-slate-700', label: 'unchanged' },
  remove: {
    gutter: '-',
    row: 'bg-red-50 text-red-800',
    label: 'removed',
  },
  add: {
    gutter: '+',
    row: 'bg-emerald-50 text-emerald-800',
    label: 'added',
  },
} as const;

const opLabels: Record<string, string> = {
  add: 'added',
  remove: 'removed',
  replace: 'changed',
};

function DiffLines({ lines }: { lines: DiffLine[] }) {
  return (
    <div className="overflow-x-auto font-mono text-xs leading-5">
      <table className="w-full border-collapse">
        <tbody>
          {lines.map((line, index) =>
            line.kind === 'skip' ? null : (
              <tr className={lineStyles[line.kind].row} key={index}>
                <td
                  aria-label={lineStyles[line.kind].label}
                  className="w-6 select-none px-2 text-center align-top opacity-70"
                >
                  {lineStyles[line.kind].gutter}
                </td>
                <td className="whitespace-pre pr-4">{line.text}</td>
              </tr>
            ),
          )}
        </tbody>
      </table>
    </div>
  );
}

function DiffHunk({ title, change }: { title: string; change: AuditChange }) {
  const [expanded, setExpanded] = useState(false);
  const lines = changeLines(change);
  const collapsed = collapseContext(lines);
  const hidden = collapsed.reduce(
    (total, line) => total + (line.kind === 'skip' ? line.count : 0),
    0,
  );
  const shown = expanded ? lines : collapsed;

  return (
    <section className="overflow-hidden rounded-md border border-slate-200">
      <header className="flex items-center justify-between gap-3 border-b border-slate-200 bg-slate-50 px-3 py-2">
        <h3 className="min-w-0 truncate font-mono text-xs font-semibold text-slate-800">
          {title}
        </h3>
        <span className="shrink-0 text-xs text-slate-500">
          {opLabels[change.op ?? ''] ?? change.op}
        </span>
      </header>
      {lines.length === 0 ? (
        <p className="px-3 py-2 text-xs text-slate-500">No value recorded.</p>
      ) : (
        <>
          <DiffLines lines={shown} />
          {hidden > 0 ? (
            <button
              className="w-full border-t border-slate-200 bg-slate-50 px-3 py-1 text-left text-xs text-blue-700 hover:bg-slate-100"
              onClick={() => setExpanded(!expanded)}
              type="button"
            >
              {expanded
                ? 'Hide unchanged lines'
                : `Show ${hidden} unchanged ${hidden === 1 ? 'line' : 'lines'}`}
            </button>
          ) : null}
        </>
      )}
    </section>
  );
}

export function AuditDiffView({ entry }: { entry: AuditEntry }) {
  const { root, fields, cascade } = classifyChanges(entry.diff);
  const secrets = entry.diff?.secret_changes ?? [];
  const objectType = objectTypeLabel(entry.object?.entity_type);

  if (!root && fields.length === 0 && cascade.length === 0 && !secrets.length) {
    return (
      <EmptyState
        description="This entry has no recorded field changes."
        title="No changes"
      />
    );
  }

  return (
    <div className="space-y-4 p-5">
      {root ? (
        <DiffHunk
          change={root}
          title={`${root.op === 'remove' ? 'Deleted' : 'Created'} ${objectType.toLowerCase()} #${parsePointer(root.path)[1]}`}
        />
      ) : null}
      {fields.map(({ change, label }, index) => (
        <DiffHunk change={change} key={index} title={label} />
      ))}
      {secrets.length > 0 ? (
        <section aria-labelledby="audit-secret-changes">
          <h3
            className="mb-2 text-sm font-semibold text-slate-900"
            id="audit-secret-changes"
          >
            Secret changes
          </h3>
          <ul className="divide-y divide-slate-100 rounded-md border border-slate-200">
            {secrets.map((path) => (
              <li
                className="flex items-center gap-2 px-3 py-2 text-xs"
                key={path}
              >
                <LockKeyhole
                  aria-hidden="true"
                  className="size-3.5 text-amber-600"
                />
                <span className="font-mono text-slate-800">
                  {formatPath(parsePointer(path).slice(2))}
                </span>
                <span className="text-slate-500">value changed (hidden)</span>
              </li>
            ))}
          </ul>
        </section>
      ) : null}
      {cascade.length > 0 ? (
        <section aria-labelledby="audit-cascade">
          <h3
            className="mb-2 text-sm font-semibold text-slate-900"
            id="audit-cascade"
          >
            Also deleted
          </h3>
          <ul className="divide-y divide-slate-100 rounded-md border border-slate-200">
            {cascade.map((item, index) => (
              <li
                className="flex items-center gap-2 px-3 py-2 text-sm"
                key={`${item.entity_type}-${item.id ?? index}`}
              >
                <span className="text-xs text-slate-500">
                  {objectTypeLabel(item.entity_type)}
                </span>
                <span className="text-red-800 line-through">
                  {item.name?.trim() || `#${item.id ?? '?'}`}
                </span>
                {item.id ? (
                  <span className="font-mono text-xs text-slate-500">
                    #{item.id}
                  </span>
                ) : null}
              </li>
            ))}
          </ul>
        </section>
      ) : null}
    </div>
  );
}
