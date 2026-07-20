export const DEDUPLICATOR_PREFIX_SUFFIX_HINT =
  'Tenant deduplicator will be added to the beginning (prefix) or the end (suffix) of the name of a resource block.';

export type InfraDeduplicationSettings = {
  dedup_is_suffix?: boolean;
  dedup_length?: number;
};

export function tenantDeduplicatorHint(
  infra?: InfraDeduplicationSettings | null,
): string {
  if (!infra?.dedup_length) {
    return 'Select an infra to see deduplication rules.';
  }

  const position = infra.dedup_is_suffix ? 'suffix' : 'prefix';
  return `Added as a ${position} to resource block names. Must be exactly ${infra.dedup_length} characters.`;
}

export function tenantDeduplicatorInputProps(
  infra?: InfraDeduplicationSettings | null,
): { maxLength?: number; minLength?: number } {
  if (!infra?.dedup_length) {
    return {};
  }

  return {
    minLength: infra.dedup_length,
    maxLength: infra.dedup_length,
  };
}
