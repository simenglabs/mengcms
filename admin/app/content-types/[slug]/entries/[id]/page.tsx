"use client";

import Link from "next/link";
import { use, useEffect, useState } from "react";
import { api } from "@/lib/api";
import { useT } from "@/lib/i18n";
import type { ContentType, Entry, Version } from "@/lib/types";
import { EntryForm } from "@/components/EntryForm";
import { VersionHistory } from "@/components/VersionHistory";

export default function EditEntryPage({
  params,
}: {
  params: Promise<{ slug: string; id: string }>;
}) {
  const { slug, id } = use(params);
  const t = useT();
  const [ct, setCt] = useState<ContentType | null>(null);
  const [entry, setEntry] = useState<Entry | null>(null);
  const [versions, setVersions] = useState<Version[]>([]);
  const [formKey, setFormKey] = useState(0);
  const [error, setError] = useState("");

  async function load() {
    const [c, e, v] = await Promise.all([
      api.getContentType(slug),
      api.getEntry(slug, id),
      api.listVersions(slug, id),
    ]);
    setCt(c);
    setEntry(e);
    setVersions(v);
  }
  useEffect(() => {
    load().catch((err) => setError(err instanceof Error ? err.message : t("Failed to load", "Gagal memuat")));
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [slug, id]);

  async function revert(versionId: string) {
    await api.revertEntry(slug, id, versionId);
    await load();
    setFormKey((k) => k + 1); // remount form so it shows the reverted values
  }

  if (error) return <p className="text-sm text-danger">{error}</p>;
  if (!ct || !entry) return <p className="text-sm text-muted">{t("Loading…", "Memuat…")}</p>;

  return (
    <div className="mx-auto space-y-6 grid grid-cols-3 gap-2">
      <div className="col-span-2">
        <div>
          <Link href={`/content-types/${slug}/entries`} className="text-xs text-muted hover:text-brand">
            ← {t("Entries", "Entri")} {ct.name}
          </Link>
          <h1 className="mt-1 text-2xl font-semibold tracking-tight">{t("Edit entry", "Edit entri")}</h1>
        </div>
        <EntryForm key={formKey} ct={ct} entry={entry} />
      </div>
      <div className="col-span-1 mt-36">
        <VersionHistory ct={ct} versions={versions} onRevert={revert} />
      </div>
    </div>
  );
}
