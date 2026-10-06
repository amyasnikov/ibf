import { useState, type FormEvent } from 'react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Plus, SlidersHorizontal, Trash2 } from 'lucide-react';
import { useSearchParams } from 'react-router-dom';
import { getApiFieldError } from '../../api/client';
import { ApiErrorBanner } from '../../components/api-error-banner';
import { DeletePreviewDialog } from '../../components/delete-preview-dialog';
import {
  EntityPicker,
  toEntityPage,
  ENTITY_PICKER_PAGE_SIZE,
} from '../../components/entity-picker';
import { FilterDialog } from '../../components/filter-dialog';
import { formatDate } from '../../components/format';
import { FormErrorBanner, FormFieldError } from '../../components/form-errors';
import { Modal } from '../../components/modal';
import { DetailGrid, PageContent, Panel } from '../../components/page';
import { PageHeader } from '../../components/page-header';
import {
  Pagination,
  SearchForm,
  ServerTable,
  type TableColumn,
} from '../../components/server-table';
import { listUsers, getUser } from '../admin/api';
import { positiveInt } from '../admin/params';
import { useCurrentUser } from '../auth/use-current-user';
import {
  createToken,
  getToken,
  listTokens,
  tokenKeys,
  type ApiToken,
  type TokenCreate,
} from './api';

function OwnerPicker({
  value,
  onChange,
}: {
  value?: number;
  onChange: (value: number | undefined) => void;
}) {
  const selected = useQuery({
    queryKey: ['users', 'detail', value],
    queryFn: () => getUser(value!),
    enabled: value !== undefined,
  });
  return (
    <EntityPicker
      aria-label="Owner"
      value={value}
      onValueChange={onChange}
      selectedOption={
        selected.data?.id
          ? {
              value: selected.data.id,
              label: selected.data.username ?? `#${selected.data.id}`,
            }
          : undefined
      }
      queryKey={['users', 'token-owner-picker']}
      loadOptions={async (q, page, signal) =>
        toEntityPage(
          await listUsers({ q, page, size: ENTITY_PICKER_PAGE_SIZE }, signal),
          (user) => ({
            value: user.id!,
            label: user.username ?? `#${user.id}`,
          }),
        )
      }
    />
  );
}

function CreateTokenDialog({
  admin,
  userId,
  onClose,
}: {
  admin: boolean;
  userId: number;
  onClose: () => void;
}) {
  const queryClient = useQueryClient();
  const [owner, setOwner] = useState<number | undefined>(userId);
  const [credential, setCredential] = useState<string>();
  const [copyStatus, setCopyStatus] = useState('');
  const mutation = useMutation({
    mutationFn: async (body: TokenCreate) => {
      const created = await createToken(body);
      setCredential(created.token);
    },
    gcTime: 0,
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: tokenKeys.all });
    },
  });
  function close() {
    if (mutation.isPending) return;
    setCredential(undefined);
    mutation.reset();
    onClose();
  }
  function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const form = new FormData(event.currentTarget);
    const expiry = String(form.get('expires_at') ?? '');
    mutation.mutate({
      name: String(form.get('name')).trim(),
      expires_at: expiry ? new Date(expiry).toISOString() : null,
      ...(admin ? { user_id: owner } : {}),
    });
  }
  return (
    <Modal
      open
      title={credential ? 'API token created' : 'Create API token'}
      onClose={close}
    >
      {credential ? (
        <div className="space-y-4 p-5">
          <p className="text-sm text-slate-700">
            Save this token now. Its value will not be shown again.
          </p>
          <label className="block">
            <span className="icn-label">Token</span>
            <input
              className="icn-input font-mono"
              readOnly
              value={credential}
            />
          </label>
          <p className="text-sm text-slate-600" role="status">
            {copyStatus}
          </p>
          <div className="flex justify-end gap-2">
            <button
              className="icn-button-secondary"
              type="button"
              onClick={async () => {
                try {
                  await navigator.clipboard.writeText(credential);
                  setCopyStatus('Copied');
                } catch {
                  setCopyStatus(
                    'Could not copy. Select and copy the token manually.',
                  );
                }
              }}
            >
              Copy
            </button>
            <button
              className="icn-button-primary"
              type="button"
              onClick={close}
            >
              Done
            </button>
          </div>
        </div>
      ) : (
        <form onSubmit={submit}>
          <fieldset className="space-y-4 p-5" disabled={mutation.isPending}>
            {mutation.error ? <FormErrorBanner error={mutation.error} /> : null}
            <label className="block">
              <span className="icn-label">Name</span>
              <input
                className="icn-input"
                autoFocus
                name="name"
                required
                maxLength={255}
                aria-describedby="token-name-error"
                aria-invalid={!!getApiFieldError(mutation.error, 'name')}
              />
              <FormFieldError
                id="token-name-error"
                message={getApiFieldError(mutation.error, 'name')}
              />
            </label>
            <label className="block">
              <span className="icn-label">Expires at</span>
              <input
                className="icn-input"
                type="datetime-local"
                name="expires_at"
                aria-describedby="token-expiry-help token-expiry-error"
              />
              <span
                id="token-expiry-help"
                className="mt-1 block text-xs text-slate-500"
              >
                Leave blank for no expiration. Times use your local timezone.
              </span>
              <FormFieldError
                id="token-expiry-error"
                message={getApiFieldError(mutation.error, 'expires_at')}
              />
            </label>
            {admin ? (
              <div>
                <span className="icn-label">Owner</span>
                <OwnerPicker value={owner} onChange={setOwner} />
                <FormFieldError
                  id="token-owner-error"
                  message={getApiFieldError(mutation.error, 'user_id')}
                />
              </div>
            ) : null}
          </fieldset>
          <footer className="flex justify-end gap-2 border-t border-slate-200 p-5">
            <button
              className="icn-button-secondary"
              disabled={mutation.isPending}
              onClick={close}
              type="button"
            >
              Cancel
            </button>
            <button
              className="icn-button-primary"
              disabled={mutation.isPending || (admin && !owner)}
              type="submit"
            >
              {mutation.isPending ? 'Creating…' : 'Create API token'}
            </button>
          </footer>
        </form>
      )}
    </Modal>
  );
}

