"use client";

import { useEffect, useState } from "react";
import { api } from "@/lib/api";
import type { Branding } from "@/lib/types";
import { Logo } from "./Logo";

// useBranding loads the public platform name/logo (unauthenticated endpoint).
export function useBranding() {
  const [b, setB] = useState<Branding | null>(null);
  useEffect(() => {
    api.publicBranding().then(setB).catch(() => setB(null));
  }, []);
  return b;
}

// Brand renders the platform mark: custom logo + name when set, otherwise the
// default MengCMS mark.
export function Brand({ size = 28, wordmark = true }: { size?: number; wordmark?: boolean }) {
  const b = useBranding();
  const name = b?.platformName?.trim();
  const logoUrl = b?.logoMediaId ? `/api/media/${b.logoMediaId}` : "";

  const mark = logoUrl ? (
    // eslint-disable-next-line @next/next/no-img-element
    <img
      src={logoUrl}
      alt={name || "Logo"}
      className="rounded-lg object-contain"
      style={{ width: size, height: size }}
    />
  ) : (
    <Logo size={size} wordmark={false} />
  );

  if (!wordmark) return mark;

  return (
    <span className="flex items-center gap-2">
      {mark}
      {name ? (
        <span className="text-[15px] font-bold tracking-tight text-ink">{name}</span>
      ) : (
        <span className="text-[15px] font-bold tracking-tight text-ink">
          Meng<span className="text-brand">CMS</span>
        </span>
      )}
    </span>
  );
}
