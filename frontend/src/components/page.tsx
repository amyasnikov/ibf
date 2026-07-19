import type { ReactNode } from 'react';
import { Inbox } from 'lucide-react';

export function PageContent({ children }: { children: ReactNode }) {
  return <main className="space-y-6 p-6 sm:p-8">{children}</main>;
}

export function Panel({
  children,
  title,
  description,
  actions,
}: {
  children: ReactNode;
  title?: string;
  description?: string;
  actions?: ReactNode;
}) {
  return (
    <section className="rounded-lg border border-slate-200 bg-white shadow-sm">
      {title || description || actions ? (
        <header className="flex flex-wrap items-start justify-between gap-3 border-b border-slate-200 px-5 py-4">
          <div>
            {title ? (
              <h2 className="font-semibold text-slate-950">{title}</h2>
            ) : null}
            {description ? (
              <p className="mt-1 text-sm text-slate-600">{description}</p>
            ) : null}
          </div>
          {actions}
        </header>
      ) : null}
      {children}
    </section>
  );
}

export function EmptyState({
  title,
  description,
  action,
}: {
  title: string;
  description?: string;
  action?: ReactNode;
}) {
  return (
    <div className="grid min-h-56 place-items-center px-6 py-10 text-center">
      <div>
        <Inbox aria-hidden="true" className="mx-auto size-8 text-slate-400" />
        <h2 className="mt-3 text-sm font-semibold text-slate-900">{title}</h2>
        {description ? (
          <p className="mx-auto mt-1 max-w-md text-sm text-slate-500">
            {description}
          </p>
        ) : null}
        {action ? <div className="mt-4">{action}</div> : null}
      </div>
    </div>
  );
}

export function DetailGrid({
  items,
  className,
}: {
  items: { label: string; value: ReactNode }[];
  className?: string;
}) {
  return (
    <dl
      className={['grid gap-x-8 gap-y-5 p-5 sm:grid-cols-2', className]
        .filter(Boolean)
        .join(' ')}
    >
      {items.map((item) => (
        <div key={item.label}>
          <dt className="text-xs font-medium uppercase tracking-wide text-slate-500">
            {item.label}
          </dt>
          <dd className="mt-1 text-sm text-slate-900">{item.value ?? '—'}</dd>
        </div>
      ))}
    </dl>
  );
}
