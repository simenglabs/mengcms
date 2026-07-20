"use client";

import { useEffect, useState } from "react";
import { Trash2 } from "lucide-react";
import { api, ApiError } from "@/lib/api";
import { useT } from "@/lib/i18n";
import { useDialog } from "@/lib/dialog";
import type { AdminUser, Role } from "@/lib/types";
import { Button, Field, inputClass, selectClass } from "@/components/ui";

export default function UsersPage() {
  const t = useT();
  const dialog = useDialog();
  const [users, setUsers] = useState<AdminUser[]>([]);
  const [roles, setRoles] = useState<Role[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");

  async function load() {
    const [u, r] = await Promise.all([api.listUsers(), api.listRoles()]);
    setUsers(u);
    setRoles(r);
  }
  useEffect(() => {
    load()
      .catch((e) => setError(e instanceof Error ? e.message : t("Failed to load", "Gagal memuat")))
      .finally(() => setLoading(false));
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  async function changeRole(id: string, role: string) {
    await api.updateUser(id, { role });
    load();
  }
  async function resetPassword(u: AdminUser) {
    const p = await dialog.prompt(t(`New password for ${u.email}`, `Kata sandi baru untuk ${u.email}`), {
      password: true,
      placeholder: "••••••••",
      confirmText: t("Update", "Perbarui"),
    });
    if (p) {
      await api.updateUser(u.id, { password: p });
      await dialog.alert(t("Password updated.", "Kata sandi diperbarui."));
    }
  }
  async function remove(u: AdminUser) {
    const ok = await dialog.confirm(t(`Delete user ${u.email}?`, `Hapus pengguna ${u.email}?`), {
      danger: true,
      confirmText: t("Delete", "Hapus"),
    });
    if (!ok) return;
    await api.deleteUser(u.id);
    load();
  }

  if (error) return <p className="text-sm text-danger">{error}</p>;

  return (
    <div className="space-y-6">
      <div>
        <h1 className="display text-3xl">
          {t("User", "Pengguna")} <span className="accent">{t("management", "manajemen")}</span>
        </h1>
        <p className="mt-1 text-sm text-muted">
          {t("Create users and assign their roles.", "Buat pengguna dan tetapkan perannya.")}
        </p>
      </div>

      <AddUserForm roles={roles} onCreated={load} />

      {loading ? (
        <p className="text-sm text-muted">{t("Loading…", "Memuat…")}</p>
      ) : users.length === 0 ? (
        <p className="rounded-box border border-dashed border-base-300 p-8 text-center text-sm text-muted">
          {t("No users yet.", "Belum ada pengguna.")}
        </p>
      ) : (
        <div className="overflow-x-auto rounded-2xl border border-base-300 bg-base-100">
          <table className="table table-sm">
            <thead>
              <tr className="text-left text-xs text-muted">
                <th className="px-4 py-3 font-medium">{t("Email", "Email")}</th>
                <th className="px-4 py-3 font-medium">{t("Role", "Peran")}</th>
                <th className="px-4 py-3 text-right font-medium">{t("Actions", "Aksi")}</th>
              </tr>
            </thead>
            <tbody>
              {users.map((u) => (
                <tr key={u.id} className="border-t border-base-300">
                  <td className="px-4 py-3">{u.email}</td>
                  <td className="px-4 py-3">
                    <select
                      className={selectClass + " select-sm w-40"}
                      value={u.role}
                      onChange={(e) => changeRole(u.id, e.target.value)}
                    >
                      {!roles.some((r) => r.name === u.role) && <option value={u.role}>{u.role || "—"}</option>}
                      {roles.map((r) => (
                        <option key={r.id} value={r.name}>
                          {r.name}
                        </option>
                      ))}
                    </select>
                  </td>
                  <td className="px-4 py-3">
                    <div className="flex justify-end gap-1.5">
                      <Button variant="ghost" onClick={() => resetPassword(u)}>
                        {t("Reset password", "Reset sandi")}
                      </Button>
                      <Button variant="danger" onClick={() => remove(u)}>
                        <Trash2 className="size-4" strokeWidth={2} />
                      </Button>
                    </div>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </div>
  );
}

function AddUserForm({ roles, onCreated }: { roles: Role[]; onCreated: () => void }) {
  const t = useT();
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [role, setRole] = useState("");
  const [msg, setMsg] = useState("");
  const [busy, setBusy] = useState(false);

  async function submit(e: React.FormEvent) {
    e.preventDefault();
    setMsg("");
    setBusy(true);
    try {
      await api.createUser(email.trim(), password, role);
      setEmail("");
      setPassword("");
      setRole("");
      onCreated();
      setMsg(t("User created.", "Pengguna dibuat."));
    } catch (e) {
      setMsg(
        e instanceof ApiError && e.status === 409
          ? t("Email already in use.", "Email sudah terpakai.")
          : t("Failed to create user.", "Gagal membuat pengguna."),
      );
    } finally {
      setBusy(false);
    }
  }

  return (
    <form
      onSubmit={submit}
      className="grid items-end gap-3 rounded-2xl border border-base-300 bg-base-100 p-4 sm:grid-cols-[1fr_1fr_1fr_auto]"
    >
      <Field label={t("Email", "Email")}>
        <input type="email" className={inputClass} value={email} onChange={(e) => setEmail(e.target.value)} />
      </Field>
      <Field label={t("Password", "Kata sandi")}>
        <input
          type="password"
          className={inputClass}
          value={password}
          onChange={(e) => setPassword(e.target.value)}
        />
      </Field>
      <Field label={t("Role", "Peran")}>
        <select className={selectClass} value={role} onChange={(e) => setRole(e.target.value)}>
          <option value="">{t("— choose —", "— pilih —")}</option>
          {roles.map((r) => (
            <option key={r.id} value={r.name}>
              {r.name}
            </option>
          ))}
        </select>
      </Field>
      <Button type="submit" disabled={busy || !email.trim() || !password || !role}>
        {t("Add user", "Tambah")}
      </Button>
      {msg && <p className="text-xs text-muted sm:col-span-4">{msg}</p>}
    </form>
  );
}
