import { useState, type FormEvent } from 'react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Plus, SlidersHorizontal, Trash2 } from 'lucide-react';
import { Link, useSearchParams } from 'react-router-dom';
import { getApiFieldError } from '../../api/client';
import { ApiErrorBanner } from '../../components/api-error-banner';
import { DeletePreviewDialog } from '../../components/delete-preview-dialog';
import { FilterDialog } from '../../components/filter-dialog';
import { formatDate } from '../../components/format';
import { FormErrorBanner, FormFieldError } from '../../components/form-errors';
import { Modal } from '../../components/modal';
import { DetailGrid, PageContent, Panel } from '../../components/page';
import { PageHeader } from '../../components/page-header';
import { StatusBadge } from '../../components/status-badge';
import {
  Pagination,
  SearchForm,
  ServerTable,
  type TableColumn,
} from '../../components/server-table';
import { positiveInt } from '../admin/params';
import { UserPicker } from '../admin/user-picker';
import { useCurrentUser } from '../auth/use-current-user';
import { ExpiryPicker } from './expiry-picker';
import {
  NO_GRANT_FILTERS,
  TOKEN_GRANTS,
  grantFiltersFromParams,
  grantQuery,
} from './grants';
import {
  createToken,
  getToken,
  listTokens,
  tokenKeys,
  type ApiToken,
  type TokenCreate,
} from './api';

function TokenGrantBadges({ token }: { token: ApiToken }) {
  const granted = TOKEN_GRANTS.filter((grant) => token.grants?.[grant.key]);
  if (granted.length === 0) return <StatusBadge>Read only</StatusBadge>;
  return (
    <span className="inline-flex flex-wrap gap-1">
      {granted.map((grant) => (
        <StatusBadge key={grant.key} tone={grant.tone}>
          {grant.label}
        </StatusBadge>
      ))}
    </span>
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
    if (mutation.isPending || (admin && !owner)) return;
    const form = new FormData(event.currentTarget);
    const expiry = String(form.get('expires_at') ?? '');
    mutation.mutate({
      name: String(form.get('name')).trim(),
      expires_at: expiry || null,
      grants: {
        write: form.has('write'),
        workflows: form.has('workflows'),
        apply: form.has('apply'),
      },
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
              <span className="icn-label">
                Name
                <span className="text-red-600" aria-hidden="true">
                  {' '}
                  *
                </span>
              </span>
              <input
                className="icn-input"
                autoFocus
                name="name"
                aria-required="true"
                aria-describedby="token-name-error"
                aria-invalid={!!getApiFieldError(mutation.error, 'name')}
              />
              <FormFieldError
                id="token-name-error"
                message={getApiFieldError(mutation.error, 'name')}
              />
            </label>
            <div>
              <ExpiryPicker />
              <FormFieldError
                id="token-expiry-error"
                message={getApiFieldError(mutation.error, 'expires_at')}
              />
            </div>
            <fieldset className="space-y-3 rounded-md border border-slate-200 p-4">
              <legend className="px-1 text-sm font-semibold text-slate-900">
                Permissions
              </legend>
              <p className="text-sm text-slate-600">
                Tokens can always read what their user can read. They can never
                create API tokens or change passwords.
              </p>
              {TOKEN_GRANTS.map((grant) => (
                <div className="flex items-start gap-2" key={grant.key}>
                  <input
                    aria-describedby={`token-${grant.key}-hint`}
                    className="mt-0.5 size-4 rounded border-slate-300"
                    id={`token-${grant.key}`}
                    name={grant.key}
                    type="checkbox"
                  />
                  <div>
                    <label
                      className="text-sm font-medium text-slate-800"
                      htmlFor={`token-${grant.key}`}
                    >
                      {grant.label}
                    </label>
                    <p
                      className="text-sm text-slate-600"
                      id={`token-${grant.key}-hint`}
                    >
                      {grant.description}
                    </p>
                  </div>
                </div>
              ))}
            </fieldset>
            {admin ? (
              <div>
                <span className="icn-label">
                  User
                  <span className="text-red-600" aria-hidden="true">
                    {' '}
                    *
                  </span>
                </span>
                <UserPicker required value={owner} onChange={setOwner} />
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
              label: 'Permissions',
              value: <TokenGrantBadges token={token.data} />,
            },
            {
              label: 'User',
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
  const grantFilters = grantFiltersFromParams(params);
  const owner = admin
    ? positiveInt(params.get('user'), 0) || undefined
    : undefined;
  const tokens = useQuery({
    queryKey: tokenKeys.list(admin, params.toString()),
    queryFn: ({ signal }) =>
      listTokens(
        {
          page,
          size,
          sort,
          q,
          name,
          user: owner,
          ...grantQuery(grantFilters),
        },
        admin,
        signal,
      ),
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
            label: 'User',
            render: (token: ApiToken) =>
              token.user?.id ? (
                <Link className="icn-link" to={`/admin/users/${token.user.id}`}>
                  {token.user.name || `#${token.user.id}`}
                </Link>
              ) : (
                '—'
              ),
          },
        ]
      : []),
    {
      key: 'permissions',
      label: 'Permissions',
      render: (token) => <TokenGrantBadges token={token} />,
    },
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
          initial={{ name, owner, ...grantFilters }}
          empty={{
            name: '',
            owner: undefined as number | undefined,
            ...NO_GRANT_FILTERS,
          }}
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
              {TOKEN_GRANTS.map((grant) => (
                <label className="block" key={grant.key}>
                  <span className="icn-label">{grant.label}</span>
                  <select
                    className="icn-input"
                    name={grant.filterKey}
                    value={draft[grant.filterKey]}
                    onChange={(event) =>
                      setDraft({
                        ...draft,
                        [grant.filterKey]: event.target.value,
                      })
                    }
                  >
                    <option value="">All</option>
                    <option value="true">Yes</option>
                    <option value="false">No</option>
                  </select>
                </label>
              ))}
              {admin ? (
                <div>
                  <span className="icn-label">User</span>
                  <UserPicker
                    value={draft.owner}
                    onChange={(value) => setDraft({ ...draft, owner: value })}
                  />
                </div>
              ) : null}
            </>
          )}
          onApply={({ name, owner, ...grants }) => {
            update({
              name,
              ...grants,
              user: admin ? owner : undefined,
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
