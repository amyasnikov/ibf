import { useState, type FormEvent } from 'react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Pencil, Plus, Trash2 } from 'lucide-react';
import { useNavigate } from 'react-router-dom';

import type {
  Infra,
  InfraBrief,
  Tenant,
  TenantCreate,
  TenantUpdate,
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
  createTenant,
  getInfra,
  infraKeys,
  listInfraOptions,
  listProviderOptions,
  listTeamOptions,
  tenantKeys,
  updateTenant,
} from './api';
import { canManage, type TenantRole } from './model';
import {
  DEDUPLICATOR_PREFIX_SUFFIX_HINT,
  tenantDeduplicatorInputProps,
} from '../infras/deduplication-hint';
import {
  FieldHint,
  TenantDeduplicatorHint,
} from '../infras/deduplication-hint-ui';

function optionalID(form: FormData, name: string): number | undefined {
  const value = Number(form.get(name));
  return Number.isInteger(value) && value > 0 ? value : undefined;
}

export function TenantCreateDialog({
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
    mutationFn: createTenant,
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: tenantKeys.all });
      onClose();
    },
  });

  function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (!infraId) return;
    const form = new FormData(event.currentTarget);
    const grantedTo = optionalID(form, 'granted_to');
    const defaultProvider = optionalID(form, 'default_provider');
    const body: TenantCreate = {
      infra: infraId,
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
      title="Create tenant"
    >
      <form onSubmit={submit}>
        <div className="space-y-4 p-5">
          {creation.error ? <ApiErrorBanner error={creation.error} /> : null}
          <label htmlFor="tenant-create-infra">
            <span className="icn-label">Infra</span>
            <EntityPicker
              id="tenant-create-infra"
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
              queryKey={['infras', 'tenant-create']}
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
          <label>
            <span className="icn-label inline-flex items-center gap-1.5">
              Deduplicator
              <FieldHint text={DEDUPLICATOR_PREFIX_SUFFIX_HINT} />
            </span>
            <input
              className="icn-input"
              name="deduplicator"
              required
              {...tenantDeduplicatorInputProps(infra)}
            />
            <TenantDeduplicatorHint infra={infra} />
          </label>
          <label htmlFor="tenant-create-team">
            <span className="icn-label">Granted to team</span>
            <EntityPicker
              id="tenant-create-team"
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
              queryKey={['teams', 'tenant-create']}
            />
          </label>
          <label htmlFor="tenant-create-provider">
            <span className="icn-label">Default provider</span>
            <EntityPicker
              disabled={!infraId}
              id="tenant-create-provider"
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
              queryKey={['infras', infraId ?? 0, 'providers', 'tenant-create']}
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
            disabled={creation.isPending || !infraId}
            type="submit"
          >
            <Plus aria-hidden="true" className="size-4" />
            {creation.isPending ? 'Creating…' : 'Create tenant'}
          </button>
        </footer>
      </form>
    </Modal>
  );
}

export function TenantSettingsPanel({
  infra,
  locked,
  role,
  tenant,
}: {
  infra: Infra;
  locked: boolean;
  role: TenantRole;
  tenant: Tenant;
}) {
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const editable = canManage(role) && tenant.id !== undefined;
  const [editing, setEditing] = useState(false);
  const [deleteOpen, setDeleteOpen] = useState(false);
  const [message, setMessage] = useState<string>();
  const [name, setName] = useState(tenant.name ?? '');
  const [deduplicator, setDeduplicator] = useState(tenant.deduplicator ?? '');
  const [grantedTo, setGrantedTo] = useState(tenant.granted_to?.id);
  const [defaultProvider, setDefaultProvider] = useState(
    tenant.default_provider?.id,
  );
  const update = useMutation({
    mutationFn: (body: TenantUpdate) => updateTenant(tenant.id!, body),
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: tenantKeys.all });
      setEditing(false);
      setMessage(undefined);
    },
  });

  function cancel() {
    setName(tenant.name ?? '');
    setDeduplicator(tenant.deduplicator ?? '');
    setGrantedTo(tenant.granted_to?.id);
    setDefaultProvider(tenant.default_provider?.id);
    setMessage(undefined);
    update.reset();
    setEditing(false);
  }

  function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const body: TenantUpdate = {};
    if (name !== (tenant.name ?? '')) body.name = name;
    if (deduplicator !== (tenant.deduplicator ?? '')) {
      body.deduplicator = deduplicator;
    }
    const grant = grantedTo ?? null;
    const currentGrant = tenant.granted_to?.id ?? null;
    if (grant !== currentGrant) body.granted_to = grant;
    const provider = defaultProvider ?? null;
    const currentProvider = tenant.default_provider?.id ?? null;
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
                    ? 'A tenant job is running'
                    : 'Edit tenant settings'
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
                    ? 'A tenant job is running'
                    : 'Delete tenant'
                  : 'Only infra owners can delete tenants'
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
            ? 'Use Edit to change tenant metadata and grants.'
            : 'These settings are read-only for your current role.'
        }
        title="Tenant settings"
      >
        <form onSubmit={submit}>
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
            <label>
              <span className="icn-label inline-flex items-center gap-1.5">
                Deduplicator
                <FieldHint text={DEDUPLICATOR_PREFIX_SUFFIX_HINT} />
              </span>
              <input
                className="icn-input"
                disabled={!editing}
                onChange={(event) => setDeduplicator(event.target.value)}
                required
                value={deduplicator}
                {...tenantDeduplicatorInputProps(infra)}
              />
              <TenantDeduplicatorHint infra={infra} />
            </label>
            <label htmlFor="tenant-settings-team">
              <span className="icn-label">Granted to team</span>
              <EntityPicker
                disabled={!editing}
                id="tenant-settings-team"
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
                queryKey={['teams', 'tenant-settings']}
                value={grantedTo}
                selectedOption={
                  tenant.granted_to?.id
                    ? {
                        value: tenant.granted_to.id,
                        label:
                          tenant.granted_to.name ?? `#${tenant.granted_to.id}`,
                      }
                    : undefined
                }
              />
            </label>
            <label htmlFor="tenant-settings-provider">
              <span className="icn-label">Default provider</span>
              <EntityPicker
                disabled={!editing}
                id="tenant-settings-provider"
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
                  'tenant-settings',
                ]}
                value={defaultProvider}
                selectedOption={
                  tenant.default_provider?.id
                    ? {
                        value: tenant.default_provider.id,
                        label:
                          tenant.default_provider.name ??
                          `#${tenant.default_provider.id}`,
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
      {tenant.id ? (
        <DeletePreviewDialog
          invalidate={[tenantKeys.all]}
          onClose={() => setDeleteOpen(false)}
          onDeleted={() => navigate('/tenants')}
          open={deleteOpen}
          path={`/tenants/${tenant.id}`}
        />
      ) : null}
    </>
  );
}
