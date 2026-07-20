"use client";

import Link from "next/link";
import { use, useEffect, useState } from "react";
import { ImageOff, Plus } from "lucide-react";
import { api } from "@/lib/api";
import { can, useMe } from "@/lib/me";
import { useT } from "@/lib/i18n";
import { useDialog } from "@/lib/dialog";
import type { ContentType, Entry, Field } from "@/lib/types";
import { CtIcon } from "@/components/icons";
import { Button, StatusBadge } from "@/components/ui";

// Render a cell value per field type: dropdown/boolean as chips, richtext stripped.
function CellValue({ field, value }: { field: Field; value: unknown }) {
  const t = useT();
  if (value == null || value === "" || (Array.isArray(value) && value.length === 0))
    return <span className="text-faint">—</span>;
  if (field.type === "dropdown")
    return <span className="badge badge-ghost badge-sm">{String(value)}</span>;
  if (field.type === "boolean")
    return <span className="badge badge-ghost badge-sm">{value ? t("Yes", "Ya") : t("No", "Tidak")}</span>;
  if (field.type === "richtext")
    return (
      <span className="line-clamp-1 text-muted">
        {String(value).replace(/<[^>]+>/g, " ").replace(/\s+/g, " ").trim().slice(0, 80)}
      </span>
    );
  if (field.type === "relation")
    return <span className="text-muted">{(value as string[]).length} ✕</span>;
  return <span>{String(value)}</span>;
}

export default function EntriesPage({ params }: { params: Promise<{ slug: string }> }) {
  const { slug } = use(params);
  const { me } = useMe();
  const t = useT();
  const dialog = useDialog();
  const [ct, setCt] = useState<ContentType | null>(null);
  const [entries, setEntries] = useState<Entry[]>([]);
  const [error, setError] = useState("");
  const [loading, setLoading] = useState(true);

  async function load() {
    const [c, list] = await Promise.all([api.getContentType(slug), api.listEntries(slug)]);
    setCt(c);
    setEntries(list.data);
  }
  useEffect(() => {
    load()
      .catch((e) => setError(e instanceof Error ? e.message : t("Failed to load", "Gagal memuat")))
      .finally(() => setLoading(false));
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [slug]);

  async function setStatus(id: string, status: "published" | "draft") {
    await api.updateEntry(slug, id, { status });
    await load();
  }
  async function remove(id: string) {
    if (!(await dialog.confirm(t("Delete this entry?", "Hapus entri ini?"), { danger: true, confirmText: t("Delete", "Hapus") })))
      return;
    await api.deleteEntry(slug, id);
    await load();
  }

  if (error) return <p className="text-sm text-danger">{error}</p>;
  if (loading || !ct) return <p className="text-sm text-muted">{t("Loading…", "Memuat…")}</p>;

  const isAdmin = me?.isAdmin ?? false;
  const canCreate = can(me, slug, "create");
  const canUpdate = can(me, slug, "update");
  const canDelete = can(me, slug, "delete");
  const canPublish = canUpdate || can(me, slug, "publish");
  const thumbField = ct.fields.find((f) => f.type === "media");
  const cols = ct.fields.filter((f) => f.type !== "media").slice(0, 3);

  return (
    <div className="space-y-5">
      <div className="flex items-center justify-between">
        <div className="flex items-center gap-3">
          <span className="grid size-10 place-items-center rounded-xl bg-brand-soft text-brand-ink">
            <CtIcon name={ct.icon} className="size-5" />
          </span>
          <h1 className="display text-3xl">
            {t("Entries", "Entri")} <span className="accent">{ct.name}</span>
          </h1>
        </div>
        <div className="flex gap-2">
          {isAdmin && (
            <Link href={`/content-types/${ct.slug}`}>
              <Button variant="ghost">{t("Structure", "Struktur")}</Button>
            </Link>
          )}
          {canCreate && (
            <Link href={`/content-types/${ct.slug}/entries/new`}>
              <Button>
                <Plus className="size-4" strokeWidth={2.5} />
                {t("New entry", "Entri baru")}
              </Button>
            </Link>
          )}
        </div>
      </div>

      {entries.length === 0 ? (
        <p className="rounded-2xl border border-dashed border-border p-10 text-center text-sm text-muted">
          {t("No entries yet.", "Belum ada entri.")}
        </p>
      ) : (
        <div className="overflow-x-auto rounded-2xl border border-base-300 bg-base-100">
          <table className="table table-sm">
            <thead>
              <tr className="border-b border-border text-left text-xs text-muted">
                {thumbField && <th className="w-14 px-4 py-3" />}
                {cols.map((c) => (
                  <th key={c.id} className="px-4 py-3 font-medium">
                    {c.label}
                  </th>
                ))}
                <th className="px-4 py-3 font-medium">{t("Status", "Status")}</th>
                <th className="px-4 py-3 text-right font-medium">{t("Actions", "Aksi")}</th>
              </tr>
            </thead>
            <tbody>
              {entries.map((e) => {
                const cover = e.data[thumbField?.key ?? ""];
                const coverId = Array.isArray(cover) ? cover[0] : cover;
                return (
                <tr key={e.id} className="border-b border-border last:border-0">
                  {thumbField && (
                    <td className="px-4 py-2">
                      {coverId ? (
                        // eslint-disable-next-line @next/next/no-img-element
                        <img
                          src={`/api/media/${String(coverId)}?size=low`}
                          alt=""
                          className="size-10 rounded-lg border border-base-300 object-cover"
                        />
                      ) : (
                        <div className="grid size-10 place-items-center rounded-lg border border-base-300 bg-base-200 text-faint">
                          <ImageOff className="size-4" strokeWidth={1.5} />
                        </div>
                      )}
                    </td>
                  )}
                  {cols.map((c) => (
                    <td key={c.id} className="max-w-56 truncate px-4 py-3">
                      <CellValue field={c} value={e.data[c.key]} />
                    </td>
                  ))}
                  <td className="px-4 py-3">
                    <StatusBadge status={e.status} />
                  </td>
                  <td className="px-4 py-3">
                    <div className="flex justify-end gap-1.5">
                      {canUpdate && (
                        <Link href={`/content-types/${ct.slug}/entries/${e.id}`}>
                          <Button variant="ghost">{t("Edit", "Edit")}</Button>
                        </Link>
                      )}
                      {canPublish &&
                        (e.status === "published" ? (
                          <Button variant="ghost" onClick={() => setStatus(e.id, "draft")}>
                            {t("Set to draft", "Jadikan draf")}
                          </Button>
                        ) : (
                          <Button variant="ghost" onClick={() => setStatus(e.id, "published")}>
                            {t("Publish", "Terbitkan")}
                          </Button>
                        ))}
                      {canDelete && (
                        <Button variant="danger" onClick={() => remove(e.id)}>
                          {t("Delete", "Hapus")}
                        </Button>
                      )}
                    </div>
                  </td>
                </tr>
                );
              })}
            </tbody>
          </table>
        </div>
      )}
    </div>
  );
}
