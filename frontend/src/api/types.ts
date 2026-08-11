import type { components } from './schema';

type Schema<Name extends keyof components['schemas']> =
  components['schemas'][Name];

export type EntityLink =
  Schema<'github_com_amyasnikov_iacinator_internal_domain_meta.Link'>;
export type DeletePreview = Schema<'api_rest.DeletePreviewResponse'>;

export type User =
  Schema<'github_com_amyasnikov_iacinator_internal_service_auth.UserDTO'>;
export type UserList = Schema<'api_rest.UserListResponse'>;
export type UserCreate =
  Schema<'github_com_amyasnikov_iacinator_internal_service_auth.UserCreateRequest'>;
export type UserUpdate =
  Schema<'github_com_amyasnikov_iacinator_internal_service_auth.UserUpdateRequest'>;
export type Team =
  Schema<'github_com_amyasnikov_iacinator_internal_service_auth.TeamDTO'>;
export type TeamList = Schema<'api_rest.TeamListResponse'>;
export type TeamCreate =
  Schema<'github_com_amyasnikov_iacinator_internal_service_auth.TeamCreateRequest'>;
export type TeamUpdate =
  Schema<'github_com_amyasnikov_iacinator_internal_service_auth.TeamUpdateRequest'>;

export type Infra =
  Schema<'github_com_amyasnikov_iacinator_internal_service_infra.Infra'>;
export type InfraBrief =
  Schema<'github_com_amyasnikov_iacinator_internal_service_infra.InfraBrief'>;
export type InfraList = Omit<Schema<'api_rest.InfraListResponse'>, 'items'> & {
  items?: InfraBrief[];
};
export type InfraCreate =
  Schema<'github_com_amyasnikov_iacinator_internal_service_infra.InfraCreateRequest'>;
export type InfraUpdate =
  Schema<'github_com_amyasnikov_iacinator_internal_service_infra.InfraUpdateRequest'>;
type GeneratedTenant =
  Schema<'github_com_amyasnikov_iacinator_internal_service_infra.InfraTenant'>;
export type Tenant = Omit<GeneratedTenant, 'state'> & {
  state?: unknown;
  last_diff?: string;
  last_diff_at?: string;
};
export type TenantBrief =
  Schema<'github_com_amyasnikov_iacinator_internal_service_infra.InfraTenantBrief'> & {
    last_diff_at?: string;
  };
export type TenantList = Omit<
  Schema<'api_rest.InfraTenantListResponse'>,
  'items'
> & {
  items?: TenantBrief[];
};
export type TenantCreate =
  Schema<'github_com_amyasnikov_iacinator_internal_service_infra.InfraTenantCreateRequest'>;
export type TenantUpdate = Omit<
  Schema<'github_com_amyasnikov_iacinator_internal_service_infra.InfraTenantUpdateRequest'>,
  'default_provider' | 'granted_to'
> & {
  default_provider?: number | null;
  granted_to?: number | null;
};

export type Block =
  Schema<'github_com_amyasnikov_iacinator_internal_service_block.Block'>;
export type BlockBrief =
  Schema<'github_com_amyasnikov_iacinator_internal_service_block.BlockBrief'>;
export type BlockList = Omit<Schema<'api_rest.BlockListResponse'>, 'items'> & {
  items?: BlockBrief[];
};
export type BlockCreate =
  Schema<'github_com_amyasnikov_iacinator_internal_service_block.BlockCreateRequest'>;
export type BlockUpdate =
  Schema<'github_com_amyasnikov_iacinator_internal_service_block.BlockUpdateRequest'>;
export type BlockTemplate =
  Schema<'github_com_amyasnikov_iacinator_internal_service_block.BlockTemplate'>;
export type BlockTemplateBrief =
  Schema<'github_com_amyasnikov_iacinator_internal_service_block.BlockTemplateBrief'>;
export type BlockTemplateList = Omit<
  Schema<'api_rest.BlockTemplateListResponse'>,
  'items'
> & { items?: BlockTemplateBrief[] };
export type BlockTemplateCreate =
  Schema<'github_com_amyasnikov_iacinator_internal_service_block.BlockTemplateCreateRequest'>;
