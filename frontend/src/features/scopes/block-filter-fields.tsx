import { useQuery } from '@tanstack/react-query';
import { Plus, X } from 'lucide-react';

import {
  ENTITY_PICKER_PAGE_SIZE,
  EntityPicker,
  toEntityPage,
} from '../../components/entity-picker';
import { getTemplate, listTemplateOptions } from './api';
import type { BlockFilterDraft } from './block-filters';

export function BlockFilterFields({
  draft,
  onChange,
  infraId,
  readOnly = false,
}: {
  draft: BlockFilterDraft;
  onChange: (draft: BlockFilterDraft) => void;
  infraId: number;
  readOnly?: boolean;
}) {
  const selectedTemplates = useQuery({
    queryKey: ['block-filter-templates', infraId, draft.templates],
    queryFn: () =>
      Promise.all(draft.templates.map((id) => getTemplate(Number(id)))),
    enabled: draft.templates.length > 0,
  });
  const set = (patch: Partial<BlockFilterDraft>) =>
    onChange({ ...draft, ...patch });

  return (
    <>
      <label className="block text-sm font-medium">
        Search
        <input
          className="icn-input mt-1 w-full"
          disabled={readOnly}
          onChange={(event) => set({ search: event.target.value })}
          value={draft.search}
        />
      </label>
      <div>
        <label
          className="mb-1 block text-sm font-medium"
          htmlFor="block-filter-templates"
        >
          Block templates
        </label>
        <EntityPicker
          aria-label="Block templates"
          disabled={readOnly}
          id="block-filter-templates"
          loadOptions={async (query, page, signal) =>
            toEntityPage(
              await listTemplateOptions(
                infraId,
                { page, size: ENTITY_PICKER_PAGE_SIZE, q: query, sort: 'name' },
                signal,
              ),
              (template) => ({
                value: template.id!,
                label: template.name ?? `Template #${template.id}`,
              }),
            )
          }
          multiple
          onValuesChange={(values) => set({ templates: values.map(String) })}
          placeholder="Search block templates…"
          queryKey={['block-filter-templates', infraId]}
          selectedOptions={draft.templates.map((id) => {
            const template = selectedTemplates.data?.find(
              (item) => item.id === Number(id),
            );
            return {
              value: Number(id),
              label: template?.name ?? `Template #${id}`,
            };
          })}
          values={draft.templates.map(Number)}
        />
      </div>
      <div>
        <label
          className="mb-1 block text-sm font-medium"
          htmlFor="block-filter-name"
        >
          Name
        </label>
        <div className="flex gap-2">
          <select
            aria-label="Name match"
            className="icn-input w-28 shrink-0"
            disabled={readOnly}
            onChange={(event) =>
              set({ nameMode: event.target.value as 'is' | 'regex' })
            }
            value={draft.nameMode}
          >
            <option value="is">is</option>
            <option value="regex">regex</option>
          </select>
          <input
            className="icn-input min-w-0 flex-1"
            id="block-filter-name"
            disabled={readOnly}
            onChange={(event) => set({ name: event.target.value })}
            value={draft.name}
          />
        </div>
      </div>
      <div className="grid gap-3 sm:grid-cols-2">
        <label className="block text-sm font-medium">
          Status
          <select
            className="icn-input mt-1 w-full"
            disabled={readOnly}
            onChange={(event) => set({ status: event.target.value })}
            value={draft.status}
          >
            <option value="">Any</option>
            <option value="new">New</option>
            <option value="applied">Applied</option>
            <option value="changed">Changed</option>
          </select>
        </label>
        <label className="block text-sm font-medium">
          Requires validation
          <select
            className="icn-input mt-1 w-full"
            disabled={readOnly}
            onChange={(event) =>
              set({ requiresValidation: event.target.value })
            }
            value={draft.requiresValidation}
          >
            <option value="">Any</option>
            <option value="true">Yes</option>
            <option value="false">No</option>
          </select>
        </label>
      </div>
      <section aria-labelledby="block-filter-values" className="space-y-3">
        <h3
          className="border-t border-slate-200 pt-4 text-base font-semibold"
          id="block-filter-values"
        >
          Block Values
        </h3>
        {draft.values.map((row, index) => (
          <div className="flex gap-2" key={index}>
            <input
              aria-label={`Field name ${index + 1}`}
              className="icn-input min-w-0 flex-1"
              disabled={readOnly}
              onChange={(event) =>
                set({
                  values: draft.values.map((item, i) =>
                    i === index ? { ...item, key: event.target.value } : item,
                  ),
                })
              }
              placeholder="Field name"
              required
              value={row.key}
            />
            <input
              aria-label={`Field value ${index + 1}`}
              className="icn-input min-w-0 flex-1"
              disabled={readOnly}
              onChange={(event) =>
                set({
                  values: draft.values.map((item, i) =>
                    i === index ? { ...item, value: event.target.value } : item,
                  ),
                })
              }
              placeholder="Field value"
              required
              value={row.value}
            />
            <button
              aria-label={`Remove field value ${index + 1}`}
              className="icn-button-secondary"
              disabled={readOnly}
              onClick={() =>
                set({ values: draft.values.filter((_, i) => i !== index) })
              }
              type="button"
            >
              <X aria-hidden="true" className="size-4" />
            </button>
          </div>
        ))}
        <button
          className="icn-button-secondary"
          disabled={readOnly}
          onClick={() =>
            set({ values: [...draft.values, { key: '', value: '' }] })
          }
          type="button"
        >
          <Plus aria-hidden="true" className="size-4" /> Add value
        </button>
      </section>
    </>
  );
}
