"use client";

import { useEffect, useState } from "react";
import { FileText, Trash2 } from "lucide-react";
import { api } from "@/lib/api";
import { useT } from "@/lib/i18n";
import { useDialog } from "@/lib/dialog";
import type { Media } from "@/lib/types";
import { Dropzone } from "@/components/Dropzone";

export default function MediaPage() {
  const t = useT();
  const dialog = useDialog();
  const [items, setItems] = useState<Media[]>([]);
  const [loading, setLoading] = useState(true);
  const [busy, setBusy] = useState(false);
  const [msg, setMsg] = useState("");

  function load() {
    api
      .listMedia()
      .then(setItems)
      .catch(() => {})
      .finally(() => setLoading(false));
  }
  useEffect(load, []);

  async function uploadMany(files: File[]) {
    setMsg("");
    setBusy(true);
    try {
      for (const f of files) await api.uploadMedia(f);
      load();
    } catch (e) {
      setMsg(e instanceof Error ? e.message : t("Upload failed", "Gagal mengunggah"));
    } finally {
      setBusy(false);
    }
  }

  async function remove(m: Media) {
    const ok = await dialog.confirm(
      t(`Delete "${m.filename}"? This can't be undone.`, `Hapus "${m.filename}"? Tidak bisa dibatalkan.`),
      { danger: true, confirmText: t("Delete", "Hapus") },
    );
    if (!ok) return;
    await api.deleteMedia(m.id);
    load();
  }

  return (
    <div className="space-y-6">
      <div>
        <h1 className="display text-3xl">
          {t("Media", "Media")} <span className="accent">{t("library", "pustaka")}</span>
        </h1>
        <p className="mt-1 text-sm text-muted">
          {t("Images and files you can reuse across content.", "Gambar dan berkas yang bisa dipakai ulang di konten.")}
        </p>
      </div>

      <Dropzone onFiles={uploadMany} multiple accept="image/*,application/pdf" busy={busy} />

      {msg && <p className="text-sm text-error">{msg}</p>}

      {loading ? (
        <p className="text-sm text-muted">{t("Loading…", "Memuat…")}</p>
      ) : items.length === 0 ? (
        <p className="rounded-box border border-dashed border-base-300 p-10 text-center text-sm text-muted">
          {t("No media yet. Upload your first file.", "Belum ada media. Unggah berkas pertama.")}
        </p>
      ) : (
        <div className="grid grid-cols-2 gap-4 sm:grid-cols-3 lg:grid-cols-4">
          {items.map((m) => {
            const isImage = m.mime.startsWith("image/");
            return (
              <div key={m.id} className="overflow-hidden rounded-box border border-base-300 bg-base-100">
                <div className="h-40 overflow-hidden bg-base-200">
                  {isImage ? (
                    // eslint-disable-next-line @next/next/no-img-element
                    <img src={`/api/media/${m.id}?size=medium`} alt={m.filename} className="h-40 w-full object-cover" />
                  ) : (
                    <div className="grid h-40 place-items-center">
                      <FileText className="size-8 text-faint" strokeWidth={1.5} />
                    </div>
                  )}
                </div>
                <div className="space-y-2 p-3">
                  <p className="truncate text-sm font-medium" title={m.filename}>
                    {m.filename}
                  </p>
                  <div className="flex items-center justify-between gap-2">
                    <button
                      type="button"
                      onClick={() => navigator.clipboard?.writeText(`/api/media/${m.id}`)}
                      className="text-xs text-brand hover:underline"
                    >
                      {t("Copy URL", "Salin URL")}
                    </button>
                    <button
                      type="button"
                      onClick={() => remove(m)}
                      className="text-error hover:opacity-70"
                      title={t("Delete", "Hapus")}
                    >
                      <Trash2 className="size-4" strokeWidth={2} />
                    </button>
                  </div>
                </div>
              </div>
            );
          })}
        </div>
      )}
    </div>
  );
}
