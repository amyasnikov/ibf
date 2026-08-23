const ENTITY_ROOTS: Record<string, string> = {
  user: '/admin/users',
  team: '/admin/teams',
  data_source: '/datasources',
  data_file: '/files',
  infra: '/infras',
  provider_type: '/provider-types',
  provider: '/providers',
  block_template: '/block-templates',
  infra_scope: '/scopes',
  job: '/jobs',
};

const ENTITY_LABELS: Record<string, string> = {
  user: 'Users',
  team: 'Teams',
  data_source: 'Data sources',
  data_file: 'Data files',
  infra: 'Infras',
  provider_type: 'Provider types',
  provider: 'Providers',
  block_template: 'Block templates',
  infra_scope: 'Scopes',
  block: 'Resource blocks',
  job: 'Jobs',
};

export function entityLabel(entity: string | undefined): string {
  if (!entity) return 'Entities';
  return (
    ENTITY_LABELS[entity] ??
    entity.replaceAll('_', ' ').replace(/\b\w/g, (char) => char.toUpperCase())
  );
}

type EntityPathContext = {
  scopeId?: number;
};

export function blockDetailPath(scopeId: number, blockId: number): string {
  return `/scopes/${scopeId}/blocks?block=${blockId}`;
}

export function entityPath(
  entity: string | undefined,
  id: number | undefined,
  context: EntityPathContext = {},
): string | undefined {
  if (!entity || !id) return undefined;

  if (entity === 'block') {
    if (!context.scopeId) return undefined;
    return blockDetailPath(context.scopeId, id);
  }

  const root = ENTITY_ROOTS[entity];
  if (!root) return undefined;

  if (entity === 'data_source') return `${root}/${id}/files`;
  if (entity === 'infra') return `${root}/${id}/overview`;
  if (entity === 'infra_scope') return `${root}/${id}/blocks`;
  return `${root}/${id}`;
}
