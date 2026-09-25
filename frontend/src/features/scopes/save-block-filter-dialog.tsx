import { useState, type FormEvent } from 'react';
import { useMutation, useQueryClient } from '@tanstack/react-query';

import { getApiFieldError } from '../../api/client';
import { Modal } from '../../components/modal';
import { FormErrorBanner, FormFieldError } from '../../components/form-errors';
import { createSavedFilter, scopeKeys } from './api';
import {
  blockFilterDraft,
  blockFilterParams,
  savedBlockFilters,
} from './block-filters';
import { BlockFilterFields } from './block-filter-fields';

export function SaveBlockFilterDialog({
  criteria,
  q: initialQ,
  infraId,
  scopeId,
  canOwn,
  onClose,
  onSaved,
}: {
  criteria: URLSearchParams;
  q: string;
  infraId: number;
  scopeId: number;
  canOwn: boolean;
  onClose: () => void;
  onSaved: (id: number) => void;
}) {
  const queryClient = useQueryClient();
  const [draft, setDraft] = useState(() =>
    blockFilterDraft(criteria, initialQ),
  );
  const [name, setName] = useState('');
  const [belongsToOwner, setBelongsToOwner] = useState(false);
  const [weight, setWeight] = useState(1000);
  const [localError, setLocalError] = useState('');
  const creation = useMutation({
    mutationFn: async () => {
      const filters = blockFilterParams(draft);
      if (draft.search) filters.set('q', draft.search);
      const result = await createSavedFilter({
        type: 'block',
        bound_to: scopeId,
        name: name.trim(),
        belongs_to_owner: belongsToOwner,
        weight,
        filters: savedBlockFilters(filters),
      });
      return result.id;
    },
    onSuccess: async (id) => {
      await queryClient.invalidateQueries({
        queryKey: scopeKeys.savedFilters(scopeId),
      });
      onSaved(id);
    },
  });

  function submit(event: FormEvent) {
    event.preventDefault();
    const filters = blockFilterParams(draft);
    if (!name.trim()) return setLocalError('Name is required.');
    if (!filters.size && !draft.search.trim())
      return setLocalError('Add a filter or search query before saving.');
    if (draft.values.some(({ key, value }) => !key.trim() || !value.trim()))
      return setLocalError('Fill both key and value in each value filter.');
    setLocalError('');
    creation.mutate();
  }

  return (
    <Modal onClose={onClose} open title="Add saved filter">
      <form onSubmit={submit}>
        <div className="max-h-[70vh] space-y-4 overflow-y-auto p-5">
          <label className="block text-sm font-medium">
            Name
            <input
              className="icn-input mt-1 w-full"
              maxLength={40}
              onChange={(event) => setName(event.target.value)}
              required
              value={name}
            />
            <FormFieldError
              id="filter-name-error"
              message={getApiFieldError(creation.error, 'name')}
            />
          </label>
          <BlockFilterFields
            draft={draft}
            infraId={infraId}
            onChange={setDraft}
          />
          <div className="grid gap-3 sm:grid-cols-2">
            <label className="block text-sm font-medium">
              Ownership
              <select
                className="icn-input mt-1 w-full"
                onChange={(event) => {
                  const owner = event.target.value === 'owner';
                  setBelongsToOwner(owner);
                  setWeight(owner ? 0 : 1000);
                }}
                value={belongsToOwner ? 'owner' : 'consumer'}
              >
                <option value="consumer">Scope consumer</option>
                {canOwn ? <option value="owner">Scope owner</option> : null}
              </select>
            </label>
            <label className="block text-sm font-medium">
              Order
              <input
                className="icn-input mt-1 w-full"
                max={belongsToOwner ? 999 : 1999}
                min={belongsToOwner ? 0 : 1000}
                onChange={(event) => setWeight(Number(event.target.value))}
                required
                type="number"
                value={weight}
              />
              <FormFieldError
                id="filter-weight-error"
                message={getApiFieldError(creation.error, 'weight')}
              />
            </label>
          </div>
          {localError ? (
            <p className="text-sm text-red-700" role="alert">
              {localError}
            </p>
          ) : null}
          {creation.error ? <FormErrorBanner error={creation.error} /> : null}
        </div>
        <div className="flex justify-end gap-2 border-t border-slate-200 p-5">
          <button
            className="icn-button-secondary"
            onClick={onClose}
            type="button"
          >
            Cancel
          </button>
          <button
            className="icn-button-primary"
            disabled={creation.isPending}
            type="submit"
          >
            {creation.isPending ? 'Saving…' : 'Save filter'}
          </button>
        </div>
      </form>
    </Modal>
  );
}
