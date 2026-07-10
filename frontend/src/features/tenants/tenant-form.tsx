import { useState, type FormEvent } from 'react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Pencil, Plus, Trash2 } from 'lucide-react';
import { useNavigate } from 'react-router-dom';

import type {
  Infra,
  Tenant,
  TenantCreate,
  TenantUpdate,
} from '../../api/types';
import { ApiErrorBanner } from '../../components/api-error-banner';
import { DeletePreviewDialog } from '../../components/delete-preview-dialog';
import { Modal } from '../../components/modal';
import { Panel } from '../../components/page';
import {
  createTenant,
  listAllProviders,
  listAllTeams,
  providerKeys,
  teamKeys,
  tenantKeys,
  updateTenant,
} from './api';
import { canManage, type TenantRole } from './model';

function optionalID(form: FormData, name: string): number | undefined {
  const value = Number(form.get(name));
  return Number.isInteger(value) && value > 0 ? value : undefined;
}

export function TenantCreateDialog({
  infras,
  onClose,
}: {
  infras: Infra[];
  onClose: () => void;
}) {
  const queryClient = useQueryClient();
  const [infraId, setInfraId] = useState<number | undefined>(infras[0]?.id);
  const infra = infras.find((item) => item.id === infraId);
  const teams = useQuery({ queryKey: teamKeys.all, queryFn: listAllTeams });
  const providers = useQuery({
    queryKey: providerKeys.list(infraId ?? 0),
    queryFn: () => listAllProviders(infraId!),
    enabled: infraId !== undefined,
  });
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
          {teams.error ? <ApiErrorBanner error={teams.error} /> : null}
          {providers.error ? <ApiErrorBanner error={providers.error} /> : null}
          <label>
            <span className="icn-label">Infra</span>
            <select
              className="icn-input"
              onChange={(event) => setInfraId(Number(event.target.value))}
              required
              value={infraId ?? ''}
            >
              {infras.map((item) => (
                <option key={item.id} value={item.id}>
                  {item.name}
                </option>
              ))}
            </select>
          </label>
          <label>
            <span className="icn-label">Name</span>
            <input className="icn-input" name="name" required />
          </label>
          <label>
            <span className="icn-label">Deduplicator</span>
            <input
              className="icn-input"
              maxLength={infra?.dedup_length}
              minLength={infra?.dedup_length}
              name="deduplicator"
              required
            />
            <span className="mt-1 block text-xs text-slate-500">
              {infra?.dedup_length
                ? `Exactly ${infra.dedup_length} characters.`
                : 'Length is defined by the selected infra.'}
            </span>
          </label>
          <label>
            <span className="icn-label">Granted to team</span>
            <select className="icn-input" name="granted_to">
              <option value="">No team</option>
              {(teams.data ?? []).map((team) => (
                <option key={team.id} value={team.id}>
                  {team.short_name} — {team.full_name}
                </option>
              ))}
            </select>
          </label>
          <label>
            <span className="icn-label">Default provider</span>
            <select className="icn-input" name="default_provider">
              <option value="">No default provider</option>
              {(providers.data ?? []).map((provider) => (
                <option key={provider.id} value={provider.id}>
                  {provider.name}
                </option>
              ))}
            </select>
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
  const [grantedTo, setGrantedTo] = useState(
    tenant.granted_to?.id ? String(tenant.granted_to.id) : '',
  );
  const [defaultProvider, setDefaultProvider] = useState(
    tenant.default_provider?.id ? String(tenant.default_provider.id) : '',
  );
  const teams = useQuery({
    queryKey: teamKeys.all,
    queryFn: listAllTeams,
    enabled: editing && editable,
  });
  const providers = useQuery({
    queryKey: providerKeys.list(infra.id ?? 0),
    queryFn: () => listAllProviders(infra.id!),
    enabled: editing && editable && infra.id !== undefined,
  });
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
    setGrantedTo(tenant.granted_to?.id ? String(tenant.granted_to.id) : '');
    setDefaultProvider(
      tenant.default_provider?.id ? String(tenant.default_provider.id) : '',
    );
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
    const grant = grantedTo ? Number(grantedTo) : null;
    const currentGrant = tenant.granted_to?.id ?? null;
    if (grant !== currentGrant) body.granted_to = grant;
    const provider = defaultProvider ? Number(defaultProvider) : null;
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
              <span className="icn-label">Deduplicator</span>
              <input
                className="icn-input"
                disabled={!editing}
                maxLength={infra.dedup_length}
                minLength={infra.dedup_length}
                onChange={(event) => setDeduplicator(event.target.value)}
                required
                value={deduplicator}
              />
            </label>
            <label>
              <span className="icn-label">Granted to team</span>
              <select
                className="icn-input"
                disabled={!editing}
                onChange={(event) => setGrantedTo(event.target.value)}
                value={grantedTo}
              >
                <option value="">No team</option>
                {tenant.granted_to?.id &&
                !(teams.data ?? []).some(
                  (team) => team.id === tenant.granted_to?.id,
                ) ? (
                  <option value={tenant.granted_to.id}>
                    {tenant.granted_to.name ?? `#${tenant.granted_to.id}`}
                  </option>
                ) : null}
                {(teams.data ?? []).map((team) => (
                  <option key={team.id} value={team.id}>
                    {team.short_name} — {team.full_name}
                  </option>
                ))}
              </select>
            </label>
            <label>
              <span className="icn-label">Default provider</span>
              <select
                className="icn-input"
                disabled={!editing}
                onChange={(event) => setDefaultProvider(event.target.value)}
                value={defaultProvider}
              >
                <option value="">No default provider</option>
                {tenant.default_provider?.id &&
                !(providers.data ?? []).some(
                  (provider) => provider.id === tenant.default_provider?.id,
                ) ? (
                  <option value={tenant.default_provider.id}>
                    {tenant.default_provider.name ??
                      `#${tenant.default_provider.id}`}
                  </option>
                ) : null}
                {(providers.data ?? []).map((provider) => (
                  <option key={provider.id} value={provider.id}>
                    {provider.name}
                  </option>
                ))}
              </select>
            </label>
          </div>
          {teams.error || providers.error || update.error || message ? (
            <div className="space-y-3 px-5 pb-5">
              {teams.error ? <ApiErrorBanner error={teams.error} /> : null}
              {providers.error ? (
                <ApiErrorBanner error={providers.error} />
              ) : null}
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
                disabled={
                  update.isPending ||
                  locked ||
                  teams.isPending ||
                  providers.isPending ||
                  Boolean(teams.error || providers.error)
                }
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
