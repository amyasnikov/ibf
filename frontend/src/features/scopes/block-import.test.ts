import { describe, expect, it } from 'vitest';

import {
  canImportBlocks,
  groupImportResources,
  groupImportResults,
  jobImportResources,
  jobImportResults,
} from './block-import';

describe('Block import workflow', () => {
  const resources = [
    { block: 'app', resource: 'module.app.aws_instance.first' },
    { block: 'app', resource: 'module.app.aws_instance.second' },
    { block: 'db', resource: 'module.db.aws_db_instance.main' },
  ];

  it('allows only a non-empty selection of new Blocks', () => {
    expect(canImportBlocks([])).toBe(false);
    expect(canImportBlocks([{ id: 1, name: 'app', status: 'new' }])).toBe(true);
    expect(
      canImportBlocks([
        { id: 1, name: 'app', status: 'new' },
        { id: 2, name: 'db', status: 'applied' },
      ]),
    ).toBe(false);
  });

  it('accepts only exact discovery and result output shapes', () => {
    expect(jobImportResources({ output: { resources } })).toEqual(resources);
    expect(
      jobImportResources({ output: { resources: [{ block: 'app' }] } }),
    ).toBeUndefined();

    const results = [
      {
        output: 'done',
        resource: 'module.app.aws_instance.first',
        status: 'completed',
      },
    ];
    expect(jobImportResults({ output: { results } })).toEqual(results);
    expect(
      jobImportResults({
        output: { results: [{ ...results[0], status: 'unknown' }] },
      }),
    ).toBeUndefined();
  });

  it('preserves resource order while grouping discovery and results by Block', () => {
    expect(groupImportResources(resources)).toEqual([
      { block: 'app', items: resources.slice(0, 2) },
      { block: 'db', items: resources.slice(2) },
    ]);

    const results = [
      {
        output: 'done',
        resource: resources[0].resource,
        status: 'completed' as const,
      },
      {
        output: 'failed',
        resource: resources[1].resource,
        status: 'failed' as const,
      },
      {
        output: 'done',
        resource: resources[2].resource,
        status: 'completed' as const,
      },
    ];
    expect(groupImportResults(resources, results)).toEqual([
      { block: 'app', items: results.slice(0, 2) },
      { block: 'db', items: results.slice(2) },
    ]);
  });
});
