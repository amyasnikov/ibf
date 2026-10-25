export const SCOPE_DEDUPLICATOR_HINT = 'Must be unique within the infra.';

export const DEDUPLICATOR_LENGTH_HINT =
  'Scope deduplicators must have exactly this many characters.';

export type InfraDeduplicationSettings = {
  dedup_length?: number;
};

export function scopeDeduplicatorHint(
  infra?: InfraDeduplicationSettings | null,
): string {
  if (!infra?.dedup_length) {
    return 'Select an infra to see deduplication rules.';
  }

  return `Must be exactly ${infra.dedup_length} characters.`;
}

export function scopeDeduplicatorInputProps(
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
