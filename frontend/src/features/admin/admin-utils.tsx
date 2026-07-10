import type { ReactNode } from 'react';
import { Link } from 'react-router-dom';

import { EmptyState, PageContent, Panel } from '../../components/page';
import { PageHeader } from '../../components/page-header';

export function InvalidAdminEntity({
  entity,
  backTo,
}: {
  entity: string;
  backTo: string;
}) {
  return (
    <>
      <PageHeader title={`Invalid ${entity}`} />
      <PageContent>
        <Panel>
          <EmptyState
            action={
              <Link className="icn-link" to={backTo}>
                Return to {entity}s
              </Link>
            }
            description={`The ${entity} ID in this URL is not valid.`}
            title={`${entity[0]?.toUpperCase()}${entity.slice(1)} not found`}
          />
        </Panel>
      </PageContent>
    </>
  );
}

export function ReadOnlyNotice({ children }: { children: ReactNode }) {
  return (
    <p className="rounded-md border border-slate-200 bg-slate-50 px-3 py-2 text-sm text-slate-600">
      {children}
    </p>
  );
}
