import { NavLink } from 'react-router-dom';

export function EntityTabs({
  label,
  tabs,
}: {
  label: string;
  tabs: {
    label: string;
    to: string;
    disabled?: boolean;
    title?: string;
    // Matches the exact path, for a tab whose route prefixes its siblings.
    end?: boolean;
  }[];
}) {
  return (
    <nav
      aria-label={label}
      className="flex gap-1 overflow-x-auto border-b border-slate-200 bg-white px-6 sm:px-8"
    >
      {tabs.map((tab) =>
        tab.disabled ? (
          <span
            aria-disabled="true"
            aria-label={tab.title ? `${tab.label}: ${tab.title}` : tab.label}
            className="cursor-not-allowed whitespace-nowrap border-b-2 border-transparent px-3 py-3 text-sm text-slate-400"
            key={tab.to}
            tabIndex={0}
            title={tab.title}
          >
            {tab.label}
          </span>
        ) : (
          <NavLink
            className={({ isActive }) =>
              `whitespace-nowrap border-b-2 px-3 py-3 text-sm font-medium transition ${
                isActive
                  ? 'border-blue-600 text-blue-700'
                  : 'border-transparent text-slate-600 hover:border-slate-300 hover:text-slate-950'
              }`
            }
            end={tab.end}
            key={tab.to}
            to={tab.to}
          >
            {tab.label}
          </NavLink>
        ),
      )}
    </nav>
  );
}
