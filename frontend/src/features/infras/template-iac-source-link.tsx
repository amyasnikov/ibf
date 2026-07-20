import { Link } from 'react-router-dom';

import type { BlockTemplate } from '../../api/types';
import { formatIaCSourceValue, iacSourceLink } from './template-source';

type TemplateIaCSource = BlockTemplate['iac'];

export function TemplateIaCSourceLink({
  iac,
  className = 'icn-link font-mono text-xs',
}: {
  iac?: TemplateIaCSource | null;
  className?: string;
}) {
  const dataSourceId = iac?.data_source?.id;
  const path = iac?.path;
  const label = formatIaCSourceValue(iac?.data_source?.name, path);
  const to = iacSourceLink(dataSourceId, path);

  if (!label) return <>—</>;
  if (!to) return <span className="font-mono text-xs">{label}</span>;

  return (
    <Link className={className} to={to}>
      {label}
    </Link>
  );
}
