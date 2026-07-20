"use client";

import Link from "next/link";
import { usePathname, useRouter } from "next/navigation";
import { useEffect, useState } from "react";
import { api, clearToken } from "@/lib/api";
import { useMe } from "@/lib/me";
import { useT, useLocale } from "@/lib/i18n";
import { useTheme } from "@/lib/theme";
import type { ContentType } from "@/lib/types";
import { BookOpen, Image as ImageIcon, KeyRound, LayoutGrid, Moon, Settings, Shield, Sun, Users } from "lucide-react";
import { CtIcon } from "./icons";
import { Brand } from "./Brand";

export function AppShell({ children }: { children: React.ReactNode }) {
  const pathname = usePathname();
  const router = useRouter();
  const { me } = useMe();
  const t = useT();
  const { locale, setLocale } = useLocale();
  const { theme, toggle } = useTheme();
  const [cts, setCts] = useState<ContentType[]>([]);

  useEffect(() => {
    if (pathname === "/login") return;
    const load = () => api.listContentTypes().then(setCts).catch(() => {});
    load();
    // Refresh when a content-type is created/removed elsewhere.
    window.addEventListener("mengcms:ct-changed", load);
    return () => window.removeEventListener("mengcms:ct-changed", load);
  }, [pathname]);

  if (pathname === "/login") {
    return <main className="mx-auto w-full max-w-6xl flex-1 px-6 py-8">{children}</main>;
  }

  function logout() {
    clearToken();
    router.push("/login");
  }

  const active = (on: boolean) => (on ? "menu-active" : "");

  return (
    <div className="flex min-h-screen bg-base-200">
      <aside className="sticky top-0 hidden h-screen w-64 shrink-0 flex-col overflow-y-auto border-r border-base-300 bg-base-100 px-3 py-5 md:flex">
        <Link href="/content-types" className="mb-6 px-3">
          <Brand />
        </Link>

        <ul className="menu w-full gap-0.5 px-0">
          <li className="menu-title">{t("Content", "Konten")}</li>
          {cts.length === 0 && (
            <li className="px-3 py-1 text-xs text-faint">{t("None yet.", "Belum ada.")}</li>
          )}
          {cts.map((ct) => (
            <li key={ct.id}>
              <Link
                href={`/content-types/${ct.slug}/entries`}
                className={active(pathname.startsWith(`/content-types/${ct.slug}`))}
              >
                <CtIcon name={ct.icon} className="size-4 shrink-0" />
                <span className="truncate">{ct.name}</span>
              </Link>
            </li>
          ))}
          
        </ul>

        <ul className="menu w-full gap-0.5 px-0">
          <li className="menu-title">Media</li>
          <li>
            <Link href="/media" className={active(pathname.startsWith("/media"))}>
              <ImageIcon className="size-4 shrink-0" strokeWidth={2} />
              {t("Media Directory", "Direktori Media")}
            </Link>
          </li>
        </ul>

        <ul className="menu w-full gap-0.5 px-0">
          <li className="menu-title">API</li>
          <li>
            <Link href="/documentation" className={active(pathname.startsWith("/documentation"))}>
              <BookOpen className="size-4 shrink-0" strokeWidth={2} />
              {t("Documentation", "Dokumentasi")}
            </Link>
          </li>
        </ul>

        {me?.isAdmin && (
          <ul className="menu w-full gap-0.5 px-0">
            <li className="menu-title">{t("Admin", "Admin")}</li>
            <li>
              <Link href="/content-types" className={active(pathname === "/content-types")}>
                <LayoutGrid className="size-4 shrink-0" strokeWidth={2} />
                {t("Manage content-types", "Kelola content-type")}
              </Link>
            </li>
            <li>
              <Link href="/users" className={active(pathname.startsWith("/users"))}>
                <Users className="size-4 shrink-0" strokeWidth={2} />
                {t("Users", "Pengguna")}
              </Link>
            </li>
            <li>
              <Link href="/roles" className={active(pathname.startsWith("/roles"))}>
                <Shield className="size-4 shrink-0" strokeWidth={2} />
                {t("Roles & access", "Peran & akses")}
              </Link>
            </li>
            <li>
              <Link href="/tokens" className={active(pathname.startsWith("/tokens"))}>
                <KeyRound className="size-4 shrink-0" strokeWidth={2} />
                {t("API tokens", "API Token")}
              </Link>
            </li>
            <li>
              <Link href="/settings" className={active(pathname.startsWith("/settings"))}>
                <Settings className="size-4 shrink-0" strokeWidth={2} />
                {t("Settings", "Pengaturan")}
              </Link>
            </li>
          </ul>
        )}

        <div className="mt-auto flex flex-col gap-2 pt-4">
          <div className="flex items-center gap-2 px-1">
            <button
              onClick={toggle}
              className="btn btn-ghost btn-sm flex-1 justify-start gap-2"
              title={t("Toggle theme", "Ganti tema")}
            >
              {theme === "dark" ? (
                <Moon className="size-4 shrink-0" strokeWidth={2} />
              ) : (
                <Sun className="size-4 shrink-0" strokeWidth={2} />
              )}
              {theme === "dark" ? t("Dark", "Gelap") : t("Light", "Terang")}
            </button>
            <div className="join">
              <button
                onClick={() => setLocale("en")}
                className={`btn btn-xs join-item ${locale === "en" ? "btn-primary" : "btn-ghost"}`}
              >
                EN
              </button>
              <button
                onClick={() => setLocale("id")}
                className={`btn btn-xs join-item ${locale === "id" ? "btn-primary" : "btn-ghost"}`}
              >
                ID
              </button>
            </div>
          </div>
          <button onClick={logout} className="btn btn-ghost btn-sm justify-start font-normal">
            {t("Sign out", "Keluar")}
            {me?.role ? ` · ${me.role}` : ""}
          </button>
        </div>
      </aside>

      <div className="flex min-w-0 flex-1 flex-col">
        <header className="navbar min-h-0 border-b border-base-300 bg-base-100 px-5 py-3 md:hidden">
          <Link href="/content-types" className="flex-1">
            <Brand />
          </Link>
          <button onClick={logout} className="btn btn-ghost btn-sm">
            {t("Sign out", "Keluar")}
          </button>
        </header>
        <main className="mx-auto w-full flex-1 px-2 py-8 md:px-10">{children}</main>
      </div>
    </div>
  );
}
