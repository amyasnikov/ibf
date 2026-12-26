import { NavLink } from 'react-router-dom';

export type EntityTab = {
  label: string;
  to: string;
  active?: boolean;
  count?: number;
  disabled?: boolean;
  title?: string;
  // Matches the exact path, for a tab whose route prefixes its siblings.
  end?: boolean;
};

function TabContent({ label, count }: Pick<EntityTab, 'label' | 'count'>) {
  return (
    <>
      {label}
      {count !== undefined ? (
        <span
          aria-hidden="true"
          className="rounded-full bg-slate-100 px-2 py-0.5 text-xs font-medium text-slate-700"
        >
          {count}
        </span>
      ) : null}
    </>
  );
}

export function EntityTabs({
  label,
  tabs,
}: {
  label: string;
  tabs: EntityTab[];
}) {
  return (
    <nav
      aria-label={label}
      className="flex gap-1 overflow-x-auto border-b border-slate-200 bg-white px-6 sm:px-8"
    >
      {tabs.map((tab) => {
        const countLabel =
          tab.count === undefined ? tab.label : `${tab.label} (${tab.count})`;
        return tab.disabled ? (
          <span
            aria-disabled="true"
            aria-label={tab.title ? `${countLabel}: ${tab.title}` : countLabel}
            className="inline-flex cursor-not-allowed items-center gap-2 whitespace-nowrap border-b-2 border-transparent px-3 py-3 text-sm text-slate-400"
            key={tab.to}
            tabIndex={0}
            title={tab.title}
          >
            <TabContent count={tab.count} label={tab.label} />
          </span>
        ) : (
          <NavLink
            aria-label={countLabel}
            className={({ isActive }) =>
              `inline-flex items-center gap-2 whitespace-nowrap border-b-2 px-3 py-3 text-sm font-medium transition ${
                isActive || tab.active
                  ? 'border-blue-600 text-blue-700'
                  : 'border-transparent text-slate-600 hover:border-slate-300 hover:text-slate-950'
              }`
            }
            end={tab.end}
            key={tab.to}
            to={tab.to}
          >
            <TabContent count={tab.count} label={tab.label} />
          </NavLink>
        );
      })}
    </nav>
  );
}
