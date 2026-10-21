import { useQuery } from '@tanstack/react-query';

import {
  ENTITY_PICKER_PAGE_SIZE,
  EntityPicker,
  toEntityPage,
} from '../../components/entity-picker';
import { getTeam } from '../admin/api';
import { UserMultiPicker } from '../admin/user-picker';
import {
  getInfra,
  getScope,
  listInfraOptions,
  listTeamOptions,
} from '../scopes/api';
import { listScopeOptions, type AuditSource } from './api';
import type { AuditFilterDraft } from './filters';
import {
  actionLabel,
  auditActions,
  auditObjectTypes,
  auditWorkflows,
  objectTypeLabel,
  workflowLabel,
} from './model';

function CheckboxGroup({
  legend,
  options,
  values,
  label,
  onChange,
}: {
  legend: string;
  options: readonly string[];
  values: string[];
  label: (value: string) => string;
  onChange: (values: string[]) => void;
}) {
  return (
    <fieldset>
      <legend className="mb-1 block text-sm font-medium">{legend}</legend>
      <div className="flex flex-wrap gap-x-4 gap-y-2">
        {options.map((option) => (
          <label className="flex items-center gap-2 text-sm" key={option}>
            <input
              checked={values.includes(option)}
              className="size-4"
              onChange={(event) =>
                onChange(
                  event.target.checked
                    ? [...values, option]
                    : values.filter((value) => value !== option),
                )
              }
              type="checkbox"
            />
            <span className="capitalize">{label(option)}</span>
          </label>
        ))}
      </div>
    </fieldset>
  );
}

type Named = { id?: number; name?: string };

function ContextPicker({
  id,
  label,
  value,
  onChange,
  get,
  list,
}: {
  id: string;
  label: string;
  value?: number;
  onChange: (value: number | undefined) => void;
  get: (id: number) => Promise<Named>;
  list: (
    params: { page: number; size: number; q: string; sort: string },
    signal: AbortSignal,
  ) => Promise<{ items?: Named[]; last_page?: boolean }>;
}) {
  const selected = useQuery({
    queryKey: ['audit-filter-context', id, value],
    queryFn: () => get(value!),
    enabled: value !== undefined,
  });
  return (
    <div>
      <label className="mb-1 block text-sm font-medium" htmlFor={id}>
        {label}
      </label>
      <EntityPicker
        aria-label={label}
        id={id}
        loadOptions={async (query, page, signal) =>
          toEntityPage(
            await list(
              { page, size: ENTITY_PICKER_PAGE_SIZE, q: query, sort: 'name' },
              signal,
            ),
            (item) => ({ value: item.id!, label: item.name ?? `#${item.id}` }),
          )
        }
        onValueChange={onChange}
        placeholder={`Any ${label.toLowerCase()}`}
        queryKey={['audit-filter-context', id]}
        selectedOption={
          value === undefined
            ? undefined
            : { value, label: selected.data?.name ?? `#${value}` }
        }
        value={value}
      />
    </div>
  );
}

export function AuditFilterFields({
  draft,
  onChange,
  source,
}: {
  draft: AuditFilterDraft;
  onChange: (draft: AuditFilterDraft) => void;
  source: AuditSource;
}) {
  const set = (patch: Partial<AuditFilterDraft>) =>
    onChange({ ...draft, ...patch });

  return (
    <>
      <label className="block text-sm font-medium">
        Search
        <input
          className="icn-input mt-1 w-full"
          onChange={(event) => set({ search: event.target.value })}
          placeholder="Object, actor, or workflow name"
          value={draft.search}
        />
      </label>
      <CheckboxGroup
        label={actionLabel}
        legend="Actions"
        onChange={(actions) => set({ actions })}
        options={auditActions}
        values={draft.actions}
      />
      <CheckboxGroup
        label={objectTypeLabel}
        legend="Object types"
        onChange={(objectTypes) => set({ objectTypes })}
        options={auditObjectTypes}
        values={draft.objectTypes}
      />
      <label className="block text-sm font-medium">
        Object IDs
        <input
          aria-describedby="audit-filter-objects-hint"
          className="icn-input mt-1 w-full"
          inputMode="numeric"
          onChange={(event) => set({ objects: event.target.value })}
          placeholder="e.g. 12, 34"
          value={draft.objects}
        />
        <span
          className="mt-1 block text-xs font-normal text-slate-500"
          id="audit-filter-objects-hint"
        >
          IDs are shared across object types; combine with an object type.
        </span>
      </label>
      <div>
        <label
          className="mb-1 block text-sm font-medium"
          htmlFor="audit-filter-actors"
        >
          Actors
        </label>
        <UserMultiPicker
          id="audit-filter-actors"
          label="Actors"
          onChange={(actors) => set({ actors })}
          values={draft.actors}
        />
      </div>
      <CheckboxGroup
        label={workflowLabel}
        legend="Workflows"
        onChange={(workflows) => set({ workflows })}
        options={auditWorkflows}
        values={draft.workflows}
      />
      <label className="block text-sm font-medium">
        Job IDs
        <input
          className="icn-input mt-1 w-full"
          inputMode="numeric"
          onChange={(event) => set({ jobs: event.target.value })}
          placeholder="e.g. 101, 102"
          value={draft.jobs}
        />
      </label>
      <div className="grid gap-3 sm:grid-cols-2">
        <label className="block text-sm font-medium">
          Created after
          <input
            className="icn-input mt-1 w-full"
            onChange={(event) => set({ createdAfter: event.target.value })}
            type="datetime-local"
            value={draft.createdAfter}
          />
        </label>
        <label className="block text-sm font-medium">
          Created before
          <input
            className="icn-input mt-1 w-full"
            onChange={(event) => set({ createdBefore: event.target.value })}
            type="datetime-local"
            value={draft.createdBefore}
          />
        </label>
      </div>
      {source.kind === 'global' ? (
        <section aria-labelledby="audit-filter-context" className="space-y-3">
          <h3
            className="border-t border-slate-200 pt-4 text-base font-semibold"
            id="audit-filter-context"
          >
            Context
          </h3>
          <p className="text-xs text-slate-500">
            Matches entries of the selected entity and everything under it.
            Entries of deleted entities are not matched.
          </p>
          <ContextPicker
            get={getTeam}
            id="audit-filter-team"
            label="Team"
            list={listTeamOptions}
            onChange={(contextTeam) => set({ contextTeam })}
            value={draft.contextTeam}
          />
          <ContextPicker
            get={getInfra}
            id="audit-filter-infra"
            label="Infra"
            list={listInfraOptions}
            onChange={(contextInfra) => set({ contextInfra })}
            value={draft.contextInfra}
          />
          <ContextPicker
            get={getScope}
            id="audit-filter-scope"
            label="Scope"
            list={listScopeOptions}
            onChange={(contextScope) => set({ contextScope })}
            value={draft.contextScope}
          />
        </section>
      ) : null}
    </>
  );
}
