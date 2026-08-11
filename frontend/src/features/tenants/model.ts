import type {
  Infra,
  InfraBrief,
  Tenant,
  TenantBrief,
  User,
} from '../../api/types';
import type { FormField } from '../../api/template-fields';
import type { StatusTone } from '../../components/status-badge';

export { formFields, type FormField } from '../../api/template-fields';

export type TenantRole = 'Superuser' | 'Owner' | 'Customer' | 'Read-only';

export function tenantRole(
  user: User | undefined,
  tenant: Tenant | TenantBrief,
  infra: Infra | InfraBrief | undefined,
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
