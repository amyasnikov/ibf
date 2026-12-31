import { useState, type FormEvent } from 'react';
import { useMutation, useQueryClient } from '@tanstack/react-query';
import { Link, useNavigate } from 'react-router-dom';

import { ApiErrorBanner } from '../../components/api-error-banner';
import {
  ENTITY_PICKER_PAGE_SIZE,
  toEntityPage,
  type EntityPickerProps,
} from '../../components/entity-picker';
import { FormErrorBanner } from '../../components/form-errors';
import { EmptyState, PageContent, Panel } from '../../components/page';
import { PageHeader } from '../../components/page-header';
import { useCurrentUser } from '../auth/use-current-user';
import { createDataSource, dataSourceKeys, listTeamOptions } from './api';
import { DataSourceFormFields } from './datasource-form-fields';
import { buildDataSourceTypeValues } from './model';
import { restDataSourceDraft, type RESTDataSourceDraft } from './rest';

export function DataSourceCreatePage() {
  const queryClient = useQueryClient();
  const navigate = useNavigate();
  const currentUser = useCurrentUser();
  const [type, setType] = useState('local');
  const [restDraft, setRestDraft] = useState<RESTDataSourceDraft>(() =>
    restDataSourceDraft(),
  );
  const [teamId, setTeamId] = useState<number>();
  const ownTeams = (currentUser.data?.teams ?? []).flatMap((team) =>
    team.id ? [{ value: team.id, label: team.name || `Team #${team.id}` }] : [],
  );
  const teamPicker: EntityPickerProps = currentUser.data?.is_superuser
    ? {
        queryKey: ['teams', 'data-source-owner'],
        loadOptions: async (query, page, signal) =>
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
          ),
      }
    : { options: ownTeams };

  const mutation = useMutation({
    mutationFn: ({
      teamId: ownerTeamId,
      name,
      sourceType,
      typeValues,
    }: {
      teamId: number;
      name: string;
      sourceType: string;
      typeValues: Record<string, unknown>;
    }) =>
      createDataSource({
        team: ownerTeamId,
        name,
        type: sourceType,
        type_values: typeValues,
      }),
    onSuccess: async (created) => {
      await queryClient.invalidateQueries({ queryKey: dataSourceKeys.all });
      navigate(
        created.id ? `/datasources/${created.id}/files` : '/datasources',
      );
    },
  });

  function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const data = new FormData(event.currentTarget);
    const ownerTeamId = teamId ?? (Number(data.get('team')) || undefined);
    if (mutation.isPending || !ownerTeamId) return;
    mutation.mutate({
      teamId: ownerTeamId,
      name: String(data.get('name') ?? '').trim(),
      sourceType: type,
      typeValues: buildDataSourceTypeValues(type, data, restDraft, false),
    });
  }

  if (currentUser.isPending) {
    return (
      <>
        <PageHeader title="Create data source" />
        <PageContent>
          <p className="text-sm text-slate-600" role="status">
            Loading owner teams…
          </p>
        </PageContent>
      </>
    );
  }

  return (
    <>
      <PageHeader
        breadcrumbs={[
          { label: 'Data Sources', to: '/datasources' },
          { label: 'Create' },
        ]}
        description="Create a local source or connect a Git repository or REST API."
        title="Create data source"
      />
      <PageContent>
        <Panel>
          {!currentUser.data?.is_superuser && ownTeams.length === 0 ? (
            <EmptyState
              description="You must belong to an owning team before creating a data source."
              title="No owning team available"
            />
          ) : (
            <form noValidate className="space-y-6 p-5" onSubmit={submit}>
              <DataSourceFormFields
                error={mutation.error}
                onRestDraftChange={setRestDraft}
                onTeamChange={setTeamId}
                onTypeChange={setType}
                restDraft={restDraft}
                teamPicker={teamPicker}
                type={type}
              />
              {mutation.error ? (
                type === 'rest' ? (
                  <FormErrorBanner error={mutation.error} />
                ) : (
                  <ApiErrorBanner error={mutation.error} />
                )
              ) : null}
              <div className="flex justify-end gap-2 border-t border-slate-200 pt-5">
                <Link className="icn-button-secondary" to="/datasources">
                  Cancel
                </Link>
                <button
                  className="icn-button-primary"
                  disabled={mutation.isPending || !teamId}
                  type="submit"
                >
                  {mutation.isPending ? 'Creating…' : 'Create data source'}
                </button>
              </div>
            </form>
          )}
        </Panel>
      </PageContent>
    </>
  );
}
