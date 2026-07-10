import { Construction } from 'lucide-react';

import { PageHeader } from '../components/page-header';

export function PlaceholderPage({
  title,
  description,
  breadcrumbs,
}: {
  title: string;
  description: string;
  breadcrumbs?: { label: string; to?: string }[];
}) {
  return (
    <>
      <PageHeader
        breadcrumbs={breadcrumbs}
        description={description}
        title={title}
      />
      <main className="px-6 py-8 sm:px-8">
        <section className="grid min-h-72 place-items-center rounded-lg border border-dashed border-slate-300 bg-white p-8 text-center shadow-sm">
          <div>
            <Construction
              aria-hidden="true"
              className="mx-auto size-6 text-slate-400"
            />
            <h2 className="mt-3 text-sm font-semibold text-slate-900">
              This screen is next
            </h2>
            <p className="mt-1 max-w-md text-sm text-slate-600">
              The application shell and protected navigation are ready. This
              workflow will be implemented in its dedicated milestone.
            </p>
          </div>
        </section>
      </main>
    </>
  );
}
