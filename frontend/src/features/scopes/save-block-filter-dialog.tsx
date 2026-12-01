import { useState, type FormEvent } from 'react';
import { useMutation, useQueryClient } from '@tanstack/react-query';

import { getApiFieldError } from '../../api/client';
import type { SavedFilter } from '../../api/types';
import { Modal } from '../../components/modal';
import { FormErrorBanner, FormFieldError } from '../../components/form-errors';
import { createSavedFilter, scopeKeys, updateSavedFilter } from './api';
import {
  blockFilterKeys,
  blockFilterDraft,
  blockFilterParams,
  savedBlockParams,
  savedBlockFilters,
} from './block-filters';
import { BlockFilterFields } from './block-filter-fields';

export function SaveBlockFilterDialog({
  criteria,
  q: initialQ,
  infraId,
  scopeId,
  canOwn,
  filter,
  canEdit = true,
  onClose,
  onSaved,
}: {
  criteria: URLSearchParams;
  q: string;
  infraId: number;
  scopeId: number;
  canOwn: boolean;
  filter?: SavedFilter;
  canEdit?: boolean;
  onClose: () => void;
  onSaved: (id: number) => void;
}) {
  const queryClient = useQueryClient();
  const [draft, setDraft] = useState(() =>
    blockFilterDraft(criteria, initialQ),
  );
  const [name, setName] = useState(filter?.name ?? '');
  const [belongsToOwner, setBelongsToOwner] = useState(
    filter?.belongs_to_owner ?? false,
  );
  const [weight, setWeight] = useState(String(filter?.weight ?? 1000));
  const [localError, setLocalError] = useState('');
  const readOnly = Boolean(filter && !canEdit);
  const filters = filter
    ? savedBlockParams(filter.filters ?? {})
    : new URLSearchParams();
  for (const key of blockFilterKeys) filters.delete(key);
  for (const key of [...filters.keys()]) {
    if (key.startsWith('values__')) filters.delete(key);
  }
  filters.delete('q');
  for (const [key, value] of blockFilterParams(draft))
    filters.append(key, value);
  if (draft.search) filters.set('q', draft.search);
  const unchanged = Boolean(
    filter &&
      name.trim() === filter.name &&
      belongsToOwner === filter.belongs_to_owner &&
      weight !== '' &&
      Number(weight) === filter.weight &&
      JSON.stringify([...filters].sort()) ===
        JSON.stringify([...savedBlockParams(filter.filters ?? {})].sort()),
  );
  const saving = useMutation({
    mutationFn: async () => {
      if (filter?.id) {
        await updateSavedFilter(filter.id, {
          name: name.trim(),
          belongs_to_owner: belongsToOwner,
          weight: Number(weight),
          filters: savedBlockFilters(filters),
        });
        return filter.id;
      }
      const result = await createSavedFilter({
        type: 'block',
        bound_to: scopeId,
        name: name.trim(),
        belongs_to_owner: belongsToOwner,
        weight: Number(weight),
        filters: savedBlockFilters(filters),
      });
      return result.id;
    },
    onSuccess: async (id) => {
      await queryClient.invalidateQueries({
        queryKey: scopeKeys.savedFilters(scopeId),
      });
      await queryClient.invalidateQueries({
        queryKey: scopeKeys.blocks(scopeId),
      });
      onSaved(id);
    },
  });

  function submit(event: FormEvent) {
    event.preventDefault();
    if (readOnly || unchanged || saving.isPending) return;
    if (weight === '') return setLocalError('Enter an order for this filter.');
    if (draft.values.some(({ key, value }) => !key.trim() || !value.trim()))
      return setLocalError('Fill both key and value in each value filter.');
    setLocalError('');
    saving.mutate();
  }

  return (
    <Modal
      onClose={onClose}
      open
      title={
        filter
          ? readOnly
            ? 'View saved filter'
            : 'Edit saved filter'
          : 'Add saved filter'
      }
    >
      <form noValidate onSubmit={submit}>
        <div className="max-h-[70vh] space-y-4 overflow-y-auto p-5">
          <label className="block text-sm font-medium">
            Name
            <input
              aria-describedby="filter-name-error"
              aria-invalid={Boolean(getApiFieldError(saving.error, 'name'))}
              className="icn-input mt-1 w-full"
              disabled={readOnly}
              onChange={(event) => setName(event.target.value)}
              required
              value={name}
            />
            <FormFieldError
              id="filter-name-error"
              message={getApiFieldError(saving.error, 'name')}
            />
          </label>
          <BlockFilterFields
            draft={draft}
            infraId={infraId}
            onChange={setDraft}
            readOnly={readOnly}
          />
          <div className="grid gap-3 sm:grid-cols-2">
            <label className="block text-sm font-medium">
              Ownership
              <select
                className="icn-input mt-1 w-full"
                disabled={readOnly}
                onChange={(event) => {
                  const owner = event.target.value === 'owner';
                  setBelongsToOwner(owner);
                  setWeight(owner ? '0' : '1000');
                }}
                value={belongsToOwner ? 'owner' : 'consumer'}
              >
                <option value="consumer">Scope consumer</option>
                {canOwn || belongsToOwner ? (
                  <option value="owner">Scope owner</option>
                ) : null}
              </select>
            </label>
            <label className="block text-sm font-medium">
              Order
              <input
                className="icn-input mt-1 w-full"
                disabled={readOnly}
                onChange={(event) => setWeight(event.target.value)}
                required
                type="number"
                value={weight}
              />
              <FormFieldError
                id="filter-weight-error"
                message={getApiFieldError(saving.error, 'weight')}
              />
            </label>
          </div>
          {localError ? (
            <p className="text-sm text-red-700" role="alert">
              {localError}
            </p>
          ) : null}
          <FormFieldError
            id="filter-criteria-error"
            message={getApiFieldError(saving.error, 'filters')}
          />
          {saving.error ? <FormErrorBanner error={saving.error} /> : null}
        </div>
        <div className="flex justify-end gap-2 border-t border-slate-200 p-5">
          <button
            className="icn-button-secondary"
            onClick={onClose}
            type="button"
          >
            {readOnly ? 'Close' : 'Cancel'}
          </button>
          {!readOnly ? (
            <button
              className="icn-button-primary"
              disabled={saving.isPending || unchanged}
              type="submit"
            >
              {saving.isPending ? 'Saving…' : 'Save filter'}
            </button>
          ) : null}
        </div>
      </form>
    </Modal>
  );
}
