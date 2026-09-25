import { Plus, Save, Settings, X } from 'lucide-react';

export type SavedFilterTab = { id: number; name: string; canDelete?: boolean };

export function SavedFilterTabs({
  items,
  label,
  active,
  onSelect,
  onAdd,
  onSaveCustom,
  onDelete,
  onEdit,
}: {
  items: SavedFilterTab[];
  label: string;
  active: number | 'all' | 'custom';
  onSelect: (id: number | 'all' | 'custom') => void;
  onAdd: () => void;
  onSaveCustom: () => void;
  onDelete: (id: number) => void;
  onEdit: (id: number) => void;
}) {
  const tab = (id: number | 'all' | 'custom', label: string) => (
    <button
      aria-selected={active === id}
      className={`whitespace-nowrap border-b-2 px-3 py-3 text-sm font-medium focus-visible:outline-2 focus-visible:outline-blue-600 ${
        active === id
          ? 'border-blue-600 text-blue-700'
          : 'border-transparent text-slate-600 hover:text-slate-950'
      }`}
      onClick={() => onSelect(id)}
      role="tab"
      type="button"
    >
      {label}
    </button>
  );

  return (
    <div
      aria-label={label}
      className="flex items-stretch gap-1 overflow-x-auto border-b border-slate-200 px-4"
      role="tablist"
    >
      {tab('all', 'All')}
      {items.map((item) => (
        <div className="flex items-stretch" key={item.id} role="presentation">
          {tab(item.id, item.name)}
          {active === item.id ? (
            <div className="flex flex-col justify-center gap-0.5 pr-1">
              {item.canDelete ? (
                <button
                  aria-label={`Delete filter ${item.name}`}
                  className="text-slate-500 hover:text-red-700 focus-visible:outline-2 focus-visible:outline-blue-600"
                  onClick={() => onDelete(item.id)}
                  title={`Delete ${item.name}`}
                  type="button"
                >
                  <X aria-hidden="true" className="size-3.5" />
                </button>
              ) : null}
              <button
                aria-label={`View or edit filter ${item.name}`}
                className="text-slate-500 hover:text-blue-700 focus-visible:outline-2 focus-visible:outline-blue-600"
                onClick={() => onEdit(item.id)}
                title={`View or edit ${item.name}`}
                type="button"
              >
                <Settings aria-hidden="true" className="size-3.5" />
              </button>
            </div>
          ) : null}
        </div>
      ))}
      {active === 'custom' ? (
        <div className="flex items-stretch" role="presentation">
          {tab('custom', 'Custom')}
          <button
            aria-label="Save Custom filter"
            className="px-1 text-slate-500 hover:text-blue-700 focus-visible:outline-2 focus-visible:outline-blue-600"
            onClick={onSaveCustom}
            title="Save Custom filter"
            type="button"
          >
            <Save aria-hidden="true" className="size-4" />
          </button>
        </div>
      ) : null}
      <button
        aria-label="Add saved filter"
        className="px-3 text-slate-600 hover:text-slate-950 focus-visible:outline-2 focus-visible:outline-blue-600"
        onClick={onAdd}
        title="Add saved filter"
        type="button"
      >
        <Plus aria-hidden="true" className="size-4" />
      </button>
    </div>
  );
}
