export function dataSourceFilesLink(
  dataSourceId: number | undefined,
): string | undefined {
  return dataSourceId ? `/datasources/${dataSourceId}/files` : undefined;
}

export function dataSourcePathLink(
  dataSourceId: number | undefined,
  path: string | undefined,
): string | undefined {
  if (!dataSourceId || !path) return undefined;
  const params = new URLSearchParams({ q: path });
  return `/datasources/${dataSourceId}/files?${params}`;
}

export function formatIaCSourceValue(
  sourceName: string | undefined,
  path: string | undefined,
): string | undefined {
  if (!sourceName && !path) return undefined;
  if (!sourceName) return path;
  if (!path) return sourceName;
  return `${sourceName}:${path}`;
}

export function iacSourceLink(
  dataSourceId: number | undefined,
  path: string | undefined,
): string | undefined {
  return (
    dataSourcePathLink(dataSourceId, path) ?? dataSourceFilesLink(dataSourceId)
  );
}
