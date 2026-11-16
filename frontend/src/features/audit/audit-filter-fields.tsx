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
import { DateTimeField } from './date-time-field';
import type { AuditFilterDraft } from './filters';
import {
  actionLabel,
  auditSourceOptions,
  objectTypeLabel,
  workflowLabel,
} from './model';

// EntityPicker only accepts positive integer values, so option N is `options[N - 1]`.
function StringMultiPicker({
  id,
  label,
  placeholder,
  options,
  optionLabel,
  values,
  onChange,
}: {
  id: string;
  label: string;
  placeholder: string;
  options: readonly string[];
  optionLabel: (value: string) => string;
  values: string[];
  onChange: (values: string[]) => void;
}) {
  return (
    <div>
      <label className="mb-1 block text-sm font-medium" htmlFor={id}>
        {label}
      </label>
      <EntityPicker
        aria-label={label}
        id={id}
        multiple
        onValuesChange={(indexes) =>
          onChange(indexes.map((index) => options[index - 1]))
        }
        options={options.map((value, index) => ({
          value: index + 1,
          label: optionLabel(value),
        }))}
        placeholder={placeholder}
        values={values
          .map((value) => options.indexOf(value) + 1)
          .filter((index) => index > 0)}
      />
    </div>
  );
}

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

type Identified = { id?: number };

function ContextPicker<Item extends Identified>({
  id,
  label,
  value,
  onChange,
  get,
  list,
  sort = 'name',
  itemLabel,
}: {
  id: string;
  label: string;
  value?: number;
  onChange: (value: number | undefined) => void;
  get: (id: number) => Promise<Item>;
  list: (
    params: { page: number; size: number; q: string; sort: string },
    signal: AbortSignal,
  ) => Promise<{ items?: Item[]; last_page?: boolean }>;
  sort?: string;
  itemLabel: (item: Item) => string | undefined;
}) {
  const selected = useQuery({
    queryKey: ['audit-filter-context', id, value],
    queryFn: () => get(value!),
    enabled: value !== undefined,
  });
  const optionLabel = (item: Item) => itemLabel(item) || `#${item.id}`;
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
              { page, size: ENTITY_PICKER_PAGE_SIZE, q: query, sort },
              signal,
            ),
            (item) => ({ value: item.id!, label: optionLabel(item) }),
          )
        }
        onValueChange={onChange}
        placeholder={`Any ${label.toLowerCase()}`}
        queryKey={['audit-filter-context', id]}
        selectedOption={
          value === undefined
            ? undefined
            : {
                value,
                label: selected.data ? optionLabel(selected.data) : `#${value}`,
              }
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
  const options = auditSourceOptions(source);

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
        options={options.actions}
        values={draft.actions}
      />
      {options.objectTypes.length > 0 ? (
        <StringMultiPicker
          id="audit-filter-object-types"
          label="Object types"
          onChange={(objectTypes) => set({ objectTypes })}
          optionLabel={objectTypeLabel}
          options={options.objectTypes}
          placeholder="Any object type"
          values={draft.objectTypes}
        />
      ) : null}
      {options.actorFilter ? (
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
      ) : null}
      {options.workflows.length > 0 ? (
        <StringMultiPicker
          id="audit-filter-workflows"
          label="Workflows"
          onChange={(workflows) => set({ workflows })}
          optionLabel={(workflow) => {
            const label = workflowLabel(workflow);
            return label.charAt(0).toUpperCase() + label.slice(1);
          }}
          options={options.workflows}
          placeholder="Any workflow"
          values={draft.workflows}
        />
      ) : null}
      {options.jobFilter ? (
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
      ) : null}
      <div className="grid gap-3 sm:grid-cols-2">
        <DateTimeField
          defaultTime="00:00"
          label="Created after"
          onChange={(createdAfter) => set({ createdAfter })}
          value={draft.createdAfter}
        />
        <DateTimeField
          defaultTime="23:59"
          label="Created before"
          onChange={(createdBefore) => set({ createdBefore })}
          value={draft.createdBefore}
        />
      </div>
      {options.contextFilters ? (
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
            itemLabel={(team) =>
              team.short_name && `${team.short_name} — ${team.full_name}`
            }
            label="Team"
            sort="short_name"
            list={listTeamOptions}
            onChange={(contextTeam) => set({ contextTeam })}
            value={draft.contextTeam}
          />
          <ContextPicker
            get={getInfra}
            id="audit-filter-infra"
            itemLabel={(infra) => infra.name}
            label="Infra"
            list={listInfraOptions}
            onChange={(contextInfra) => set({ contextInfra })}
            value={draft.contextInfra}
          />
          <ContextPicker
            get={getScope}
            id="audit-filter-scope"
            itemLabel={(scope) => scope.name}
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
