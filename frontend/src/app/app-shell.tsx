import type { ReactNode } from 'react';
import {
  Building2,
  ChevronDown,
  Database,
  FileClock,
  History,
  Home,
  KeyRound,
  Layers3,
  Settings,
  ShieldCheck,
  Users,
  type LucideIcon,
} from 'lucide-react';
import { NavLink, Link } from 'react-router-dom';

import type { CurrentUser } from '../api/auth';
import { StatusBadge } from '../components/status-badge';
import { LogoutButton } from '../features/auth/logout-button';

type NavigationItem = {
  icon: LucideIcon;
  label: string;
  to: string;
  superuserOnly?: boolean;
};

const home: NavigationItem = { label: 'Home', to: '/', icon: Home };

const navigation: { label: string; items: NavigationItem[] }[] = [
  {
    label: 'Consume',
    items: [{ label: 'Scopes', to: '/scopes?mine=true', icon: Layers3 }],
  },
  {
    label: 'Provide',
    items: [
      { label: 'Infras', to: '/infras?mine=true', icon: Building2 },
      {
        label: 'Data Sources',
        to: '/datasources?mine=true',
        icon: Database,
      },
    ],
  },
  {
    label: 'Audit',
    items: [
      { label: 'Jobs', to: '/jobs', icon: FileClock },
      {
        label: 'Audit Log',
        to: '/audit',
        icon: History,
        superuserOnly: true,
      },
    ],
  },
  {
    label: 'Admin',
    items: [
      { label: 'Users', to: '/admin/users', icon: Users },
      { label: 'Teams', to: '/admin/teams', icon: ShieldCheck },
      {
        label: 'API Tokens',
        to: '/admin/api-tokens',
        icon: KeyRound,
        superuserOnly: true,
      },
    ],
  },
];

function Sidebar({ user }: { user: CurrentUser }) {
  return (
    <aside className="hidden w-64 shrink-0 flex-col border-r border-slate-200 bg-white lg:flex">
      <Link
        className="flex h-16 items-center gap-3 border-b border-slate-200 px-5"
        to="/"
      >
        <span className="grid size-8 place-items-center rounded-md bg-slate-900 text-sm font-bold text-white">
          I
        </span>
        <span className="font-semibold tracking-tight text-slate-950">
          InfraBuffet
        </span>
      </Link>
      <nav
        aria-label="Main navigation"
        className="flex-1 space-y-7 overflow-y-auto px-3 py-5"
      >
        <NavLink
          className={({ isActive }) =>
            `flex items-center gap-3 rounded-md px-3 py-2 text-sm font-medium transition ${
              isActive
                ? 'bg-slate-900 text-white'
                : 'text-slate-700 hover:bg-slate-100 hover:text-slate-950'
            }`
          }
          end
          to={home.to}
        >
          <Home aria-hidden="true" className="size-4" />
          {home.label}
        </NavLink>
        {navigation.map((group) => (
          <section key={group.label}>
            <h2 className="px-3 text-xs font-semibold uppercase tracking-wider text-slate-500">
              {group.label}
            </h2>
            <ul className="mt-2 space-y-1">
              {group.items
                .filter((item) => !item.superuserOnly || user.is_superuser)
                .map((item) => {
                  const Icon = item.icon;
                  return (
                    <li key={item.to}>
                      <NavLink
                        className={({ isActive }) =>
                          `flex items-center gap-3 rounded-md px-3 py-2 text-sm font-medium transition ${
                            isActive
                              ? 'bg-slate-900 text-white'
                              : 'text-slate-700 hover:bg-slate-100 hover:text-slate-950'
                          }`
                        }
                        end={item.to === '/'}
                        to={item.to}
                      >
                        <Icon aria-hidden="true" className="size-4" />
                        {item.label}
                      </NavLink>
                    </li>
                  );
                })}
            </ul>
          </section>
        ))}
      </nav>
      {user.is_superuser ? (
        <nav
          aria-label="Settings navigation"
          className="border-t border-slate-200 p-3"
        >
          <NavLink
            className={({ isActive }) =>
              `flex items-center gap-3 rounded-md px-3 py-2 text-sm font-medium transition ${
                isActive
                  ? 'bg-slate-900 text-white'
                  : 'text-slate-700 hover:bg-slate-100 hover:text-slate-950'
              }`
            }
            to="/settings"
          >
            <Settings aria-hidden="true" className="size-4" />
            Settings
          </NavLink>
        </nav>
      ) : null}
    </aside>
  );
}

function UserMenu({ user }: { user: CurrentUser }) {
  const username = user.username ?? 'Account';

  return (
    <details className="relative">
      <summary className="flex cursor-pointer list-none items-center gap-2 rounded-md px-2.5 py-1.5 text-sm font-medium text-slate-700 transition hover:bg-slate-100 hover:text-slate-950 [&::-webkit-details-marker]:hidden">
        <span className="grid size-6 place-items-center rounded-full bg-slate-200 text-xs font-semibold text-slate-700">
          {username.slice(0, 1).toUpperCase()}
        </span>
        <span className="max-w-40 truncate">{username}</span>
        <ChevronDown aria-hidden="true" className="size-4 text-slate-500" />
      </summary>
      <div className="absolute right-0 z-10 mt-2 w-52 rounded-lg border border-slate-200 bg-white p-1 shadow-lg">
        <div className="border-b border-slate-100 px-3 py-2.5">
          <p className="truncate text-sm font-medium text-slate-900">
            {username}
          </p>
          {user.email ? (
            <p className="truncate text-xs text-slate-500">{user.email}</p>
          ) : null}
        </div>
        <div
          className="py-1"
          onClick={(event) => {
            if (event.target instanceof Element && event.target.closest('a')) {
              event.currentTarget.closest('details')?.removeAttribute('open');
            }
          }}
        >
          <Link
            className="block rounded-md px-3 py-2 text-sm text-slate-700 transition hover:bg-slate-100 hover:text-slate-950"
            to="/profile"
          >
            Profile
          </Link>
          <Link
            className="block rounded-md px-3 py-2 text-sm text-slate-700 transition hover:bg-slate-100 hover:text-slate-950"
            to="/api-tokens"
          >
            API tokens
          </Link>
          <LogoutButton />
        </div>
      </div>
    </details>
  );
}

export function AppShell({
  user,
  children,
}: {
  user: CurrentUser;
  children: ReactNode;
}) {
  return (
    <div className="flex min-h-screen bg-[#f6f8fa] text-slate-950">
      <Sidebar user={user} />
      <div className="min-w-0 flex-1">
        <header className="flex h-16 items-center justify-between border-b border-slate-200 bg-white px-5 sm:px-8">
          <Link
            className="flex items-center gap-2 font-semibold tracking-tight lg:hidden"
            to="/"
          >
            <span className="grid size-7 place-items-center rounded-md bg-slate-900 text-xs text-white">
              I
            </span>
            InfraBuffet
          </Link>
          <div className="hidden lg:block" />
          <div className="flex items-center gap-3">
            {user.is_superuser ? (
              <StatusBadge tone="info">Superuser</StatusBadge>
            ) : null}
            <UserMenu user={user} />
          </div>
        </header>
        {children}
      </div>
    </div>
  );
}
