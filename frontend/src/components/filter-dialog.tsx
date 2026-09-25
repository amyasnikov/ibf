import { useState, type ReactNode } from 'react';

import { Modal } from './modal';

export function FilterDialog<Draft>({
  title,
  initial,
  empty,
  fields,
  onApply,
  onClose,
}: {
  title: string;
  initial: Draft;
  empty: Draft;
  fields: (draft: Draft, setDraft: (draft: Draft) => void) => ReactNode;
  onApply: (draft: Draft) => void;
  onClose: () => void;
}) {
  const [draft, setDraft] = useState(initial);
  return (
    <Modal onClose={onClose} open title={title}>
      <form
        onSubmit={(event) => {
          event.preventDefault();
          onApply(draft);
        }}
      >
        <div className="max-h-[70vh] space-y-4 overflow-y-auto p-5">
          {fields(draft, setDraft)}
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
            className="icn-button-secondary"
            onClick={() => onApply(empty)}
            type="button"
          >
            Clear
          </button>
          <button className="icn-button-primary" type="submit">
            Apply
          </button>
        </div>
      </form>
    </Modal>
  );
}
