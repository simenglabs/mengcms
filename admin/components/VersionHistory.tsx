"use client";

import { useState } from "react";
import { useT } from "@/lib/i18n";
import type { ContentType, Version } from "@/lib/types";
import { Button, StatusBadge } from "./ui";

export function VersionHistory({
  ct,
  versions,
  onRevert,
}: {
  ct: ContentType;
  versions: Version[];
  onRevert: (versionId: string) => Promise<void>;
}) {
  const t = useT();
  const [busyId, setBusyId] = useState("");
  const firstKey = ct.fields[0]?.key;

  return (
    <div className="rounded-xl border border-border bg-surface p-4">
      <h2 className="text-sm font-semibold">{t("History", "Riwayat")}</h2>
      <p className="mt-0.5 text-xs text-muted">
        {t("Every save records a version. Restore any time.", "Setiap penyimpanan merekam versi. Pulihkan kapan saja.")}
      </p>
      {versions.length === 0 ? (
        <p className="mt-3 text-sm text-faint">{t("No past versions yet.", "Belum ada versi lama.")}</p>
      ) : (
        <ul className="mt-3 divide-y divide-border">
          {versions.map((v) => (
            <li key={v.id} className="flex items-center justify-between gap-3 py-2.5 text-sm">
              <div className="min-w-0">
                <div className="flex items-center gap-2">
                  <StatusBadge status={v.status} />
                  <span className="truncate text-muted">
                    {firstKey ? String(v.data[firstKey] ?? "—") : "—"}
                  </span>
                </div>
                <time className="text-xs text-faint">
                  {new Date(v.createdAt).toLocaleString()}
                </time>
              </div>
              <Button
                variant="ghost"
                disabled={busyId === v.id}
                onClick={async () => {
                  setBusyId(v.id);
                  try {
                    await onRevert(v.id);
                  } finally {
                    setBusyId("");
                  }
                }}
              >
                {busyId === v.id ? t("Restoring…", "Memulihkan…") : t("Restore", "Pulihkan")}
              </Button>
            </li>
          ))}
        </ul>
      )}
    </div>
  );
}
