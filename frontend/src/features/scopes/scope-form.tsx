import { useState, type FormEvent } from 'react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Pencil, Plus, Trash2 } from 'lucide-react';
import { useNavigate } from 'react-router-dom';

import type {
  Infra,
  InfraBrief,
  Scope,
  ScopeCreate,
  ScopeUpdate,
} from '../../api/types';
import { ApiErrorBanner } from '../../components/api-error-banner';
import { DeletePreviewDialog } from '../../components/delete-preview-dialog';
import {
  ENTITY_PICKER_PAGE_SIZE,
  EntityPicker,
  toEntityPage,
} from '../../components/entity-picker';
import { Modal } from '../../components/modal';
import { Panel } from '../../components/page';
import {
  createScope,
  getInfra,
  infraKeys,
  listInfraOptions,
  listProviderOptions,
  listTeamOptions,
  scopeKeys,
  updateScope,
} from './api';
import { canManage, type ScopeRole } from './model';
import { SCOPE_DEDUPLICATOR_HINT } from '../infras/deduplication-hint';
import {
  FieldHint,
  ScopeDeduplicatorHint,
} from '../infras/deduplication-hint-ui';

function optionalID(form: FormData, name: string): number | undefined {
  const value = Number(form.get(name));
  return Number.isInteger(value) && value > 0 ? value : undefined;
}

export function ScopeCreateDialog({
  infras,
  onClose,
}: {
  infras: InfraBrief[];
  onClose: () => void;
}) {
  const queryClient = useQueryClient();
  const [infraId, setInfraId] = useState<number | undefined>(infras[0]?.id);
  const [defaultProvider, setDefaultProvider] = useState<number>();
  const infraQuery = useQuery({
    queryKey: infraKeys.detail(infraId ?? 0),
    queryFn: () => getInfra(infraId!),
    enabled: infraId !== undefined,
  });
  const infra = infras.find((item) => item.id === infraId) ?? infraQuery.data;
  const creation = useMutation({
    mutationFn: createScope,
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: scopeKeys.all });
      onClose();
    },
  });

  function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (creation.isPending) return;
    const form = new FormData(event.currentTarget);
    const grantedTo = optionalID(form, 'granted_to');
    const defaultProvider = optionalID(form, 'default_provider');
    const body: ScopeCreate = {
      infra: infraId ?? 0,
      name: String(form.get('name') ?? ''),
      deduplicator: String(form.get('deduplicator') ?? ''),
      ...(grantedTo ? { granted_to: grantedTo } : {}),
      ...(defaultProvider ? { default_provider: defaultProvider } : {}),
    };
    creation.mutate(body);
  }

  return (
    <Modal
      description="Create a customer workspace under an infra you own."
      onClose={onClose}
      open
      title="Create scope"
    >
      <form noValidate onSubmit={submit}>
        <div className="space-y-4 p-5">
          {creation.error ? <ApiErrorBanner error={creation.error} /> : null}
          <label htmlFor="scope-create-infra">
            <span className="icn-label">Infra</span>
            <EntityPicker
              id="scope-create-infra"
              loadOptions={async (query, page, signal) =>
                toEntityPage(
                  await listInfraOptions(
                    {
                      page,
                      size: ENTITY_PICKER_PAGE_SIZE,
                      q: query,
                      sort: 'name',
                    },
                    signal,
                  ),
                  (item) => ({ value: item.id!, label: item.name ?? '' }),
                )
              }
              onValueChange={(value) => {
                setInfraId(value);
                setDefaultProvider(undefined);
              }}
              placeholder="Select an infra"
              queryKey={['infras', 'scope-create']}
              required
              value={infraId}
              selectedOption={
                infraId
                  ? {
                      value: infraId,
                      label: infra?.name ?? `Infra #${infraId}`,
                    }
                  : undefined
              }
            />
          </label>
          <label>
            <span className="icn-label">Name</span>
            <input className="icn-input" name="name" required />
          </label>
          <div>
            <div className="icn-label inline-flex items-center gap-1.5">
              <label htmlFor="scope-create-deduplicator">Deduplicator</label>
              <FieldHint text={SCOPE_DEDUPLICATOR_HINT} />
            </div>
            <input
              aria-describedby="scope-create-deduplicator-hint"
              className="icn-input"
              id="scope-create-deduplicator"
              name="deduplicator"
              required
            />
            <ScopeDeduplicatorHint
              id="scope-create-deduplicator-hint"
              infra={infra}
            />
          </div>
          <label htmlFor="scope-create-team">
            <span className="icn-label">Granted to team</span>
            <EntityPicker
              id="scope-create-team"
              loadOptions={async (query, page, signal) =>
                toEntityPage(
                  await listTeamOptions(
                    {
                      page,
                      size: ENTITY_PICKER_PAGE_SIZE,
                      q: query,
                      sort: 'short_name',
                    },
                    signal,
                  ),
                  (team) => ({
                    value: team.id!,
                    label: `${team.short_name} — ${team.full_name}`,
                  }),
                )
              }
              name="granted_to"
              placeholder="No team"
              queryKey={['teams', 'scope-create']}
            />
          </label>
          <label htmlFor="scope-create-provider">
            <span className="icn-label">Default provider</span>
            <EntityPicker
              disabled={!infraId}
              id="scope-create-provider"
              loadOptions={async (query, page, signal) =>
                toEntityPage(
                  await listProviderOptions(
                    infraId!,
                    {
                      page,
                      size: ENTITY_PICKER_PAGE_SIZE,
                      q: query,
                      sort: 'name',
                    },
                    signal,
                  ),
                  (provider) => ({
                    value: provider.id!,
                    label: provider.name ?? '',
                  }),
                )
              }
              name="default_provider"
              onValueChange={setDefaultProvider}
              placeholder="No default provider"
              queryKey={['infras', infraId ?? 0, 'providers', 'scope-create']}
              value={defaultProvider}
            />
          </label>
        </div>
        <footer className="flex justify-end gap-2 border-t border-slate-200 px-5 py-4">
          <button
            className="icn-button-secondary"
            onClick={onClose}
            type="button"
          >
            Cancel
          </button>
          <button
            className="icn-button-primary"
            disabled={creation.isPending}
            type="submit"
          >
            <Plus aria-hidden="true" className="size-4" />
            {creation.isPending ? 'Creating…' : 'Create scope'}
          </button>
        </footer>
      </form>
    </Modal>
  );
}

