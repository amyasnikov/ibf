import type { ReactNode } from 'react';
import { ChevronRight } from 'lucide-react';
import { Link } from 'react-router-dom';

import { StatusBadge, type StatusTone } from './status-badge';

type Breadcrumb = {
  label: string;
  to?: string;
};

export function PageHeader({
  title,
  description,
  breadcrumbs,
  badge,
  actions,
  metadata,
}: {
  title: string;
  description?: ReactNode;
  breadcrumbs?: Breadcrumb[];
  badge?: { label: string; tone?: StatusTone };
  actions?: ReactNode;
  metadata?: ReactNode;
}) {
  return (
    <header className="border-b border-slate-200 bg-white px-6 py-5 sm:px-8">
      {breadcrumbs && breadcrumbs.length > 0 ? (
        <nav
          aria-label="Breadcrumb"
          className="mb-3 flex items-center gap-1.5 text-sm text-slate-500"
        >
          {breadcrumbs.map((breadcrumb, index) => (
            <span className="flex items-center gap-1.5" key={breadcrumb.label}>
              {index > 0 ? (
                <ChevronRight aria-hidden="true" className="size-3.5" />
              ) : null}
              {breadcrumb.to ? (
                <Link
                  className="hover:text-slate-900 hover:underline"
                  to={breadcrumb.to}
                >
                  {breadcrumb.label}
                </Link>
              ) : (
                <span aria-current="page">{breadcrumb.label}</span>
              )}
            </span>
          ))}
        </nav>
      ) : null}
      <div className="flex flex-wrap items-start justify-between gap-4">
        <div>
          <div className="flex flex-wrap items-center gap-3">
            <h1 className="text-2xl font-semibold tracking-tight text-slate-950">
              {title}
            </h1>
            {badge ? (
              <StatusBadge tone={badge.tone}>{badge.label}</StatusBadge>
            ) : null}
          </div>
          {description ? (
            <p className="mt-2 max-w-3xl text-sm text-slate-600">
              {description}
            </p>
          ) : null}
          {metadata ? (
            <div className="mt-2 text-xs text-slate-500">{metadata}</div>
          ) : null}
        </div>
        {actions ? (
          <div className="flex flex-wrap items-center gap-2">{actions}</div>
        ) : null}
      </div>
    </header>
  );
}
