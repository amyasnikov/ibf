import type { Infra, Tenant, User } from '../../api/types';
import type { StatusTone } from '../../components/status-badge';

export type TenantRole = 'Superuser' | 'Owner' | 'Customer' | 'Read-only';

export function tenantRole(
  user: User | undefined,
  tenant: Tenant,
  infra: Infra | undefined,
): TenantRole {
  if (user?.is_superuser) return 'Superuser';
  const teams = new Set((user?.teams ?? []).map((team) => team.id));
  if (infra?.team?.id && teams.has(infra.team.id)) return 'Owner';
  if (tenant.granted_to?.id && teams.has(tenant.granted_to.id)) {
    return 'Customer';
  }
  return 'Read-only';
}

export function canOperate(role: TenantRole): boolean {
  return role !== 'Read-only';
}

export function canManage(role: TenantRole): boolean {
  return role === 'Owner' || role === 'Superuser';
}

export function roleTone(role: TenantRole): StatusTone {
  if (role === 'Superuser') return 'info';
  if (role === 'Owner') return 'success';
  if (role === 'Customer') return 'warning';
  return 'neutral';
}

export function positiveInteger(value: string | null): number | undefined {
  const parsed = Number(value);
  return Number.isInteger(parsed) && parsed > 0 ? parsed : undefined;
}

type FieldType = 'block' | 'boolean' | 'number' | 'provider' | 'string';

export type FormField = {
  block_accessor?: string;
  block_template?: number;
  choices?: string[];
  default?: unknown;
  description?: string;
  max?: number;
  min?: number;
  mode?: 'hidden' | 'optional' | 'required' | string;
  name: string;
  provider_alias?: string;
  provider_type?: number;
  regex?: string;
  type: FieldType;
  verbose_name?: string;
};

function record(value: unknown): value is Record<string, unknown> {
  return typeof value === 'object' && value !== null && !Array.isArray(value);
}

const fieldTypes = new Set<FieldType>([
  'block',
  'boolean',
  'number',
  'provider',
  'string',
]);

export function formFields(value: unknown): FormField[] {
  if (!Array.isArray(value)) return [];
  return value.flatMap((item) => {
    if (!record(item) || typeof item.name !== 'string') return [];
    if (
      typeof item.type !== 'string' ||
      !fieldTypes.has(item.type as FieldType)
    ) {
      return [];
    }
    return [item as FormField];
  });
}

export function blockFieldValue(
  field: FormField,
  draft: Record<string, unknown>,
) {
  const value = Object.prototype.hasOwnProperty.call(draft, field.name)
    ? draft[field.name]
    : field.default;
  return value === undefined &&
    field.type === 'boolean' &&
    field.mode === 'required'
    ? false
    : value;
}

export function blockValuesFor(
  fields: FormField[],
  draft: Record<string, unknown>,
) {
  return Object.fromEntries(
    fields.flatMap((field) => {
      const value = blockFieldValue(field, draft);
      return value === undefined ? [] : [[field.name, value]];
    }),
  );
}

export function sameBlockValues(
  left: Record<string, unknown>,
  right: Record<string, unknown>,
) {
  const keys = new Set([...Object.keys(left), ...Object.keys(right)]);
  return [...keys].every((key) => Object.is(left[key], right[key]));
}

export function blockStatusTone(status: string | undefined): StatusTone {
  if (status === 'applied') return 'success';
  if (status === 'changed') return 'warning';
  return 'neutral';
}
