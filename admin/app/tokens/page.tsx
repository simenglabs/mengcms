"use client";

import { useEffect, useState } from "react";
import { api } from "@/lib/api";
import type { ApiToken } from "@/lib/types";
import { Button, Field, inputClass } from "@/components/ui";
import { useT } from "@/lib/i18n";
import { useDialog } from "@/lib/dialog";

export default function TokensPage() {
  const t = useT();
  const dialog = useDialog();
  const [tokens, setTokens] = useState<ApiToken[]>([]);
  const [name, setName] = useState("");
  const [fresh, setFresh] = useState(""); // plaintext, shown once
  const [busy, setBusy] = useState(false);
  const [loading, setLoading] = useState(true);

  function load() {
    api
      .listTokens()
      .then(setTokens)
      .catch(() => {})
      .finally(() => setLoading(false));
  }
  useEffect(load, []);

  async function create() {
    if (!name.trim()) return;
    setBusy(true);
    try {
      const r = await api.createToken(name.trim());
      setFresh(r.token);
      setName("");
      load();
    } finally {
      setBusy(false);
    }
  }

  async function revoke(id: string) {
    const ok = await dialog.confirm(
      t("Revoke this token? Apps using it will stop working.", "Cabut token ini? Aplikasi yang memakainya akan berhenti bekerja."),
      { danger: true, confirmText: t("Revoke", "Cabut") },
    );
    if (!ok) return;
    await api.revokeToken(id);
    load();
  }

  return (
    <div className="max-w-2xl space-y-6">
      <div>
        <h1 className="text-2xl font-semibold tracking-tight">{t("API tokens", "API Token")}</h1>
        <p className="mt-1 text-sm text-muted">
          {t(
            "Tokens read content-types with authenticated access on the Delivery API. Send them as the header",
            "Token untuk membaca content-type ber-akses authenticated di Delivery API. Kirim sebagai header",
          )}{" "}
          <span className="font-mono">Authorization: Bearer &lt;token&gt;</span>.
        </p>
      </div>

      {fresh && (
        <div className="space-y-2 rounded-xl border border-brand bg-brand-soft/40 p-4">
          <p className="text-sm font-medium">
            {t("New token — copy it now, it won't be shown again:", "Token baru — salin sekarang, tidak akan ditampilkan lagi:")}
          </p>
          <div className="flex items-center gap-2">
            <code className="flex-1 overflow-x-auto rounded-lg border border-border bg-surface px-3 py-2 font-mono text-xs">
              {fresh}
            </code>
            <Button variant="ghost" onClick={() => navigator.clipboard?.writeText(fresh)}>
              {t("Copy", "Salin")}
            </Button>
            <Button variant="ghost" onClick={() => setFresh("")}>
              {t("Close", "Tutup")}
            </Button>
          </div>
        </div>
      )}

      <div className="flex items-end gap-2 rounded-xl border border-border bg-surface p-4">
        <div className="flex-1">
          <Field label={t("Token name (to remember its use)", "Nama token (untuk mengingat penggunaannya)")}>
            <input
              className={inputClass}
              value={name}
              onChange={(e) => setName(e.target.value)}
              placeholder={t("e.g. Production website", "mis. Website produksi")}
              onKeyDown={(e) => e.key === "Enter" && create()}
            />
          </Field>
        </div>
        <Button onClick={create} disabled={busy || !name.trim()}>
          {busy ? t("Creating…", "Membuat…") : t("Create token", "Buat token")}
        </Button>
      </div>

      {loading ? (
        <p className="text-sm text-muted">{t("Loading…", "Memuat…")}</p>
      ) : tokens.length === 0 ? (
        <p className="text-sm text-faint">{t("No tokens yet.", "Belum ada token.")}</p>
      ) : (
        <ul className="divide-y divide-border rounded-xl border border-border bg-surface">
          {tokens.map((tok) => (
            <li key={tok.id} className="flex items-center gap-3 px-4 py-3 text-sm">
              <span className="flex-1">
                <span className="font-medium">{tok.name}</span>
                <span className="ml-2 text-xs text-faint">
                  {new Date(tok.createdAt).toLocaleDateString()}
                </span>
              </span>
              {tok.revokedAt ? (
                <span className="rounded-full bg-[#f1f1f4] px-2 py-0.5 text-[11px] text-muted">
                  {t("Revoked", "Dicabut")}
                </span>
              ) : (
                <Button variant="danger" onClick={() => revoke(tok.id)}>
                  {t("Revoke", "Cabut")}
                </Button>
              )}
            </li>
          ))}
        </ul>
      )}
    </div>
  );
}
