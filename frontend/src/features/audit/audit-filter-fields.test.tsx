/** @vitest-environment jsdom */

import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { act, useState } from 'react';
import { createRoot } from 'react-dom/client';
import type TomSelect from 'tom-select';
import { expect, it } from 'vitest';

import { AuditFilterFields } from './audit-filter-fields';
import { emptyAuditFilter, type AuditFilterDraft } from './filters';

type SelectWithPicker = HTMLSelectElement & { tomselect: TomSelect };

let latest: AuditFilterDraft = emptyAuditFilter;

function Harness() {
  const [draft, setDraft] = useState(emptyAuditFilter);
  latest = draft;
  return (
    <AuditFilterFields
      draft={draft}
      onChange={setDraft}
      source={{ kind: 'scope', id: 1 }}
    />
  );
}

it('selects the first option of the object type and workflow pickers', async () => {
  const environment = globalThis as { IS_REACT_ACT_ENVIRONMENT?: boolean };
  const previous = environment.IS_REACT_ACT_ENVIRONMENT;
  environment.IS_REACT_ACT_ENVIRONMENT = true;
  const container = document.createElement('div');
  document.body.append(container);
  const root = createRoot(container);
  const client = new QueryClient();
  try {
    await act(async () =>
      root.render(
        <QueryClientProvider client={client}>
          <Harness />
        </QueryClientProvider>,
      ),
    );
    const picker = (id: string) =>
      container.querySelector<SelectWithPicker>(`select#${id}`)!.tomselect;

    await act(async () => {
      picker('audit-filter-workflows').addItem('1');
      picker('audit-filter-workflows').addItem('2');
    });
    expect(latest.workflows).toEqual(['apply_planned', 'do_import']);

    await act(async () => picker('audit-filter-object-types').addItem('1'));
    expect(latest.objectTypes).toEqual(['block']);
    expect(picker('audit-filter-object-types').getValue()).toEqual(['1']);
  } finally {
    await act(async () => root.unmount());
    client.clear();
    container.remove();
    environment.IS_REACT_ACT_ENVIRONMENT = previous;
  }
});