export function ScopeSettingsPanel({
  infra,
  locked,
  role,
  scope,
}: {
  infra: Infra;
  locked: boolean;
  role: ScopeRole;
  scope: Scope;
}) {
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const editable = canManage(role) && scope.id !== undefined;
  const [editing, setEditing] = useState(false);
  const [deleteOpen, setDeleteOpen] = useState(false);
  const [message, setMessage] = useState<string>();
  const [name, setName] = useState(scope.name ?? '');
  const [deduplicator, setDeduplicator] = useState(scope.deduplicator ?? '');
  const [grantedTo, setGrantedTo] = useState(scope.granted_to?.id);
  const [defaultProvider, setDefaultProvider] = useState(
    scope.default_provider?.id,
  );
  const update = useMutation({
    mutationFn: (body: ScopeUpdate) => updateScope(scope.id!, body),
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: scopeKeys.all });
      setEditing(false);
      setMessage(undefined);
    },
  });

  function cancel() {
    setName(scope.name ?? '');
    setDeduplicator(scope.deduplicator ?? '');
    setGrantedTo(scope.granted_to?.id);
    setDefaultProvider(scope.default_provider?.id);
    setMessage(undefined);
    update.reset();
    setEditing(false);
  }

  function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const body: ScopeUpdate = {};
    if (name !== (scope.name ?? '')) body.name = name;
    if (deduplicator !== (scope.deduplicator ?? '')) {
      body.deduplicator = deduplicator;
    }
    const grant = grantedTo ?? null;
    const currentGrant = scope.granted_to?.id ?? null;
    if (grant !== currentGrant) body.granted_to = grant;
    const provider = defaultProvider ?? null;
    const currentProvider = scope.default_provider?.id ?? null;
    if (provider !== currentProvider) body.default_provider = provider;

    if (Object.keys(body).length === 0) {
      setMessage('No settings have changed.');
      return;
    }
    update.mutate(body);
  }

  return (
    <>
      <Panel
        actions={
          <div className="flex gap-2">
            <button
              className="icn-button-secondary"
              disabled={!editable || editing || locked}
              onClick={() => {
                update.reset();
                setMessage(undefined);
                setEditing(true);
              }}
              title={
                editable
                  ? locked
                    ? 'A scope job is running'
                    : 'Edit scope settings'
                  : 'Only infra owners can edit settings'
              }
              type="button"
            >
              <Pencil aria-hidden="true" className="size-4" />
              Edit
            </button>
            <button
              className="icn-button-secondary text-red-700"
              disabled={!editable || locked}
              onClick={() => setDeleteOpen(true)}
              title={
                editable
                  ? locked
                    ? 'A scope job is running'
                    : 'Delete scope'
                  : 'Only infra owners can delete scopes'
              }
              type="button"
            >
              <Trash2 aria-hidden="true" className="size-4" />
              Delete
            </button>
          </div>
        }
        description={
          editable
            ? 'Use Edit to change scope metadata and grants.'
            : 'These settings are read-only for your current role.'
        }
        title="Scope settings"
      >
        <form noValidate onSubmit={submit}>
          <div className="grid gap-5 p-5 sm:grid-cols-2">
            <label>
              <span className="icn-label">Name</span>
              <input
                className="icn-input"
                disabled={!editing}
                onChange={(event) => setName(event.target.value)}
                required
                value={name}
              />
            </label>
            <div>
              <div className="icn-label inline-flex items-center gap-1.5">
                <label htmlFor="scope-settings-deduplicator">
                  Deduplicator
                </label>
                <FieldHint text={SCOPE_DEDUPLICATOR_HINT} />
              </div>
              <input
                aria-describedby="scope-settings-deduplicator-hint"
                className="icn-input"
                disabled={!editing}
                id="scope-settings-deduplicator"
                onChange={(event) => setDeduplicator(event.target.value)}
                required
                value={deduplicator}
              />
              <ScopeDeduplicatorHint
                id="scope-settings-deduplicator-hint"
                infra={infra}
              />
            </div>
            <label htmlFor="scope-settings-team">
              <span className="icn-label">Granted to team</span>
              <EntityPicker
                disabled={!editing}
                id="scope-settings-team"
                loadOptions={async (query, page, signal) =>
                  toEntityPage(
                    await listTeamOptions(
                      {
                        page,
                        size: ENTITY_PICKER_PAGE_SIZE,
                        q: query,
                        sort: 'short_name',
                      },
                      signal,
                    ),
                    (team) => ({
                      value: team.id!,
                      label: `${team.short_name} — ${team.full_name}`,
                    }),
                  )
                }
                onValueChange={setGrantedTo}
                placeholder="No team"
                queryKey={['teams', 'scope-settings']}
                value={grantedTo}
                selectedOption={
                  scope.granted_to?.id
                    ? {
                        value: scope.granted_to.id,
                        label:
                          scope.granted_to.name ?? `#${scope.granted_to.id}`,
                      }
                    : undefined
                }
              />
            </label>
            <label htmlFor="scope-settings-provider">
              <span className="icn-label">Default provider</span>
              <EntityPicker
                disabled={!editing}
                id="scope-settings-provider"
                loadOptions={async (query, page, signal) =>
                  toEntityPage(
                    await listProviderOptions(
                      infra.id!,
                      {
                        page,
                        size: ENTITY_PICKER_PAGE_SIZE,
                        q: query,
                        sort: 'name',
                      },
                      signal,
                    ),
                    (provider) => ({
                      value: provider.id!,
                      label: provider.name ?? '',
                    }),
                  )
                }
                onValueChange={setDefaultProvider}
                placeholder="No default provider"
                queryKey={[
                  'infras',
                  infra.id ?? 0,
                  'providers',
                  'scope-settings',
                ]}
                value={defaultProvider}
                selectedOption={
                  scope.default_provider?.id
                    ? {
                        value: scope.default_provider.id,
                        label:
                          scope.default_provider.name ??
                          `#${scope.default_provider.id}`,
                      }
                    : undefined
                }
              />
            </label>
          </div>
          {update.error || message ? (
            <div className="space-y-3 px-5 pb-5">
              {update.error ? <ApiErrorBanner error={update.error} /> : null}
              {message ? (
                <p className="text-sm text-amber-700" role="status">
                  {message}
                </p>
              ) : null}
            </div>
          ) : null}
          {editing ? (
            <footer className="flex justify-end gap-2 border-t border-slate-200 px-5 py-4">
              <button
                className="icn-button-secondary"
                onClick={cancel}
                type="button"
              >
                Cancel
              </button>
              <button
                className="icn-button-primary"
                disabled={update.isPending || locked}
                type="submit"
              >
                {update.isPending ? 'Saving…' : 'Save'}
              </button>
            </footer>
          ) : null}
        </form>
      </Panel>
      {scope.id ? (
        <DeletePreviewDialog
          invalidate={[scopeKeys.all]}
          onClose={() => setDeleteOpen(false)}
          onDeleted={() => navigate('/scopes')}
          open={deleteOpen}
          path={`/scopes/${scope.id}`}
        />
      ) : null}
    </>
  );
}
