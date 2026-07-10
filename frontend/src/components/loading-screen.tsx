export function LoadingScreen({ label = 'Loading…' }: { label?: string }) {
  return (
    <div
      className="grid min-h-screen place-items-center bg-[#f6f8fa] px-6 text-sm text-slate-600"
      role="status"
    >
      <span className="inline-flex items-center gap-3">
        <span
          aria-hidden="true"
          className="size-4 animate-spin rounded-full border-2 border-slate-300 border-t-slate-700"
        />
        {label}
      </span>
    </div>
  );
}
