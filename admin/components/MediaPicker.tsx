"use client";

import { useEffect, useRef, useState } from "react";
import { api } from "@/lib/api";
import { useT } from "@/lib/i18n";
import type { Media } from "@/lib/types";
import { Button } from "./ui";

// MediaPicker is a modal to choose an existing upload or add a new one. Used by
// the rich-text image button; imagesOnly filters out non-image media.
export function MediaPicker({
  onSelect,
  onClose,
  imagesOnly = false,
}: {
  onSelect: (m: Media) => void;
  onClose: () => void;
  imagesOnly?: boolean;
}) {
  const t = useT();
  const [items, setItems] = useState<Media[]>([]);
  const [loading, setLoading] = useState(true);
  const [busy, setBusy] = useState(false);
  const [err, setErr] = useState("");
  const fileRef = useRef<HTMLInputElement>(null);

  useEffect(() => {
    api
      .listMedia()
      .then((list) => setItems(imagesOnly ? list.filter((m) => m.mime.startsWith("image/")) : list))
      .catch(() => {})
      .finally(() => setLoading(false));
  }, [imagesOnly]);

  async function upload(e: React.ChangeEvent<HTMLInputElement>) {
    const f = e.target.files?.[0];
    if (!f) return;
    setErr("");
    setBusy(true);
    try {
      onSelect(await api.uploadMedia(f)); // upload then immediately use it
    } catch (e) {
      setErr(e instanceof Error ? e.message : t("Upload failed", "Gagal mengunggah"));
    } finally {
      setBusy(false);
    }
  }

  return (
    <div className="modal modal-open">
      <div className="modal-box max-w-3xl">
        <div className="mb-4 flex items-center justify-between">
          <h3 className="text-base font-semibold">{t("Media library", "Pustaka media")}</h3>
          <input ref={fileRef} type="file" accept="image/*" onChange={upload} className="hidden" />
          <Button onClick={() => fileRef.current?.click()} disabled={busy}>
            {busy ? t("Uploading…", "Mengunggah…") : t("Upload new", "Unggah baru")}
          </Button>
        </div>

        {err && <p className="mb-2 text-sm text-error">{err}</p>}

        {loading ? (
          <p className="text-sm text-muted">{t("Loading…", "Memuat…")}</p>
        ) : items.length === 0 ? (
          <p className="rounded-box border border-dashed border-base-300 p-8 text-center text-sm text-muted">
            {t("No media yet — upload one above.", "Belum ada media — unggah di atas.")}
          </p>
        ) : (
          <div className="grid max-h-[55vh] grid-cols-3 gap-3 overflow-y-auto sm:grid-cols-4">
            {items.map((m) => (
              <button
                key={m.id}
                type="button"
                onClick={() => onSelect(m)}
                title={m.filename}
                className="group aspect-square overflow-hidden rounded-box border border-base-300 transition-colors hover:border-primary"
              >
                {/* eslint-disable-next-line @next/next/no-img-element */}
                <img
                  src={`/api/media/${m.id}?size=low`}
                  alt={m.filename}
                  className="size-full object-cover transition-transform group-hover:scale-105"
                />
              </button>
            ))}
          </div>
        )}

        <div className="modal-action">
          <Button variant="ghost" onClick={onClose}>
            {t("Close", "Tutup")}
          </Button>
        </div>
      </div>
      <button type="button" className="modal-backdrop" onClick={onClose} aria-label="Close" />
    </div>
  );
}
