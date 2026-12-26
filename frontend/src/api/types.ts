import type { components } from './schema';

type Schema<Name extends keyof components['schemas']> =
  components['schemas'][Name];

export type EntityLink =
  Schema<'github_com_amyasnikov_ibf_internal_domain_meta.Link'>;
export type DeletePreview = Schema<'api_rest.DeletePreviewResponse'>;

export type User =
  Schema<'github_com_amyasnikov_ibf_internal_service_auth.UserDTO'>;
export type UserList = Schema<'api_rest.UserListResponse'>;
export type UserCreate =
  Schema<'github_com_amyasnikov_ibf_internal_service_auth.UserCreateRequest'>;
export type UserUpdate =
  Schema<'github_com_amyasnikov_ibf_internal_service_auth.UserUpdateRequest'>;
export type Team =
  Schema<'github_com_amyasnikov_ibf_internal_service_auth.TeamDTO'>;
export type TeamList = Schema<'api_rest.TeamListResponse'>;
export type TeamCreate =
  Schema<'github_com_amyasnikov_ibf_internal_service_auth.TeamCreateRequest'>;
export type TeamUpdate =
  Schema<'github_com_amyasnikov_ibf_internal_service_auth.TeamUpdateRequest'>;

export type Infra =
  Schema<'github_com_amyasnikov_ibf_internal_service_infra.Infra'>;
export type InfraBrief =
  Schema<'github_com_amyasnikov_ibf_internal_service_infra.InfraBrief'>;
export type InfraList = Omit<Schema<'api_rest.InfraListResponse'>, 'items'> & {
  items?: InfraBrief[];
};
export type InfraCreate =
  Schema<'github_com_amyasnikov_ibf_internal_service_infra.InfraCreateRequest'>;
export type InfraUpdate =
  Schema<'github_com_amyasnikov_ibf_internal_service_infra.InfraUpdateRequest'>;
type GeneratedScope =
  Schema<'github_com_amyasnikov_ibf_internal_service_infra.InfraScope'>;
export type Scope = Omit<GeneratedScope, 'state'> & { state?: unknown };
export type ScopeBrief =
  Schema<'github_com_amyasnikov_ibf_internal_service_infra.InfraScopeBrief'>;
export type ScopeList = Omit<
  Schema<'api_rest.InfraScopeListResponse'>,
  'items'
> & {
  items?: ScopeBrief[];
};
export type ScopeCreate =
  Schema<'github_com_amyasnikov_ibf_internal_service_infra.InfraScopeCreateRequest'>;
export type ScopeUpdate = Omit<
  Schema<'github_com_amyasnikov_ibf_internal_service_infra.InfraScopeUpdateRequest'>,
  'default_provider' | 'granted_to'
> & {
  default_provider?: number | null;
  granted_to?: number | null;
};
export type ImportResource =
  Schema<'github_com_amyasnikov_ibf_internal_service_infra.ImportResource'>;

export type Block =
  Schema<'github_com_amyasnikov_ibf_internal_service_block.Block'>;
export type BlockBrief =
  Schema<'github_com_amyasnikov_ibf_internal_service_block.BlockBrief'>;
export type BlockList = Omit<Schema<'api_rest.BlockListResponse'>, 'items'> & {
  items?: BlockBrief[];
};
export type SavedFilter =
  Schema<'github_com_amyasnikov_ibf_internal_service_savedfilter.SavedFilter'>;
export type SavedFilterCreate =
  Schema<'github_com_amyasnikov_ibf_internal_service_savedfilter.CreateRequest'>;
export type SavedFilterUpdate =
  Schema<'github_com_amyasnikov_ibf_internal_service_savedfilter.UpdateRequest'>;
export type SavedFilterList = Schema<'api_rest.SavedFilterListResponse'>;
export type BlockCreate =
  Schema<'github_com_amyasnikov_ibf_internal_service_block.BlockCreateRequest'>;
export type BlockUpdate =
  Schema<'github_com_amyasnikov_ibf_internal_service_block.BlockUpdateRequest'>;
export type BlockTemplate =
  Schema<'github_com_amyasnikov_ibf_internal_service_block.BlockTemplate'>;
export type BlockTemplateBrief =
  Schema<'github_com_amyasnikov_ibf_internal_service_block.BlockTemplateBrief'>;
export type BlockTemplateList = Omit<
  Schema<'api_rest.BlockTemplateListResponse'>,
  'items'
> & { items?: BlockTemplateBrief[] };
export type BlockTemplateCreate =
  Schema<'github_com_amyasnikov_ibf_internal_service_block.BlockTemplateCreateRequest'>;
type GeneratedBlockTemplateUpdate =
  Schema<'github_com_amyasnikov_ibf_internal_service_block.BlockTemplateUpdateRequest'>;
export type BlockTemplateUpdate = Omit<
  GeneratedBlockTemplateUpdate,
  'validator'
> & {
  validator?: Schema<'github_com_amyasnikov_ibf_internal_service_block.ValidatorUpdateRequest'> | null;
};

type GeneratedProviderType =
  Schema<'github_com_amyasnikov_ibf_internal_service_provider.ProviderType'>;
