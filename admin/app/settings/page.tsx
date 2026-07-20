"use client";

import { useEffect, useRef, useState } from "react";
import { api } from "@/lib/api";
import type { Branding } from "@/lib/types";
import { Button, Field, inputClass } from "@/components/ui";
import { useT } from "@/lib/i18n";

export default function SettingsPage() {
  const t = useT();
  const [b, setB] = useState<Branding>({ platformName: "", logoMediaId: "" });
  const [loading, setLoading] = useState(true);
  const [saving, setSaving] = useState(false);
  const [msg, setMsg] = useState("");
  const fileRef = useRef<HTMLInputElement>(null);

  useEffect(() => {
    api
      .getBranding()
      .then(setB)
      .catch(() => {})
      .finally(() => setLoading(false));
  }, []);

  async function save() {
    setSaving(true);
    setMsg("");
    try {
      await api.updateBranding(b);
      setMsg(t("Saved. Reload to see the change in the sidebar.", "Tersimpan. Muat ulang untuk melihat perubahan di sidebar."));
    } catch {
      setMsg(t("Could not save.", "Gagal menyimpan."));
    } finally {
      setSaving(false);
    }
  }

  async function onLogo(e: React.ChangeEvent<HTMLInputElement>) {
    const file = e.target.files?.[0];
    if (!file) return;
    setMsg("");
    try {
      const m = await api.uploadMedia(file);
      setB((p) => ({ ...p, logoMediaId: m.id }));
    } catch {
      setMsg(t("Could not upload the logo.", "Gagal mengunggah logo."));
    }
  }

  if (loading) return <p className="text-sm text-muted">{t("Loading…", "Memuat…")}</p>;
  const logoUrl = b.logoMediaId ? `/api/media/${b.logoMediaId}` : "";

  return (
    <div className="max-w-lg space-y-6">
      <div>
        <h1 className="text-2xl font-semibold tracking-tight">{t("Settings", "Pengaturan")}</h1>
        <p className="mt-1 text-sm text-muted">
          {t("Change the platform name and logo.", "Ubah nama platform dan logo.")}
        </p>
      </div>

      <div className="space-y-4 rounded-xl border border-border bg-surface p-6">
        <Field label={t("Platform name", "Nama platform")}>
          <input
            className={inputClass}
            value={b.platformName}
            onChange={(e) => setB({ ...b, platformName: e.target.value })}
            placeholder="MengCMS"
          />
        </Field>

        <Field label={t("Logo", "Logo")}>
          <div className="flex items-center gap-4">
            {logoUrl ? (
              // eslint-disable-next-line @next/next/no-img-element
              <img
                src={logoUrl}
                alt="Logo"
                className="size-12 rounded-lg border border-border object-contain"
              />
            ) : (
              <div className="grid size-12 place-items-center rounded-lg border border-dashed border-border text-xs text-faint">
                —
              </div>
            )}
            <input
              ref={fileRef}
              type="file"
              accept="image/*"
              onChange={onLogo}
              className="hidden"
            />
            <Button variant="ghost" onClick={() => fileRef.current?.click()}>
              {t("Upload logo", "Unggah logo")}
            </Button>
            {b.logoMediaId && (
              <Button variant="ghost" onClick={() => setB({ ...b, logoMediaId: "" })}>
                {t("Remove", "Hapus")}
              </Button>
            )}
          </div>
        </Field>

        {msg && <p className="text-sm text-muted">{msg}</p>}
        <Button onClick={save} disabled={saving}>
          {saving ? t("Saving…", "Menyimpan…") : t("Save", "Simpan")}
        </Button>
      </div>
    </div>
  );
}
