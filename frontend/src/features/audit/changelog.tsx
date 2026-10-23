import { EntityTabs } from '../../components/entity-tabs';
import type { AuditSource } from './api';
import { AuditEntriesPanel } from './audit-list';

// A Changelog tab for EntityTabs, disabled with the reason when it is unreadable.
// eslint-disable-next-line react-refresh/only-export-components
export function changelogTab(
  to: string,
  canRead: boolean,
  deniedReason: string,
) {
  return {
    label: 'Changelog',
    to,
    disabled: !canRead,
    title: canRead ? undefined : deniedReason,
  };
}

// Tabs of an entity page that has only its own section and a changelog.
export function ChangelogTabs({
  entityLabel,
  entityTo,
  changelogTo = `${entityTo}/changelog`,
  label = `${entityLabel} sections`,
  canRead,
  deniedReason,
}: {
  entityLabel: string;
  entityTo: string;
  changelogTo?: string;
  label?: string;
  canRead: boolean;
  deniedReason: string;
}) {
  return (
    <EntityTabs
      label={label}
      tabs={[
        { label: entityLabel, to: entityTo, end: true },
        changelogTab(changelogTo, canRead, deniedReason),
      ]}
    />
  );
}

// A changelog page body: the entries when readable, otherwise the reason.
export function ChangelogPanel({
  source,
  canRead,
  deniedReason,
  backLabel,
  toolbar,
}: {
  // Undefined while the owner the entries are read through is unknown.
  source: AuditSource | undefined;
  canRead: boolean;
  deniedReason: string;
  backLabel: string;
  toolbar?: boolean;
}) {
  if (!source) {
    return (
      <p className="text-sm text-slate-600" role="status">
        Loading changelog…
      </p>
    );
  }
  if (!canRead) return <p role="alert">{deniedReason}.</p>;
  return (
    <AuditEntriesPanel
      backLabel={backLabel}
      source={source}
      toolbar={toolbar}
    />
  );
}
