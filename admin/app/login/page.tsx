"use client";

import { useRouter } from "next/navigation";
import { useEffect, useState } from "react";
import { api, setToken } from "@/lib/api";
import { Button, Field, inputClass } from "@/components/ui";
import { Brand, useBranding } from "@/components/Brand";
import { useT } from "@/lib/i18n";
import { useMe } from "@/lib/me";

export default function LoginPage() {
  const router = useRouter();
  const t = useT();
  const { refresh } = useMe();
  const branding = useBranding();
  const platformName = branding?.platformName?.trim() || "MengCMS";
  const [setup, setSetup] = useState<boolean | null>(null); // null = still checking
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [confirm, setConfirm] = useState("");
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);

  useEffect(() => {
    api
      .setupStatus()
      .then((s) => setSetup(s.needsSetup))
      .catch(() => setSetup(false)); // fall back to login if the check fails
  }, []);

  async function submit(e: React.FormEvent) {
    e.preventDefault();
    setError("");
    if (setup && password !== confirm) {
      setError(t("Passwords do not match.", "Konfirmasi kata sandi tidak cocok."));
      return;
    }
    setBusy(true);
    try {
      const { token } = setup
        ? await api.register(email, password)
        : await api.login(email, password);
      setToken(token);
      refresh(); // re-fetch session so the admin menu shows without a manual refresh
      router.push("/content-types");
    } catch {
      setError(
        setup
          ? t("Could not create the account.", "Gagal membuat akun.")
          : t("Wrong email or password.", "Email atau kata sandi salah."),
      );
    } finally {
      setBusy(false);
    }
  }

  if (setup === null) return null; // avoid flashing login before we know the mode

  const canSubmit =
    !busy && email && password && (!setup || confirm);

  return (
    <div className="mx-auto mt-20 max-w-sm">
      <div className="mb-8 flex flex-col items-center gap-4 text-center">
        <Brand size={40} wordmark={false} />
        <div>
          <h1 className="display text-3xl">
            {setup ? t("Create account for ", "Buat akun ") : t("Sign in to ", "Masuk ke ")}
            <span className="accent">{platformName}</span>
          </h1>
          <p className="mt-1 text-sm text-muted">
            {setup
              ? t("The first account becomes the super admin.", "Akun pertama menjadi super admin.")
              : t("Enter your credentials to access the admin panel.", "Masukkan kredensial Anda untuk mengakses panel admin.")}
          </p>
        </div>
      </div>
      <form onSubmit={submit} className="space-y-4 rounded-xl border border-border bg-surface p-6">
        <Field label={t("Email", "Email")}>
          <input
            type="email"
            className={inputClass}
            value={email}
            onChange={(e) => setEmail(e.target.value)}
            autoFocus
          />
        </Field>
        <Field label={t("Password", "Kata sandi")}>
          <input
            type="password"
            className={inputClass}
            value={password}
            onChange={(e) => setPassword(e.target.value)}
          />
        </Field>
        {setup && (
          <Field label={t("Confirm password", "Konfirmasi kata sandi")}>
            <input
              type="password"
              className={inputClass}
              value={confirm}
              onChange={(e) => setConfirm(e.target.value)}
            />
          </Field>
        )}
        {error && <p className="text-sm text-danger">{error}</p>}
        <Button type="submit" className="w-full" disabled={!canSubmit}>
          {busy
            ? setup
              ? t("Creating…", "Membuat…")
              : t("Signing in…", "Masuk…")
            : setup
              ? t("Create super admin", "Buat super admin")
              : t("Sign in", "Masuk")}
        </Button>
      </form>
    </div>
  );
}
