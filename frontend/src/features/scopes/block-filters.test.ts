import { describe, expect, it } from 'vitest';

import {
  blockCriteria,
  blockFilterDraft,
  blockFilterParams,
  savedBlockFilters,
  savedBlockParams,
} from './block-filters';

describe('block filter URL conversion', () => {
  it.each(['', 'true', 'false'])(
    'round trips owner_managed=%s including saved filters',
    (value) => {
      const source = new URLSearchParams(value ? { owner_managed: value } : {});
      const result = blockFilterParams(blockFilterDraft(blockCriteria(source)));
      expect(result.toString()).toBe(source.toString());
      expect(savedBlockParams(savedBlockFilters(result)).toString()).toBe(
        source.toString(),
      );
    },
  );

  it('round trips one or multiple templates and repeated values', () => {
    const single = blockFilterParams({
      ...blockFilterDraft(new URLSearchParams()),
      templates: ['7'],
    });
    expect(single.getAll('block_template__in')).toEqual(['7']);

    const source = new URLSearchParams(
      'block_template__in=7&block_template__in=9&status=changed' +
        '&values__region=eu&values__region=us&values__tier=prod',
    );
    const result = blockFilterParams(blockFilterDraft(source));
    expect(result.toString()).toBe(source.toString());
    expect(savedBlockParams(savedBlockFilters(result)).toString()).toBe(
      source.toString(),
    );
  });

  it('reads Search from the URL or the current saved view', () => {
    const params = new URLSearchParams('q=prod&status=new');
    expect(blockFilterDraft(params).search).toBe('prod');
    expect(blockFilterDraft(params, 'staging').search).toBe('staging');
  });

  it('uses one name operator at a time', () => {
    const exact = blockFilterParams({
      ...blockFilterDraft(new URLSearchParams('name=alpha')),
      name: 'alpha',
      nameMode: 'is',
    });
    expect(exact.get('name')).toBe('alpha');
    expect(exact.has('name__regex')).toBe(false);

    const regex = blockFilterParams({
      ...blockFilterDraft(new URLSearchParams('name__regex=^alpha')),
      name: '^alpha',
      nameMode: 'regex',
    });
    expect(regex.get('name__regex')).toBe('^alpha');
    expect(regex.has('name')).toBe(false);
  });

  it('extracts only block criteria from an ad-hoc URL', () => {
    const result = blockCriteria(
      new URLSearchParams(
        'page=3&q=prod&sort=name&block_template__in=7&name__regex=^a&values__tier=dev',
      ),
    );
    expect(result.toString()).toBe(
      'block_template__in=7&name__regex=%5Ea&values__tier=dev',
    );
  });
});
