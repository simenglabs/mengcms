"use client";

import Link from "next/link";
import { use, useEffect, useState } from "react";
import { api } from "@/lib/api";
import { useT } from "@/lib/i18n";
import type { ContentType } from "@/lib/types";
import { EntryForm } from "@/components/EntryForm";

export default function NewEntryPage({ params }: { params: Promise<{ slug: string }> }) {
  const { slug } = use(params);
  const t = useT();
  const [ct, setCt] = useState<ContentType | null>(null);
  const [error, setError] = useState("");

  useEffect(() => {
    api
      .getContentType(slug)
      .then(setCt)
      .catch((e) => setError(e instanceof Error ? e.message : t("Failed to load", "Gagal memuat")));
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [slug]);

  if (error) return <p className="text-sm text-danger">{error}</p>;
  if (!ct) return <p className="text-sm text-muted">{t("Loading…", "Memuat…")}</p>;

  return (
    <div className="mx-auto space-y-5">
      <div>
        <Link href={`/content-types/${slug}/entries`} className="text-xs text-muted hover:text-brand">
          ← {t("Entries", "Entri")} {ct.name}
        </Link>
        <h1 className="mt-1 text-2xl font-semibold tracking-tight">
          {t("New", "Entri")} {ct.name} {t("entry", "baru")}
        </h1>
      </div>
      <EntryForm ct={ct} />
    </div>
  );
}
