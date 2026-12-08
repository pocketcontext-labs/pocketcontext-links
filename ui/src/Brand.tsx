export default function Brand({ compact = false }: { compact?: boolean }) {
  return (
    <div className="inline-flex items-center gap-2.5 select-none">
      <svg
        xmlns="http://www.w3.org/2000/svg"
        viewBox="0 0 32 32"
        width="28"
        height="28"
        aria-hidden="true"
        className="shrink-0"
      >
        <rect x="2" y="2" width="28" height="28" rx="8" fill="var(--pc-accent)" />
        <rect x="7" y="7" width="8" height="8" rx="2.2" fill="var(--pc-accent-text)" />
        <rect x="17" y="7" width="8" height="12" rx="2.2" fill="var(--pc-accent-text)" opacity="0.88" />
        <rect x="7" y="17" width="8" height="8" rx="2.2" fill="var(--pc-accent-text)" opacity="0.72" />
        <rect x="17" y="21" width="8" height="4" rx="1.8" fill="var(--pc-accent-text)" opacity="0.95" />
      </svg>
      {!compact && (
        <div className="leading-tight">
          <div className="text-sm font-semibold tracking-tight">PocketContext</div>
          <div className="text-[11px] font-semibold uppercase tracking-[0.16em] text-[var(--pc-accent)]">
            Links
          </div>
        </div>
      )}
    </div>
  );
}
