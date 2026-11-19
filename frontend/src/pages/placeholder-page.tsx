import { CircleHelp, Home } from 'lucide-react';
import { Link } from 'react-router-dom';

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
            <CircleHelp
              aria-hidden="true"
              className="mx-auto size-6 text-slate-400"
            />
            <h2 className="mt-3 text-sm font-semibold text-slate-900">
              Page not found
            </h2>
            <p className="mt-1 max-w-md text-sm text-slate-600">
              The address does not match an InfraBuffet screen. Return home and
              choose a section from the sidebar.
            </p>
            <Link className="icn-button-primary mt-5" to="/">
              <Home aria-hidden="true" className="size-4" />
              Go to Home
            </Link>
          </div>
        </section>
      </main>
    </>
  );
}
