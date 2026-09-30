import type { Job } from '../../api/types';

export type ImportResourceRef = {
  block: string;
  resource: string;
};

export type ImportResult = {
  output: string;
  resource: string;
  status: 'completed' | 'failed';
};

export type ImportBlock = {
  id: number;
  name: string;
  status?: string;
};

export type ImportGroup<Item> = {
  block: string;
  items: Item[];
};

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === 'object' && value !== null;
}

export function canImportBlocks(blocks: ImportBlock[]): boolean {
  return blocks.length > 0 && blocks.every((block) => block.status === 'new');
}

export function jobImportResources(
  job: Job | undefined,
): ImportResourceRef[] | undefined {
  const resources = job?.output?.resources;
  if (!Array.isArray(resources)) return undefined;
  if (
    !resources.every(
      (item) =>
        isRecord(item) &&
        typeof item.block === 'string' &&
        typeof item.resource === 'string',
    )
  ) {
    return undefined;
  }
  return resources as ImportResourceRef[];
}

export function jobImportResults(
  job: Job | undefined,
): ImportResult[] | undefined {
  const results = job?.output?.results;
  if (!Array.isArray(results)) return undefined;
  if (
    !results.every(
      (item) =>
        isRecord(item) &&
        typeof item.resource === 'string' &&
        (item.status === 'completed' || item.status === 'failed') &&
        typeof item.output === 'string',
    )
  ) {
    return undefined;
  }
  return results as ImportResult[];
}

export function groupImportResources(
  resources: ImportResourceRef[],
): ImportGroup<ImportResourceRef>[] {
  return groupByBlock(resources, (resource) => resource.block);
}

export function groupImportResults(
  resources: ImportResourceRef[],
  results: ImportResult[],
): ImportGroup<ImportResult>[] {
  const blocks = new Map(
    resources.map((resource) => [resource.resource, resource.block]),
  );
  return groupByBlock(
    results,
    (result) => blocks.get(result.resource) ?? resourceBlock(result.resource),
  );
}

function groupByBlock<Item>(
  items: Item[],
  blockFor: (item: Item) => string,
): ImportGroup<Item>[] {
  const groups = new Map<string, Item[]>();
  for (const item of items) {
    const block = blockFor(item);
    const group = groups.get(block);
    if (group) group.push(item);
    else groups.set(block, [item]);
  }
  return [...groups].map(([block, groupedItems]) => ({
    block,
    items: groupedItems,
  }));
}

function resourceBlock(resource: string): string {
  const match = /^module\.([^.]+)\./.exec(resource);
  return match?.[1] ?? 'Other resources';
}
