import { useQueries, useQuery } from '@tanstack/react-query';

import {
  ENTITY_PICKER_PAGE_SIZE,
  EntityPicker,
  toEntityPage,
} from '../../components/entity-picker';
import type { User } from '../../api/types';
import { getUser, listUsers, userKeys } from './api';

function userOption(user: User) {
  return { value: user.id!, label: user.username ?? `#${user.id}` };
}

async function loadUserOptions(q: string, page: number, signal: AbortSignal) {
  return toEntityPage(
    await listUsers({ q, page, size: ENTITY_PICKER_PAGE_SIZE }, signal),
    userOption,
  );
}

export function UserPicker({
  value,
  onChange,
  required = false,
}: {
  required?: boolean;
  value?: number;
  onChange: (value: number | undefined) => void;
}) {
  const selected = useQuery({
    queryKey: userKeys.detail(value ?? 0),
    queryFn: () => getUser(value!),
    enabled: value !== undefined,
  });
  return (
    <EntityPicker
      aria-label="User"
      required={required}
      value={value}
      onValueChange={onChange}
      selectedOption={selected.data?.id ? userOption(selected.data) : undefined}
      queryKey={['users', 'user-picker']}
      loadOptions={loadUserOptions}
    />
  );
}

export function UserMultiPicker({
  id,
  label = 'Users',
  values,
  onChange,
}: {
  id?: string;
  label?: string;
  values: number[];
  onChange: (values: number[]) => void;
}) {
  const selected = useQueries({
    queries: values.map((value) => ({
      queryKey: userKeys.detail(value),
      queryFn: () => getUser(value),
    })),
  });
  return (
    <EntityPicker
      aria-label={label}
      id={id}
      multiple
      values={values}
      onValuesChange={onChange}
      placeholder="Search users…"
      selectedOptions={values.map((value, index) => {
        const user = selected[index]?.data;
        return user?.id ? userOption(user) : { value, label: `#${value}` };
      })}
      queryKey={['users', 'user-multi-picker']}
      loadOptions={loadUserOptions}
    />
  );
}
