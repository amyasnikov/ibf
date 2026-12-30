import { createBrowserRouter, Navigate } from 'react-router-dom';

import { AuditEntryDetailPage, AuditPage } from '../features/audit';
import { AuthenticatedLayout } from '../features/auth/authenticated-layout';
import { LoginPage } from '../features/auth/login-page';
import {
  TeamChangelogPage,
  TeamDetailPage,
  TeamsPage,
  UserChangelogPage,
  UserDetailPage,
  UsersPage,
} from '../features/admin';
import {
  DataFileChangelogPage,
  DataFilePage,
  DataSourceChangelogPage,
  DataSourceCreatePage,
  DataSourceFilesPage,
  DataSourceListPage,
  DataSourceSettingsPage,
} from '../features/datasources';
import {
  BlockTemplateBlocksPage,
  BlockTemplateChangelogPage,
  BlockTemplateDetailPage,
  InfraBlockTemplatesPage,
  InfraChangelogPage,
  InfraCreatePage,
  InfraListPage,
  InfraOverviewPage,
  InfraProviderSyncPage,
  InfraProvidersPage,
  InfraProviderTypesPage,
  InfraSettingsPage,
  InfraScopesPage,
  ProviderChangelogPage,
  ProviderDetailPage,
  ProviderTypeChangelogPage,
  ProviderTypeDetailPage,
  ProviderTypeProvidersPage,
} from '../features/infras';
import { JobDetailPage, JobsPage } from '../features/jobs';
import { ProfileChangelogPage, ProfilePage } from '../features/profile';
import { LDAPSettingsPage } from '../features/settings/settings-page';
import {
  HomePage,
  ScopeBlocksPage,
  ScopeChangelogPage,
  ScopeDiffRedirect,
  ScopeListPage,
  ScopeSettingsPage,
  ScopeStatePage,
} from '../features/scopes';
import { ApiTokensPage } from '../features/api-tokens/token-page';
import { PlaceholderPage } from '../pages/placeholder-page';

export const router = createBrowserRouter([
  {
    path: '/login',
    element: <LoginPage />,
  },
  {
    element: <AuthenticatedLayout />,
    children: [
      { index: true, element: <HomePage /> },
      { path: 'profile', element: <ProfilePage /> },
      { path: 'profile/changelog', element: <ProfileChangelogPage /> },
      { path: 'api-tokens', element: <ApiTokensPage /> },
      { path: 'admin/api-tokens', element: <ApiTokensPage admin /> },
      { path: 'settings', element: <Navigate replace to="ldap" /> },
      { path: 'settings/ldap', element: <LDAPSettingsPage /> },
      { path: 'scopes', element: <ScopeListPage /> },
      {
        path: 'scopes/:scopeId',
        element: <Navigate replace to="blocks" />,
      },
      { path: 'scopes/:scopeId/blocks', element: <ScopeBlocksPage /> },
      {
        path: 'scopes/:scopeId/diff',
        element: <ScopeDiffRedirect />,
      },
      { path: 'scopes/:scopeId/state', element: <ScopeStatePage /> },
      { path: 'scopes/:scopeId/settings', element: <ScopeSettingsPage /> },
      { path: 'scopes/:scopeId/changelog', element: <ScopeChangelogPage /> },
      { path: 'jobs', element: <JobsPage /> },
      { path: 'jobs/:jobId', element: <JobDetailPage /> },
      { path: 'audit', element: <AuditPage /> },
      { path: 'audit/:entryId', element: <AuditEntryDetailPage /> },
      { path: 'infras', element: <InfraListPage /> },
      { path: 'infras/new', element: <InfraCreatePage /> },
      {
        path: 'infras/:infraId',
        element: <Navigate replace to="overview" />,
      },
      { path: 'infras/:infraId/overview', element: <InfraOverviewPage /> },
      { path: 'infras/:infraId/scopes', element: <InfraScopesPage /> },
      {
        path: 'infras/:infraId/block-templates',
        element: <InfraBlockTemplatesPage />,
      },
      {
        path: 'infras/:infraId/provider-types',
        element: <InfraProviderTypesPage />,
      },
      { path: 'infras/:infraId/providers', element: <InfraProvidersPage /> },
      {
        path: 'infras/:infraId/provider-sync',
        element: <InfraProviderSyncPage />,
      },
      { path: 'infras/:infraId/settings', element: <InfraSettingsPage /> },
      { path: 'infras/:infraId/changelog', element: <InfraChangelogPage /> },
      {
        path: 'block-templates/:blockTemplateId',
        element: <BlockTemplateDetailPage />,
      },
      {
        path: 'provider-types/:providerTypeId',
        element: <ProviderTypeDetailPage />,
      },
      {
        path: 'provider-types/:providerTypeId/providers',
        element: <ProviderTypeProvidersPage />,
      },
      { path: 'providers/:providerId', element: <ProviderDetailPage /> },
      {
        path: 'block-templates/:blockTemplateId/blocks',
        element: <BlockTemplateBlocksPage />,
      },
      {
        path: 'block-templates/:blockTemplateId/changelog',
        element: <BlockTemplateChangelogPage />,
      },
      {
        path: 'provider-types/:providerTypeId/changelog',
        element: <ProviderTypeChangelogPage />,
      },
      {
        path: 'providers/:providerId/changelog',
        element: <ProviderChangelogPage />,
      },
      { path: 'datasources', element: <DataSourceListPage /> },
      { path: 'datasources/new', element: <DataSourceCreatePage /> },
      {
        path: 'datasources/:dataSourceId',
        element: <Navigate replace to="files" />,
      },
      {
        path: 'datasources/:dataSourceId/files',
        element: <DataSourceFilesPage />,
      },
      {
        path: 'datasources/:dataSourceId/settings',
        element: <DataSourceSettingsPage />,
      },
      {
        path: 'datasources/:dataSourceId/changelog',
        element: <DataSourceChangelogPage />,
      },
      { path: 'files/:fileId', element: <DataFilePage /> },
      { path: 'files/:fileId/changelog', element: <DataFileChangelogPage /> },
      { path: 'admin/users', element: <UsersPage /> },
      { path: 'admin/users/:userId', element: <UserDetailPage /> },
      {
        path: 'admin/users/:userId/changelog',
        element: <UserChangelogPage />,
      },
      { path: 'admin/teams', element: <TeamsPage /> },
      { path: 'admin/teams/:teamId', element: <TeamDetailPage /> },
      { path: 'admin/teams/:teamId/changelog', element: <TeamChangelogPage /> },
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
