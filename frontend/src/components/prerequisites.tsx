import type { ReactNode } from 'react';
import { ListChecks } from 'lucide-react';

export type Prerequisite = {
  id: string;
  satisfied: boolean;
  description: ReactNode;
  action?: ReactNode;
};

export function Prerequisites({
  items,
  title = 'Prerequisites',
}: {
  items: Prerequisite[];
  title?: string;
}) {
  const missing = items.filter((item) => !item.satisfied);
  if (missing.length === 0) return null;

  return (
    <section
      aria-label={title}
      className="grid min-h-56 place-items-center px-6 py-10 text-center"
    >
      <div className="w-full max-w-md">
        <ListChecks
          aria-hidden="true"
          className="mx-auto size-10 text-slate-400"
        />
        <h2 className="mt-3 text-sm font-semibold text-slate-900">{title}</h2>
        <ul className="mt-2 space-y-5">
          {missing.map((item) => (
            <li key={item.id}>
              <div className="text-sm text-slate-600">{item.description}</div>
              {item.action ? <div className="mt-4">{item.action}</div> : null}
            </li>
          ))}
        </ul>
      </div>
    </section>
  );
}
