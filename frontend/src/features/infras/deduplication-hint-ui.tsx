import { Info } from 'lucide-react';

import {
  scopeDeduplicatorHint,
  type InfraDeduplicationSettings,
} from './deduplication-hint';

export function ScopeDeduplicatorHint({
  id,
  infra,
}: {
  id: string;
  infra?: InfraDeduplicationSettings | null;
}) {
  return (
    <span className="mt-1 block text-xs text-slate-500" id={id}>
      {scopeDeduplicatorHint(infra)}
    </span>
  );
}

export function FieldHint({ text }: { text: string }) {
  return (
    <button
      aria-label={text}
      className="inline-flex text-slate-400 transition hover:text-slate-600 focus-visible:rounded-sm focus-visible:outline-2 focus-visible:outline-offset-1 focus-visible:outline-blue-600"
      title={text}
      type="button"
    >
      <Info aria-hidden="true" className="size-3.5" />
    </button>
  );
}