function TokenDetails({ id, onClose }: { id: string; onClose: () => void }) {
  const token = useQuery({
    queryKey: tokenKeys.detail(id),
    queryFn: ({ signal }) => getToken(id, signal),
  });
  return (
    <Modal open title="API token details" onClose={onClose}>
      {token.isPending ? (
        <p className="p-5" role="status">
          Loading API token…
        </p>
      ) : null}
      {token.error ? (
        <div className="p-5">
          <ApiErrorBanner
            error={token.error}
            onRetry={() => void token.refetch()}
          />
        </div>
      ) : null}
      {token.data ? (
        <DetailGrid
          items={[
            { label: 'ID', value: token.data.id },
            { label: 'Name', value: token.data.name },
            {
              label: 'Owner',
              value: token.data.user?.name || `#${token.data.user?.id}`,
            },
            { label: 'Created', value: formatDate(token.data.created_at) },
            {
              label: 'Expires at',
              value: token.data.expires_at
                ? formatDate(token.data.expires_at)
                : 'Never',
            },
          ]}
        />
      ) : null}
    </Modal>
  );
}

export function ApiTokensPage({ admin = false }: { admin?: boolean }) {
  const user = useCurrentUser();
  if (!user.data) return null;
  if (admin && !user.data.is_superuser)
    return (
      <>
        <PageHeader title="API Tokens" />
        <PageContent>
          <p role="alert">Only superusers can manage all API tokens.</p>
        </PageContent>
      </>
    );
  return (
    <TokenManagement
      key={admin ? 'admin' : 'personal'}
      admin={admin}
      userId={user.data.id!}
    />
  );
}

