import type { AuditChange, AuditDiff } from '../../api/types';

export type DiffLine =
  | { kind: 'context' | 'remove' | 'add'; text: string }
  | { kind: 'skip'; count: number };

export type FieldChange = {
  change: AuditChange;
  // Path below the changed entity, such as `values/region`.
  label: string;
};

export type CascadeItem = {
  entity_type?: string;
  id?: number;
  name?: string;
};

export type ClassifiedChanges = {
  root?: AuditChange;
  fields: FieldChange[];
  cascade: CascadeItem[];
};

// Line diffs beyond this many cells fall back to a full remove/add listing.
const MAX_DIFF_CELLS = 4_000_000;
const CONTEXT_RADIUS = 3;

export function parsePointer(path: string | undefined): string[] {
  if (!path) return [];
  return path
    .split('/')
    .slice(1)
    .map((segment) => segment.replaceAll('~1', '/').replaceAll('~0', '~'));
}

export function formatPath(segments: string[]): string {
  if (segments.length === 0) return '/';
  return segments
    .map((segment) => (segment === '-' ? '[append]' : segment))
    .join('/');
}

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === 'object' && value !== null && !Array.isArray(value);
}

function cascadeItem(change: AuditChange, segments: string[]): CascadeItem {
  const old = isRecord(change.old) ? change.old : {};
  const id = Number(old.id ?? segments[1]);
  return {
    entity_type:
      typeof old.entity_type === 'string' ? old.entity_type : segments[0],
    id: Number.isInteger(id) && id > 0 ? id : undefined,
    name: typeof old.name === 'string' ? old.name : undefined,
  };
}

export function classifyChanges(
  diff: AuditDiff | undefined,
): ClassifiedChanges {
  const result: ClassifiedChanges = { fields: [], cascade: [] };
  let prefix: string[] | undefined;
  for (const change of diff?.changes ?? []) {
    const segments = parsePointer(change.path);
    if (segments.length === 2) {
      if (!result.root && result.fields.length === 0) {
        result.root = change;
        prefix = segments;
      } else if (change.op === 'remove') {
        result.cascade.push(cascadeItem(change, segments));
      } else {
        result.fields.push({ change, label: formatPath(segments) });
      }
      continue;
    }
    prefix ??= segments.slice(0, 2);
    const owned =
      segments.length > 2 &&
      segments[0] === prefix[0] &&
      segments[1] === prefix[1];
    result.fields.push({
      change,
      label: formatPath(owned ? segments.slice(2) : segments),
    });
  }
  return result;
}

function sortKeys(value: unknown): unknown {
  if (Array.isArray(value)) return value.map(sortKeys);
  if (!isRecord(value)) return value;
  return Object.fromEntries(
    Object.keys(value)
      .sort()
      .map((key) => [key, sortKeys(value[key])]),
  );
}

export function jsonLines(value: unknown): string[] {
  if (value === undefined) return [];
  return JSON.stringify(sortKeys(value), null, 2).split('\n');
}

export function lineDiff(before: string[], after: string[]): DiffLine[] {
  const n = before.length;
  const m = after.length;
  if (n * m > MAX_DIFF_CELLS) {
    return [
      ...before.map((text) => ({ kind: 'remove' as const, text })),
      ...after.map((text) => ({ kind: 'add' as const, text })),
    ];
  }
  // lcs[i][j] is the LCS length of before[i:] and after[j:].
  const lcs = Array.from({ length: n + 1 }, () => new Int32Array(m + 1));
  for (let i = n - 1; i >= 0; i--) {
    for (let j = m - 1; j >= 0; j--) {
      lcs[i][j] =
        before[i] === after[j]
          ? lcs[i + 1][j + 1] + 1
          : Math.max(lcs[i + 1][j], lcs[i][j + 1]);
    }
  }
  const result: DiffLine[] = [];
  let i = 0;
  let j = 0;
  while (i < n && j < m) {
    if (before[i] === after[j]) {
      result.push({ kind: 'context', text: before[i] });
      i++;
      j++;
    } else if (lcs[i + 1][j] >= lcs[i][j + 1]) {
      result.push({ kind: 'remove', text: before[i++] });
    } else {
      result.push({ kind: 'add', text: after[j++] });
    }
  }
  while (i < n) result.push({ kind: 'remove', text: before[i++] });
  while (j < m) result.push({ kind: 'add', text: after[j++] });
  return result;
}

function isContainer(value: unknown): boolean {
  return typeof value === 'object' && value !== null;
}

export function changeLines(change: AuditChange): DiffLine[] {
  if (change.op === 'add') {
    return jsonLines(change.value).map((text) => ({ kind: 'add', text }));
  }
  if (change.op === 'remove') {
    return jsonLines(change.old).map((text) => ({ kind: 'remove', text }));
  }
  if (isContainer(change.old) && isContainer(change.value)) {
    return lineDiff(jsonLines(change.old), jsonLines(change.value));
  }
  return [
    ...jsonLines(change.old).map((text) => ({ kind: 'remove' as const, text })),
    ...jsonLines(change.value).map((text) => ({ kind: 'add' as const, text })),
  ];
}

// Collapses unchanged runs that are farther than `radius` lines from a change.
export function collapseContext(
  lines: DiffLine[],
  radius = CONTEXT_RADIUS,
): DiffLine[] {
  const changed = lines.map((line) => line.kind !== 'context');
  if (!changed.includes(true)) return lines;
  const near = (index: number) => {
    for (
      let k = Math.max(0, index - radius);
      k <= Math.min(lines.length - 1, index + radius);
      k++
    ) {
      if (changed[k]) return true;
    }
    return false;
  };
  const result: DiffLine[] = [];
  let skipped = 0;
  lines.forEach((line, index) => {
    if (line.kind === 'context' && !near(index)) {
      skipped++;
      return;
    }
    if (skipped > 0) result.push({ kind: 'skip', count: skipped });
    skipped = 0;
    result.push(line);
  });
  if (skipped > 0) result.push({ kind: 'skip', count: skipped });
  return result;
}