export type ProviderType = Omit<
  GeneratedProviderType,
  'schema' | 'default_values'
> & {
  schema?: unknown;
  default_values?: Record<string, unknown>;
  default_value_meta?: Record<string, { secret?: boolean; source?: string }>;
};
export type ProviderTypeBrief =
  Schema<'github_com_amyasnikov_ibf_internal_service_provider.ProviderTypeBrief'>;
export type ProviderTypeList = Omit<
  Schema<'api_rest.ProviderTypeListResponse'>,
  'items'
> & {
  items?: ProviderTypeBrief[];
};
export type ProviderTypeCreate =
  Schema<'github_com_amyasnikov_ibf_internal_service_provider.ProviderTypeCreateRequest'>;
type GeneratedProvider =
  Schema<'github_com_amyasnikov_ibf_internal_service_provider.Provider'>;
export type Provider = Omit<GeneratedProvider, 'effective_values'> & {
  effective_values?: Record<string, unknown>;
  value_meta?: Record<string, { secret?: boolean; source?: string }>;
};
export type ProviderBrief =
  Schema<'github_com_amyasnikov_ibf_internal_service_provider.ProviderBrief'>;
export type ProviderList = Omit<
  Schema<'api_rest.ProviderListResponse'>,
  'items'
> & {
  items?: ProviderBrief[];
};
export type ProviderCreate = Omit<
  Schema<'github_com_amyasnikov_ibf_internal_service_provider.ProviderCreateRequest'>,
  'values'
> & { values: unknown };
export type ProviderUpdate = Omit<
  Schema<'github_com_amyasnikov_ibf_internal_service_provider.ProviderUpdateRequest'>,
  'values'
> & { values?: unknown };
export type ProviderSyncConfig =
  Schema<'github_com_amyasnikov_ibf_internal_service_provider.SyncConfig'>;
export type ProviderSyncRule =
  Schema<'github_com_amyasnikov_ibf_internal_service_provider.SyncRuleEntry'>;
export type ProviderSyncRuleRequest =
  Schema<'github_com_amyasnikov_ibf_internal_service_provider.SyncRuleRequest'>;
export type ProviderSyncFieldBinding =
  Schema<'github_com_amyasnikov_ibf_internal_domain_provider.FieldBinding'>;
export type ProviderSyncUpdate = Omit<
  Schema<'github_com_amyasnikov_ibf_internal_service_provider.SyncConfigUpdate'>,
  'data_source'
> & { data_source?: number | null };
export type ProviderSyncRequest =
  Schema<'github_com_amyasnikov_ibf_internal_service_provider.SyncRequest'>;

export type DataSource =
  Schema<'github_com_amyasnikov_ibf_internal_service_data.DataSource'>;
export type DataSourceBrief =
  Schema<'github_com_amyasnikov_ibf_internal_service_data.DataSourceBrief'>;
export type DataSourceList = Omit<
  Schema<'api_rest.DataSourceListResponse'>,
  'items'
> & { items?: DataSourceBrief[] };
export type DataSourceCreate =
  Schema<'github_com_amyasnikov_ibf_internal_service_data.DataSourceCreateRequest'>;
export type DataSourceUpdate =
  Schema<'github_com_amyasnikov_ibf_internal_service_data.DataSourceUpdateRequest'>;
export type DataFile =
  Schema<'github_com_amyasnikov_ibf_internal_service_data.DataFileBrief'>;
export type DataFileFull =
  Schema<'github_com_amyasnikov_ibf_internal_service_data.DataFileFull'>;
export type DataFileList = Schema<'api_rest.DataFileListResponse'>;
export type DataFileCreate =
  Schema<'github_com_amyasnikov_ibf_internal_service_data.DataFileCreateRequest'>;
export type DataFileUpdate =
  Schema<'github_com_amyasnikov_ibf_internal_service_data.DataFileUpdateRequest'>;

export type Job = Schema<'api_rest.JobResponse'> & {
  finished_at?: string | null;
  started_at?: string | null;
};
export type JobBrief =
  Schema<'github_com_amyasnikov_ibf_internal_service_jobs.JobBrief'>;
export type JobList = Omit<Schema<'api_rest.JobListResponse'>, 'items'> & {
  items?: JobBrief[];
};

type AuditJob = Omit<
  Schema<'github_com_amyasnikov_ibf_internal_domain_audit.Job'>,
  'arguments'
> & { arguments?: unknown };
export type AuditEntry = Omit<Schema<'api_rest.AuditEntryResponse'>, 'job'> & {
  job?: AuditJob;
};
export type AuditEntryBrief = Omit<AuditEntry, 'details_status' | 'diff'>;
export type AuditChange =
  Schema<'github_com_amyasnikov_ibf_internal_domain_audit.Change'>;
export type AuditDiff =
  Schema<'github_com_amyasnikov_ibf_internal_domain_audit.Diff'>;
export type AuditList = Omit<Schema<'api_rest.AuditListResponse'>, 'items'> & {
  items?: AuditEntry[];
};

export type ListResult<Item> = {
  items?: Item[];
  last_page?: boolean;
  total?: number;
};
