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

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === 'object' && value !== null && !Array.isArray(value);
}

function normalizedObjectValue(
  schema: FormField[] | undefined,
  value: unknown,
): Record<string, unknown> {
  const source = isRecord(value) ? value : {};
  return Object.fromEntries(
    (schema ?? []).flatMap((field) => {
      const child = Object.prototype.hasOwnProperty.call(source, field.name)
        ? source[field.name]
        : field.type === 'boolean' && field.mode === 'required'
          ? false
          : undefined;
      return child === undefined ? [] : [[field.name, child]];
    }),
  );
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
          : field.type === 'array' && field.mode === 'required'
            ? []
            : field.type === 'object' && field.mode === 'required'
              ? normalizedObjectValue(field.schema, {})
              : undefined;
      if (value === undefined) return [];
      if (field.type === 'object') {
        return [
          [
            field.name,
            value === null ? null : normalizedObjectValue(field.schema, value),
          ],
        ];
      }
      if (field.type === 'array' && Array.isArray(value)) {
        return [
          [
            field.name,
            field.item_type === 'object'
              ? value.map((item) =>
                  normalizedObjectValue(field.object_schema, item),
                )
              : value,
          ],
        ];
      }
      return [[field.name, value]];
    }),
  );
}

export function sameBlockValues(
  left: Record<string, unknown>,
  right: Record<string, unknown>,
) {
  return sameJsonValue(left, right);
}

function sameJsonValue(left: unknown, right: unknown): boolean {
  if (Object.is(left, right)) return true;
  if (Array.isArray(left) || Array.isArray(right)) {
    return (
      Array.isArray(left) &&
      Array.isArray(right) &&
      left.length === right.length &&
      left.every((item, index) => sameJsonValue(item, right[index]))
    );
  }
  if (isRecord(left) || isRecord(right)) {
    if (!isRecord(left) || !isRecord(right)) return false;
    const leftKeys = Object.keys(left);
    const rightKeys = Object.keys(right);
    return (
      leftKeys.length === rightKeys.length &&
      leftKeys.every(
        (key) =>
          Object.prototype.hasOwnProperty.call(right, key) &&
          sameJsonValue(left[key], right[key]),
      )
    );
  }
  return false;
}

export function blockStatusTone(status: string | undefined): StatusTone {
  if (status === 'applied') return 'success';
  if (status === 'changed') return 'warning';
  return 'neutral';
}
