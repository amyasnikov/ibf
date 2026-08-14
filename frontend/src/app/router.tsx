import { createBrowserRouter, Navigate } from 'react-router-dom';

import { AuthenticatedLayout } from '../features/auth/authenticated-layout';
import { LoginPage } from '../features/auth/login-page';
import {
  TeamDetailPage,
  TeamsPage,
  UserDetailPage,
  UsersPage,
} from '../features/admin';
import {
  DataFilePage,
  DataSourceFilesPage,
  DataSourceListPage,
} from '../features/datasources';
import {
  BlockTemplateDetailPage,
  InfraBlockTemplatesPage,
  InfraCreatePage,
  InfraListPage,
  InfraOverviewPage,
  InfraProvidersPage,
  InfraProviderTypesPage,
  InfraSettingsPage,
  InfraTenantsPage,
  ProviderDetailPage,
  ProviderTypeDetailPage,
} from '../features/infras';
import { JobDetailPage, JobsPage } from '../features/jobs';
import { ProfilePage } from '../features/profile';
import {
  AvailableTenantsPage,
  TenantBlocksPage,
  TenantDiffRedirect,
  TenantListPage,
  TenantSettingsPage,
  TenantStatePage,
} from '../features/tenants';
import { PlaceholderPage } from '../pages/placeholder-page';

export const router = createBrowserRouter([
  {
    path: '/login',
    element: <LoginPage />,
  },
  {
    element: <AuthenticatedLayout />,
    children: [
      { index: true, element: <AvailableTenantsPage /> },
      { path: 'profile', element: <ProfilePage /> },
      { path: 'tenants', element: <TenantListPage /> },
      {
        path: 'tenants/:tenantId',
        element: <Navigate replace to="blocks" />,
      },
      { path: 'tenants/:tenantId/blocks', element: <TenantBlocksPage /> },
      {
        path: 'tenants/:tenantId/diff',
        element: <TenantDiffRedirect />,
      },
      { path: 'tenants/:tenantId/state', element: <TenantStatePage /> },
      { path: 'tenants/:tenantId/settings', element: <TenantSettingsPage /> },
      { path: 'jobs', element: <JobsPage /> },
      { path: 'jobs/:jobId', element: <JobDetailPage /> },
      { path: 'infras', element: <InfraListPage /> },
      { path: 'infras/new', element: <InfraCreatePage /> },
      {
        path: 'infras/:infraId',
        element: <Navigate replace to="overview" />,
      },
      { path: 'infras/:infraId/overview', element: <InfraOverviewPage /> },
      { path: 'infras/:infraId/tenants', element: <InfraTenantsPage /> },
      {
        path: 'infras/:infraId/block-templates',
        element: <InfraBlockTemplatesPage />,
      },
      {
        path: 'infras/:infraId/provider-types',
        element: <InfraProviderTypesPage />,
      },
      { path: 'infras/:infraId/providers', element: <InfraProvidersPage /> },
      { path: 'infras/:infraId/settings', element: <InfraSettingsPage /> },
      {
        path: 'block-templates/:blockTemplateId',
        element: <BlockTemplateDetailPage />,
      },
      {
        path: 'provider-types/:providerTypeId',
        element: <ProviderTypeDetailPage />,
      },
      { path: 'providers/:providerId', element: <ProviderDetailPage /> },
      { path: 'datasources', element: <DataSourceListPage /> },
      {
        path: 'datasources/:dataSourceId/files',
        element: <DataSourceFilesPage />,
      },
      { path: 'files/:fileId', element: <DataFilePage /> },
      { path: 'admin/users', element: <UsersPage /> },
      { path: 'admin/users/:userId', element: <UserDetailPage /> },
      { path: 'admin/teams', element: <TeamsPage /> },
      { path: 'admin/teams/:teamId', element: <TeamDetailPage /> },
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