function TokenManagement({
  admin,
  userId,
}: {
  admin: boolean;
  userId: number;
}) {
  const [params, setParams] = useSearchParams();
  const [creating, setCreating] = useState(false);
  const [viewing, setViewing] = useState<string>();
  const [deleting, setDeleting] = useState<ApiToken>();
  const [filtering, setFiltering] = useState(false);
  const page = positiveInt(params.get('page'), 1);
  const size = positiveInt(params.get('size'), 50);
  const requestedSort = params.get('sort') ?? '-created_at';
  const sort = [
    'id',
    '-id',
    'name',
    '-name',
    'created_at',
    '-created_at',
    'expires_at',
    '-expires_at',
  ].includes(requestedSort)
    ? requestedSort
    : '-created_at';
  const q = params.get('q') ?? '';
  const name = params.get('name') ?? '';
  const owner = admin
    ? positiveInt(params.get('user'), 0) || undefined
    : undefined;
  const tokens = useQuery({
    queryKey: tokenKeys.list(admin, params.toString()),
    queryFn: ({ signal }) =>
      listTokens({ page, size, sort, q, name, user: owner }, admin, signal),
  });
  function update(values: Record<string, string | number | undefined>) {
    setParams((current) => {
      const next = new URLSearchParams(current);
      for (const [key, value] of Object.entries(values)) {
        if (value === undefined || value === '') next.delete(key);
        else next.set(key, String(value));
      }
      return next;
    });
  }
  const columns: TableColumn<ApiToken>[] = [
    {
      key: 'id',
      label: 'ID',
      sortKey: 'id',
      render: (token) => <span className="font-mono text-xs">{token.id}</span>,
    },
    {
      key: 'name',
      label: 'Name',
      sortKey: 'name',
      render: (token) => (
        <button
          className="icn-link"
          onClick={() => setViewing(token.id)}
          type="button"
        >
          {token.name}
        </button>
      ),
    },
    ...(admin
      ? [
          {
            key: 'owner',
            label: 'Owner',
            render: (token: ApiToken) =>
              token.user?.name || `#${token.user?.id}`,
          },
        ]
      : []),
    {
      key: 'created',
      label: 'Created',
      sortKey: 'created_at',
      render: (token) => formatDate(token.created_at),
    },
    {
      key: 'expiry',
      label: 'Expires at',
      sortKey: 'expires_at',
      render: (token) =>
        token.expires_at ? formatDate(token.expires_at) : 'Never',
    },
    {
      key: 'actions',
      label: 'Actions',
      render: (token) => (
        <button
          className="icn-button-secondary text-red-700"
          aria-label={`Delete ${token.name}`}
          title="Delete API token"
          type="button"
          onClick={() => setDeleting(token)}
        >
          <Trash2 aria-hidden="true" className="size-4" />
        </button>
      ),
    },
  ];
  return (
    <>
      <PageHeader
        title="API Tokens"
        description={
          admin ? 'Manage API tokens for all users.' : 'Manage your API tokens.'
        }
        actions={
          <button
            className="icn-button-primary"
            type="button"
            onClick={() => setCreating(true)}
          >
            <Plus aria-hidden="true" className="size-4" />
            Create API token
          </button>
        }
      />
      <PageContent>
        <Panel>
          <SearchForm
            value={q}
            placeholder="Search API tokens"
            onSearch={(value) => update({ q: value.trim(), page: 1 })}
          >
            <button
              className="icn-button-secondary"
              type="button"
              onClick={() => setFiltering(true)}
            >
              <SlidersHorizontal aria-hidden="true" className="size-4" />
              Filters
            </button>
            <select
              className="icn-input w-auto"
              aria-label="Page size"
              value={size}
              onChange={(event) =>
                update({ size: event.target.value, page: 1 })
              }
            >
              {[25, 50, 100, 200].map((value) => (
                <option value={value} key={value}>
                  {value} per page
                </option>
              ))}
            </select>
          </SearchForm>
          {tokens.isPending ? (
            <p className="p-5" role="status">
              Loading API tokens…
            </p>
          ) : null}
          {tokens.error ? (
            <div className="p-5">
              <ApiErrorBanner
                error={tokens.error}
                onRetry={() => void tokens.refetch()}
              />
            </div>
          ) : null}
          {tokens.data ? (
            <>
              <ServerTable
                columns={columns}
                items={tokens.data.items ?? []}
                rowKey={(token) => token.id}
                sort={sort}
                onSort={(value) => update({ sort: value, page: 1 })}
                emptyTitle="No API tokens"
                emptyDescription="Create an API token or adjust your filters."
              />
              <Pagination
                page={page}
                lastPage={tokens.data.last_page ?? true}
                total={tokens.data.total}
                onPage={(value) => update({ page: value })}
              />
            </>
          ) : null}
        </Panel>
      </PageContent>
      {creating ? (
        <CreateTokenDialog
          admin={admin}
          userId={userId}
          onClose={() => setCreating(false)}
        />
      ) : null}
      {viewing ? (
        <TokenDetails id={viewing} onClose={() => setViewing(undefined)} />
      ) : null}
      {deleting ? (
        <DeletePreviewDialog
          open
          path={`/apitokens/${deleting.id}`}
          preview={false}
          target={{ entity: 'api_token', name: deleting.name }}
          invalidate={[tokenKeys.all]}
          onClose={() => setDeleting(undefined)}
        />
      ) : null}
      {filtering ? (
        <FilterDialog
          title="Filter API tokens"
          initial={{ name, owner }}
          empty={{ name: '', owner: undefined as number | undefined }}
          fields={(draft, setDraft) => (
            <>
              <label className="block">
                <span className="icn-label">Exact name</span>
                <input
                  className="icn-input"
                  value={draft.name}
                  onChange={(event) =>
                    setDraft({ ...draft, name: event.target.value })
                  }
                />
              </label>
              {admin ? (
                <div>
                  <span className="icn-label">Owner</span>
                  <OwnerPicker
                    value={draft.owner}
                    onChange={(value) => setDraft({ ...draft, owner: value })}
                  />
                </div>
              ) : null}
            </>
          )}
          onApply={(draft) => {
            update({
              name: draft.name,
              user: admin ? draft.owner : undefined,
              page: 1,
            });
            setFiltering(false);
          }}
          onClose={() => setFiltering(false)}
        />
      ) : null}
    </>
  );
}
