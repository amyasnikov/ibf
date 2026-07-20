const ENTITY_ROOTS: Record<string, string> = {
  user: '/admin/users',
  team: '/admin/teams',
  data_source: '/datasources',
  data_file: '/files',
  infra: '/infras',
  provider_type: '/provider-types',
  provider: '/providers',
  block_template: '/block-templates',
  infra_tenant: '/tenants',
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
  infra_tenant: 'Tenants',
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
  tenantId?: number;
};

export function blockDetailPath(tenantId: number, blockId: number): string {
  return `/tenants/${tenantId}/blocks?block=${blockId}`;
}

export function entityPath(
  entity: string | undefined,
  id: number | undefined,
  context: EntityPathContext = {},
): string | undefined {
  if (!entity || !id) return undefined;

  if (entity === 'block') {
    if (!context.tenantId) return undefined;
    return blockDetailPath(context.tenantId, id);
  }

  const root = ENTITY_ROOTS[entity];
  if (!root) return undefined;

  if (entity === 'data_source') return `${root}/${id}/files`;
  if (entity === 'infra') return `${root}/${id}/overview`;
  if (entity === 'infra_tenant') return `${root}/${id}/blocks`;
  return `${root}/${id}`;
}
