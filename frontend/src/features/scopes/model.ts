import type {
  Infra,
  InfraBrief,
  Scope,
  ScopeBrief,
  User,
} from '../../api/types';
import type { FormField } from '../../api/template-fields';
import type { StatusTone } from '../../components/status-badge';

export { formFields, type FormField } from '../../api/template-fields';

export type ScopeRole = 'Superuser' | 'Owner' | 'Customer' | 'Read-only';

export function scopeRole(
  user: User | undefined,
  scope: Scope | ScopeBrief,
  infra: Infra | InfraBrief | undefined,
): ScopeRole {
  if (user?.is_superuser) return 'Superuser';
  const teams = new Set((user?.teams ?? []).map((team) => team.id));
  if (infra?.team?.id && teams.has(infra.team.id)) return 'Owner';
  if (scope.granted_to?.id && teams.has(scope.granted_to.id)) {
    return 'Customer';
  }
  return 'Read-only';
}

export function canOperate(role: ScopeRole): boolean {
  return role !== 'Read-only';
}

export function canManage(role: ScopeRole): boolean {
  return role === 'Owner' || role === 'Superuser';
}

export function roleTone(role: ScopeRole): StatusTone {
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
    : undefined;
  return value === undefined &&
    field.type === 'boolean' &&
    field.mode === 'required'
    ? false
    : value;
}

export function blockValuesFor(
  fields: FormField[],
  draft: Record<string, unknown>,
  editing = false,
) {
  return Object.fromEntries(
    fields.flatMap((field) => {
      if (editing && field.secret && draft[field.name] === undefined) return [];
      const value = Object.prototype.hasOwnProperty.call(draft, field.name)
        ? draft[field.name]
        : field.type === 'boolean' && field.mode === 'required'
          ? false
          : undefined;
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
