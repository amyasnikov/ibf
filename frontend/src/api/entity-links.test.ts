import { describe, expect, it } from 'vitest';

import { entityLabel, entityPath } from './entity-links';

describe('entityLabel', () => {
  it('maps known entity types to product labels', () => {
    expect(entityLabel('block')).toBe('Resource blocks');
    expect(entityLabel('block_template')).toBe('Block templates');
    expect(entityLabel('infra_tenant')).toBe('Tenants');
  });
});

describe('entityPath', () => {
  it('builds detail routes for common entities', () => {
    expect(entityPath('provider', 12)).toBe('/providers/12');
    expect(entityPath('data_source', 4)).toBe('/datasources/4/files');
    expect(entityPath('infra_tenant', 7)).toBe('/tenants/7/blocks');
  });

  it('requires tenant context for resource blocks', () => {
    expect(entityPath('block', 5)).toBeUndefined();
    expect(entityPath('block', 5, { tenantId: 3 })).toBe(
      '/tenants/3/blocks?block=5',
    );
  });
});
