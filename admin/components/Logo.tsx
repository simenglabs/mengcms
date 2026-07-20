// MengCMS mark: a "layers" glyph on an emerald→forest tile — a nod to the
// three-layer architecture (schema · content · delivery). Paired with a
// two-tone wordmark. Distinct from the old "M" stroke mark.
export function Logo({ size = 28, wordmark = true }: { size?: number; wordmark?: boolean }) {
  return (
    <span className="flex items-center gap-2">
      <svg width={size} height={size} viewBox="0 0 32 32" aria-hidden="true">
        <defs>
          <linearGradient id="meng-mark" x1="0" y1="0" x2="1" y2="1">
            <stop offset="0" stopColor="#34d399" />
            <stop offset="1" stopColor="#0a5b2e" />
          </linearGradient>
        </defs>
        <rect width="32" height="32" rx="9" fill="url(#meng-mark)" />
        {/* top layer (filled) */}
        <path d="M16 6.5 L26 11.5 L16 16.5 L6 11.5 Z" fill="#fff" />
        {/* two lower layers (outlined) */}
        <path
          d="M6 15.5 L16 20.5 L26 15.5"
          fill="none"
          stroke="#fff"
          strokeOpacity="0.85"
          strokeWidth="2.1"
          strokeLinecap="round"
          strokeLinejoin="round"
        />
        <path
          d="M6 19.5 L16 24.5 L26 19.5"
          fill="none"
          stroke="#fff"
          strokeOpacity="0.6"
          strokeWidth="2.1"
          strokeLinecap="round"
          strokeLinejoin="round"
        />
      </svg>
      {wordmark && (
        <span className="text-[15px] font-bold tracking-tight text-ink">
          Meng<span className="text-brand">CMS</span>
        </span>
      )}
    </span>
  );
}
