import { Fragment, type ReactNode } from 'react';
import { ArrowDown, ArrowUp, ArrowUpDown, Search } from 'lucide-react';

import { EmptyState } from './page';

export type TableColumn<Item> = {
  key: string;
  label: string;
  render: (item: Item) => ReactNode;
  sortKey?: string;
  className?: string;
};

export function ServerTable<Item>({
  columns,
  items,
  rowKey,
  sort,
  onSort,
  emptyTitle = 'No results',
  emptyDescription,
  stickyHeader = false,
  isExpanded,
  renderExpandedRow,
  expandedRowId,
}: {
  columns: TableColumn<Item>[];
  items: Item[];
  rowKey: (item: Item) => string | number;
  sort?: string;
  onSort?: (sort: string) => void;
  emptyTitle?: string;
  emptyDescription?: string;
  // Pins the header to the top of the nearest scrolling ancestor. The table then
  // relies on that ancestor for horizontal overflow too, because its own
  // overflow wrapper would become the sticky container.
  stickyHeader?: boolean;
  isExpanded?: (item: Item) => boolean;
  renderExpandedRow?: (item: Item) => ReactNode;
  expandedRowId?: (item: Item) => string;
}) {
  if (items.length === 0) {
    return <EmptyState description={emptyDescription} title={emptyTitle} />;
  }

  return (
    <div className={stickyHeader ? undefined : 'overflow-x-auto'}>
      <table className="w-full border-collapse text-left text-sm">
        <thead
          className={`border-b border-slate-200 bg-slate-50 text-xs uppercase tracking-wide text-slate-600 ${
            stickyHeader
              ? 'sticky top-0 z-10 shadow-[inset_0_-1px_0_var(--color-slate-200)]'
              : ''
          }`}
        >
          <tr>
            {columns.map((column) => {
              const active =
                column.sortKey &&
                (sort === column.sortKey || sort === `-${column.sortKey}`);
              const descending =
                column.sortKey && sort === `-${column.sortKey}`;
              const SortIcon = active
                ? descending
                  ? ArrowDown
                  : ArrowUp
                : ArrowUpDown;
              return (
                <th
                  className={`px-4 py-3 font-semibold ${column.className ?? ''}`}
                  key={column.key}
                  scope="col"
                >
                  {column.sortKey && onSort ? (
                    <button
                      className="inline-flex items-center gap-1.5 rounded-sm hover:text-slate-950 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-blue-600"
                      onClick={() =>
                        onSort(
                          sort === column.sortKey
                            ? `-${column.sortKey}`
                            : column.sortKey!,
                        )
                      }
                      type="button"
                    >
                      {column.label}
                      <SortIcon aria-hidden="true" className="size-3.5" />
                    </button>
                  ) : (
                    column.label
                  )}
                </th>
              );
            })}
          </tr>
        </thead>
        <tbody className="divide-y divide-slate-100">
          {items.map((item) => (
            <Fragment key={rowKey(item)}>
              <tr className="bg-white hover:bg-slate-50/70">
                {columns.map((column) => (
                  <td
                    className={`px-4 py-3 align-middle text-slate-700 ${column.className ?? ''}`}
                    key={column.key}
                  >
                    {column.render(item)}
                  </td>
                ))}
              </tr>
              {isExpanded?.(item) && renderExpandedRow ? (
                <tr className="bg-slate-50/50" id={expandedRowId?.(item)}>
                  <td className="p-0" colSpan={columns.length}>
                    {renderExpandedRow(item)}
                  </td>
                </tr>
              ) : null}
            </Fragment>
          ))}
        </tbody>
      </table>
    </div>
  );
}

export function SearchForm({
  value,
  onSearch,
  placeholder = 'Search…',
  children,
}: {
  value: string;
  onSearch: (value: string) => void;
  placeholder?: string;
  children?: ReactNode;
}) {
  return (
    <form
      className="flex flex-wrap items-end gap-3 border-b border-slate-200 p-4"
      onSubmit={(event) => {
        event.preventDefault();
        onSearch(String(new FormData(event.currentTarget).get('q') ?? ''));
      }}
    >
      <label className="min-w-64 flex-1">
        <span className="sr-only">Search</span>
        <span className="relative block">
          <Search
            aria-hidden="true"
            className="pointer-events-none absolute left-3 top-2.5 size-4 text-slate-400"
          />
          <input
            className="icn-input pl-9"
            defaultValue={value}
            key={value}
            name="q"
            placeholder={placeholder}
            type="search"
          />
        </span>
      </label>
      {children}
      <button className="icn-button-secondary" type="submit">
        Search
      </button>
    </form>
  );
}

export function Pagination({
  page,
  lastPage,
  total,
  onPage,
}: {
  page: number;
  lastPage: boolean;
  total?: number;
  onPage: (page: number) => void;
}) {
  return (
    <nav
      aria-label="Pagination"
      className="flex items-center justify-between border-t border-slate-200 px-4 py-3 text-sm"
    >
      <span className="text-slate-600">
        Page {page}
        {total === undefined ? '' : ` · ${total} total`}
      </span>
      <div className="flex gap-2">
        <button
          className="icn-button-secondary"
          disabled={page <= 1}
          onClick={() => onPage(page - 1)}
          type="button"
        >
          Previous
        </button>
        <button
          className="icn-button-secondary"
          disabled={lastPage}
          onClick={() => onPage(page + 1)}
          type="button"
        >
          Next
        </button>
      </div>
    </nav>
  );
}
