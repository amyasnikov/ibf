import { createBrowserRouter } from 'react-router-dom';

import { AuthenticatedLayout } from '../features/auth/authenticated-layout';
import { LoginPage } from '../features/auth/login-page';
import { PlaceholderPage } from '../pages/placeholder-page';

export const router = createBrowserRouter([
  {
    path: '/login',
    element: <LoginPage />,
  },
  {
    element: <AuthenticatedLayout />,
    children: [
      {
        index: true,
        element: (
          <PlaceholderPage
            description="Your available infrastructure tenants will appear here."
            title="Available tenants"
          />
        ),
      },
      {
        path: 'tenants',
        element: (
          <PlaceholderPage
            description="Browse all visible infrastructure tenants."
            title="Tenants"
          />
        ),
      },
      {
        path: 'jobs',
        element: (
          <PlaceholderPage
            description="Review infrastructure job activity."
            title="Jobs"
          />
        ),
      },
      {
        path: 'infras',
        element: (
          <PlaceholderPage
            description="Configure infrastructure definitions."
            title="Infras"
          />
        ),
      },
      {
        path: 'datasources',
        element: (
          <PlaceholderPage
            description="Manage team-owned data sources."
            title="Data Sources"
          />
        ),
      },
      {
        path: 'admin/users',
        element: (
          <PlaceholderPage
            breadcrumbs={[{ label: 'Admin' }, { label: 'Users' }]}
            description="Manage user accounts and their permissions."
            title="Users"
          />
        ),
      },
      {
        path: 'admin/teams',
        element: (
          <PlaceholderPage
            breadcrumbs={[{ label: 'Admin' }, { label: 'Teams' }]}
            description="Manage teams and their members."
            title="Teams"
          />
        ),
      },
      {
        path: 'profile',
        element: (
          <PlaceholderPage
            description="Review your account details."
            title="Profile"
          />
        ),
      },
      {
        path: '*',
        element: (
          <PlaceholderPage
            description="Choose a section from the sidebar to continue."
            title="Page not found"
          />
        ),
      },
    ],
  },
]);
