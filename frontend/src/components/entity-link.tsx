import { Link } from 'react-router-dom';

import { entityPath } from '../api/entity-links';

type EntityRef = {
  id?: number;
  name?: string | null;
};

type EntityRefLinkProps = {
  entity: string;
  item?: EntityRef | null;
  tenantId?: number;
  className?: string;
  empty?: string;
};

function entityRefLabel(
  item: EntityRef | null | undefined,
  empty = '—',
): string {
  const name = item?.name?.trim();
  if (name) return name;
  if (item?.id !== undefined) return `#${item.id}`;
  return empty;
}

export function EntityRefLink({
  entity,
  item,
  tenantId,
  className = 'icn-link',
  empty = '—',
}: EntityRefLinkProps) {
  const path = entityPath(entity, item?.id, { tenantId });
  const label = entityRefLabel(item, empty);

  if (!path) {
    return <>{label}</>;
  }

  return (
    <Link className={className} to={path}>
      {label}
    </Link>
  );
}
