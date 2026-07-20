"use client";

import { useEffect, useState } from "react";
import { api, ApiError } from "@/lib/api";
import { useT } from "@/lib/i18n";
import type { ContentType, Role } from "@/lib/types";
import { RoleEditor } from "@/components/RoleEditor";
import { Button, Field, inputClass, selectClass } from "@/components/ui";

export default function RolesPage() {
  const t = useT();
  const [roles, setRoles] = useState<Role[]>([]);
  const [cts, setCts] = useState<ContentType[]>([]);
  const [selected, setSelected] = useState<string>("");
  const [error, setError] = useState("");
  const [loading, setLoading] = useState(true);

  async function load() {
    const [roleList, ctList] = await Promise.all([api.listRoles(), api.listContentTypes()]);
    // List omits fields; fetch each detail for the field-level toggles.
    const full = await Promise.all(ctList.map((c) => api.getContentType(c.slug)));
    setRoles(roleList);
    setCts(full);
    setSelected((s) => s || roleList.find((r) => r.name !== "admin")?.name || roleList[0]?.name || "");
  }
  useEffect(() => {
    load()
      .catch((e) => setError(e instanceof Error ? e.message : t("Failed to load", "Gagal memuat")))
      .finally(() => setLoading(false));
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  const current = roles.find((r) => r.name === selected) ?? null;

  if (loading) return <p className="text-sm text-muted">{t("Loading…", "Memuat…")}</p>;
  if (error) return <p className="text-sm text-danger">{error}</p>;

  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-2xl font-semibold tracking-tight">{t("Roles & access", "Peran & akses")}</h1>
        <p className="mt-1 text-sm text-muted">
          {t(
            "Control who can do what, per content-type and per field.",
            "Atur siapa boleh melakukan apa, per content-type dan per field.",
          )}
        </p>
      </div>

      <div className="grid gap-6 lg:grid-cols-[240px_1fr]">
        <div className="space-y-6">
          <RolesList roles={roles} selected={selected} onSelect={setSelected} onCreated={load} />
        </div>
        {current ? (
          <RoleEditor role={current} contentTypes={cts} onSaved={load} />
        ) : (
          <p className="text-sm text-muted">{t("Select or create a role.", "Pilih atau buat peran.")}</p>
        )}
      </div>
    </div>
  );
}

function RolesList({
  roles,
  selected,
  onSelect,
  onCreated,
}: {
  roles: Role[];
  selected: string;
  onSelect: (name: string) => void;
  onCreated: () => Promise<void>;
}) {
  const t = useT();
  const [name, setName] = useState("");
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState(false);

  async function create(e: React.FormEvent) {
    e.preventDefault();
    setErr("");
    setBusy(true);
    try {
      await api.createRole(name.trim());
      setName("");
      await onCreated();
      onSelect(name.trim());
    } catch (e) {
      setErr(
        e instanceof ApiError && e.status === 409
          ? t("Role name already exists.", "Nama peran sudah ada.")
          : t("Failed to create", "Gagal membuat"),
      );
    } finally {
      setBusy(false);
    }
  }

  return (
    <div className="rounded-xl border border-border bg-surface p-3">
      <p className="mb-2 text-xs font-medium text-muted">{t("Roles", "Peran")}</p>
      <ul className="mb-3 space-y-1">
        {roles.map((r) => (
          <li key={r.id}>
            <button
              onClick={() => onSelect(r.name)}
              className={`w-full rounded-lg px-3 py-1.5 text-left text-sm ${
                r.name === selected ? "bg-brand-soft text-brand-ink" : "hover:bg-[#f4f4f6]"
              }`}
            >
              <span className="font-mono">{r.name}</span>
              {r.name === "admin" && (
                <span className="ml-1 text-[10px] text-faint">{t("(full)", "(penuh)")}</span>
              )}
            </button>
          </li>
        ))}
      </ul>
      <form onSubmit={create} className="space-y-2">
        <input
          className={inputClass}
          placeholder={t("new role name", "nama peran baru")}
          value={name}
          onChange={(e) => setName(e.target.value)}
        />
        {err && <p className="text-xs text-danger">{err}</p>}
        <Button type="submit" variant="ghost" className="w-full" disabled={!name.trim() || busy}>
          {t("+ Create role", "+ Buat peran")}
        </Button>
      </form>
    </div>
  );
}