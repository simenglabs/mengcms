"use client";

import { useState } from "react";
import { api } from "@/lib/api";
import { useT } from "@/lib/i18n";
import type { ActionPerm, ContentType, Role, Rules } from "@/lib/types";
import { Button } from "./ui";

const ACTIONS = [
  { key: "create", en: "Create", id: "Buat" },
  { key: "read", en: "Read", id: "Lihat" },
  { key: "update", en: "Update", id: "Ubah" },
  { key: "publish", en: "Change status", id: "Ubah status" },
  { key: "delete", en: "Delete", id: "Hapus" },
] as const;

function emptyPerm(): ActionPerm {
  return { create: false, read: false, update: false, delete: false, publish: false };
}

// Prune content-types with no permission at all so stored rules stay tidy.
function clean(rules: Rules): Rules {
  const out: Rules = {};
  for (const [slug, p] of Object.entries(rules)) {
    const active =
      p.create ||
      p.read ||
      p.update ||
      p.delete ||
      p.publish ||
      p.field_permissions ||
      p.row_filter;
    if (active) out[slug] = p;
  }
  return out;
}

export function RoleEditor({
  role,
  contentTypes,
  onSaved,
}: {
  role: Role;
  contentTypes: ContentType[];
  onSaved: () => void;
}) {
  const t = useT();
  const [rules, setRules] = useState<Rules>(() => structuredClone(role.rules ?? {}));
  const [busy, setBusy] = useState(false);
  const [msg, setMsg] = useState("");

  const isAdmin = role.name === "admin";

  function perm(slug: string): ActionPerm {
    return rules[slug] ?? emptyPerm();
  }
  function update(slug: string, fn: (p: ActionPerm) => ActionPerm) {
    setRules((prev) => ({ ...prev, [slug]: fn(prev[slug] ?? emptyPerm()) }));
  }

  function setAction(slug: string, action: (typeof ACTIONS)[number]["key"], val: boolean) {
    update(slug, (p) => ({ ...p, [action]: val }));
  }
  function setOwnerScope(slug: string, val: boolean) {
    update(slug, (p) => ({ ...p, row_filter: val ? { created_by: "$currentUser" } : undefined }));
  }
  function setFieldPerm(slug: string, key: string, which: "read" | "update", allowed: boolean) {
    update(slug, (p) => {
      const fp = { ...(p.field_permissions ?? {}) };
      const entry = { ...(fp[key] ?? {}) };
      if (allowed) delete entry[which];
      else entry[which] = false;
      if (Object.keys(entry).length === 0) delete fp[key];
      else fp[key] = entry;
      return { ...p, field_permissions: Object.keys(fp).length ? fp : undefined };
    });
  }

  async function save() {
    setBusy(true);
    setMsg("");
    try {
      await api.updateRole(role.name, clean(rules));
      setMsg(t("Saved.", "Tersimpan."));
      onSaved();
    } catch (e) {
      setMsg(e instanceof Error ? e.message : t("Failed to save", "Gagal menyimpan"));
    } finally {
      setBusy(false);
    }
  }

  if (isAdmin) {
    return (
      <div className="rounded-xl border border-border bg-surface p-6">
        <h2 className="text-lg font-semibold">
          {t("Role", "Peran")} <span className="font-mono">{role.name}</span>
        </h2>
        <p className="mt-2 text-sm text-muted">
          {t(
            "The admin role has full access to every content-type (bypass). Nothing to configure.",
            "Peran admin punya akses penuh ke semua content-type (bypass). Tidak ada yang perlu diatur.",
          )}
        </p>
      </div>
    );
  }

  return (
    <div className="space-y-4">
      <div className="flex items-center justify-between">
        <h2 className="text-lg font-semibold">
          {t("Permissions for", "Izin peran")} <span className="font-mono">{role.name}</span>
        </h2>
        <div className="flex items-center gap-3">
          {msg && <span className="text-xs text-muted">{msg}</span>}
          <Button onClick={save} disabled={busy}>
            {busy ? t("Saving…", "Menyimpan…") : t("Save permissions", "Simpan izin")}
          </Button>
        </div>
      </div>

      {contentTypes.length === 0 && (
        <p className="text-sm text-muted">
          {t("No content-types to configure yet.", "Belum ada content-type untuk diatur.")}
        </p>
      )}

      {contentTypes.map((ct) => {
        const p = perm(ct.slug);
        return (
          <div key={ct.id} className="space-y-3 rounded-xl border border-border bg-surface p-4">
            <div className="flex items-baseline justify-between">
              <h3 className="font-medium">{ct.name}</h3>
              <span className="font-mono text-xs text-faint">/{ct.slug}</span>
            </div>

            <div className="flex flex-wrap gap-4">
              {ACTIONS.map((a) => (
                <label key={a.key} className="flex items-center gap-1.5 text-sm">
                  <input
                    type="checkbox"
                    className="checkbox checkbox-sm"
                    checked={p[a.key]}
                    onChange={(e) => setAction(ct.slug, a.key, e.target.checked)}
                  />
                  {t(a.en, a.id)}
                </label>
              ))}
            </div>

            <label className="flex items-center gap-1.5 text-sm">
              <input
                type="checkbox"
                className="checkbox checkbox-sm"
                checked={p.row_filter?.created_by === "$currentUser"}
                onChange={(e) => setOwnerScope(ct.slug, e.target.checked)}
              />
              {t("Only their own rows", "Hanya baris miliknya sendiri")}
            </label>

            {p.read && ct.fields.length > 0 && (
              <div className="rounded-lg border border-border p-3">
                <p className="mb-2 text-xs font-medium text-muted">
                  {t("Restrict per field", "Batasi per field")}
                </p>
                <div className="space-y-1.5">
                  {ct.fields.map((f) => {
                    const fp = p.field_permissions?.[f.key];
                    return (
                      <div key={f.id} className="flex items-center justify-between text-sm">
                        <span className="font-mono text-xs">{f.key}</span>
                        <div className="flex gap-4">
                          <label className="flex items-center gap-1.5 text-xs">
                            <input
                              type="checkbox"
                              className="checkbox checkbox-xs"
                              checked={fp?.read !== false}
                              onChange={(e) => setFieldPerm(ct.slug, f.key, "read", e.target.checked)}
                            />
                            {t("Visible", "Terlihat")}
                          </label>
                          <label className="flex items-center gap-1.5 text-xs">
                            <input
                              type="checkbox"
                              className="checkbox checkbox-xs"
                              checked={fp?.update !== false}
                              onChange={(e) =>
                                setFieldPerm(ct.slug, f.key, "update", e.target.checked)
                              }
                            />
                            {t("Editable", "Bisa diubah")}
                          </label>
                        </div>
                      </div>
                    );
                  })}
                </div>
              </div>
            )}
          </div>
        );
      })}
    </div>
  );
}