type GeneratedBlockTemplateUpdate =
  Schema<'github_com_amyasnikov_iacinator_internal_service_block.BlockTemplateUpdateRequest'>;
export type BlockTemplateUpdate = Omit<
  GeneratedBlockTemplateUpdate,
  'validator'
> & {
  validator?: Schema<'github_com_amyasnikov_iacinator_internal_service_block.ValidatorUpdateRequest'> | null;
};

type GeneratedProviderType =
  Schema<'github_com_amyasnikov_iacinator_internal_service_provider.ProviderType'>;
export type ProviderType = Omit<GeneratedProviderType, 'schema'> & {
  schema?: unknown;
  last_sync_job?: EntityLink | null;
  schema_is_syncing?: boolean;
};
export type ProviderTypeBrief =
  Schema<'github_com_amyasnikov_iacinator_internal_service_provider.ProviderTypeBrief'> & {
    last_sync_job?: EntityLink | null;
    schema_is_syncing?: boolean;
  };
export type ProviderTypeList = Omit<
  Schema<'api_rest.ProviderTypeListResponse'>,
  'items'
> & {
  items?: ProviderTypeBrief[];
};
export type ProviderTypeCreate =
  Schema<'github_com_amyasnikov_iacinator_internal_service_provider.ProviderTypeCreateRequest'>;
type GeneratedProvider =
  Schema<'github_com_amyasnikov_iacinator_internal_service_provider.Provider'>;
export type Provider = Omit<GeneratedProvider, 'values'> & { values?: unknown };
export type ProviderBrief =
  Schema<'github_com_amyasnikov_iacinator_internal_service_provider.ProviderBrief'>;
export type ProviderList = Omit<
  Schema<'api_rest.ProviderListResponse'>,
  'items'
> & {
  items?: ProviderBrief[];
};
export type ProviderCreate = Omit<
  Schema<'github_com_amyasnikov_iacinator_internal_service_provider.ProviderCreateRequest'>,
  'values'
> & { values: unknown };
export type ProviderUpdate = Omit<
  Schema<'github_com_amyasnikov_iacinator_internal_service_provider.ProviderUpdateRequest'>,
  'values'
> & { values?: unknown };

type GeneratedDataSource =
  Schema<'github_com_amyasnikov_iacinator_internal_service_data.DataSource'>;
export type DataSource = Omit<GeneratedDataSource, 'last_sync_job'> & {
  last_sync_job?: EntityLink | null;
};
export type DataSourceBrief =
  Schema<'github_com_amyasnikov_iacinator_internal_service_data.DataSourceBrief'> & {
    last_sync_job?: EntityLink | null;
  };
export type DataSourceList = Omit<
  Schema<'api_rest.DataSourceListResponse'>,
  'items'
> & { items?: DataSourceBrief[] };
export type DataSourceCreate =
  Schema<'github_com_amyasnikov_iacinator_internal_service_data.DataSourceCreateRequest'>;
export type DataSourceUpdate =
  Schema<'github_com_amyasnikov_iacinator_internal_service_data.DataSourceUpdateRequest'>;
export type DataFile =
  Schema<'github_com_amyasnikov_iacinator_internal_service_data.DataFileBrief'>;
export type DataFileFull =
  Schema<'github_com_amyasnikov_iacinator_internal_service_data.DataFileFull'>;
export type DataFileList = Schema<'api_rest.DataFileListResponse'>;
export type DataFileCreate =
  Schema<'github_com_amyasnikov_iacinator_internal_service_data.DataFileCreateRequest'>;
export type DataFileUpdate =
  Schema<'github_com_amyasnikov_iacinator_internal_service_data.DataFileUpdateRequest'>;

export type Job = Schema<'api_rest.JobResponse'> & {
  finished_at?: string | null;
  started_at?: string | null;
};
export type JobBrief =
  Schema<'github_com_amyasnikov_iacinator_internal_service_jobs.JobBrief'>;
export type JobList = Omit<Schema<'api_rest.JobListResponse'>, 'items'> & {
  items?: JobBrief[];
};

export type ListResult<Item> = {
  items?: Item[];
  last_page?: boolean;
  total?: number;
};
