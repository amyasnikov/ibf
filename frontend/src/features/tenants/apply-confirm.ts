export const APPLY_CONFIRM_NAME_LIMIT = 10;

export type ApplyConfirmScope =
  | {
      kind: 'full';
      totalCount: number;
    }
  | {
      kind: 'partial';
      selectedCount: number;
      totalCount: number;
      names?: string[];
    };

export function applyConfirmScope(
  selectedNames: string[],
  totalCount: number,
): ApplyConfirmScope {
  if (selectedNames.length === 0) {
    return { kind: 'full', totalCount };
  }
  if (selectedNames.length <= APPLY_CONFIRM_NAME_LIMIT) {
    return {
      kind: 'partial',
      selectedCount: selectedNames.length,
      totalCount,
      names: selectedNames,
    };
  }
  return {
    kind: 'partial',
    selectedCount: selectedNames.length,
    totalCount,
  };
}
