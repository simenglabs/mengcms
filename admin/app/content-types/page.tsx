"use client";

import Link from "next/link";
import { useEffect, useState } from "react";
import { api, ApiError } from "@/lib/api";
import { useMe } from "@/lib/me";
import { useT } from "@/lib/i18n";
import type { ContentType } from "@/lib/types";
import { CtIcon, CT_ICON_NAMES } from "@/components/icons";
import { Button, Field, inputClass } from "@/components/ui";

function slugify(name: string) {
  return name
    .toLowerCase()
    .trim()
    .replace(/[^a-z0-9]+/g, "-")
    .replace(/^-+|-+$/g, "");
}

export default function ContentTypesPage() {
  const { me } = useMe();
  const t = useT();
  const isAdmin = me?.isAdmin ?? false;
  const [items, setItems] = useState<ContentType[]>([]);
  const [loading, setLoading] = useState(true);
  const [name, setName] = useState("");
  const [icon, setIcon] = useState(CT_ICON_NAMES[0]);
  const [error, setError] = useState("");
  const [creating, setCreating] = useState(false);

  async function load() {
    try {
      setItems(await api.listContentTypes());
    } catch (e) {
      setError(e instanceof Error ? e.message : t("Failed to load", "Gagal memuat"));
    } finally {
      setLoading(false);
    }
  }
  useEffect(() => {
    load();
  }, []);

  async function create(e: React.FormEvent) {
    e.preventDefault();
    setError("");
    setCreating(true);
    try {
      await api.createContentType({ name: name.trim(), slug: slugify(name), icon });
      setName("");
      setIcon(CT_ICON_NAMES[0]);
      await load();
      window.dispatchEvent(new Event("mengcms:ct-changed")); // update sidebar
    } catch (err) {
      if (err instanceof ApiError && err.fieldErrors.length) {
        setError(err.fieldErrors.map((f) => `${f.field}: ${f.message}`).join(", "));
      } else if (err instanceof ApiError && err.status === 409) {
        setError(t("That slug is taken. Pick another name.", "Slug sudah dipakai. Pilih nama lain."));
      } else {
        setError(err instanceof Error ? err.message : t("Failed to create", "Gagal membuat"));
      }
    } finally {
      setCreating(false);
    }
  }

  return (
    <div className="space-y-8">
      <div>
        <h1 className="display text-4xl">
          Content-<span className="accent">type</span>
        </h1>
        <p className="mt-2 max-w-md text-sm text-muted">
          {isAdmin
            ? t(
                "Define the kinds of content that can be filled in. Each kind has its own fields.",
                "Tentukan jenis konten yang bisa diisi. Tiap jenis punya field-nya sendiri.",
              )
            : t("Content types you can access.", "Jenis konten yang bisa kamu akses.")}
        </p>
      </div>

      {isAdmin && (
        <form onSubmit={create} className="space-y-3 rounded-2xl border border-border bg-surface p-5">
          <div className="flex items-end gap-3">
            <div className="flex-1">
              <Field label={t("New content-type name", "Nama content-type baru")}>
                <input
                  className={inputClass}
                  placeholder={t("e.g. Product, Article, Page", "mis. Produk, Artikel, Halaman")}
                  value={name}
                  onChange={(e) => setName(e.target.value)}
                />
              </Field>
              {name && (
                <p className="mt-1 font-mono text-xs text-faint">slug: {slugify(name) || "—"}</p>
              )}
            </div>
            <Button type="submit" disabled={!name.trim() || creating}>
              {creating ? t("Creating…", "Membuat…") : t("Create", "Buat")}
            </Button>
          </div>
          <div>
            <span className="mb-1.5 block text-xs font-medium text-muted">{t("Icon", "Ikon")}</span>
            <div className="flex flex-wrap gap-1.5">
              {CT_ICON_NAMES.map((ic) => (
                <button
                  key={ic}
                  type="button"
                  onClick={() => setIcon(ic)}
                  aria-label={ic}
                  className={`grid size-9 place-items-center rounded-lg border transition-colors ${
                    icon === ic
                      ? "border-brand bg-brand-soft text-brand-ink"
                      : "border-border text-muted hover:border-faint"
                  }`}
                >
                  <CtIcon name={ic} className="size-4" />
                </button>
              ))}
            </div>
          </div>
        </form>
      )}

      {error && <p className="text-sm text-danger">{error}</p>}

      {loading ? (
        <p className="text-sm text-muted">{t("Loading…", "Memuat…")}</p>
      ) : items.length === 0 ? (
        <p className="rounded-2xl border border-dashed border-border p-10 text-center text-sm text-muted">
          {isAdmin
            ? t("No content-types yet. Create the first one above.", "Belum ada content-type. Buat yang pertama di atas.")
            : t("No content access yet.", "Belum ada akses konten.")}
        </p>
      ) : (
        <ul className="grid gap-3 sm:grid-cols-2">
          {items.map((ct) => (
            <li
              key={ct.id}
              className="group rounded-2xl border border-border bg-surface p-5 transition-all hover:border-brand hover:shadow-sm"
            >
              <div className="flex items-center gap-3">
                <span className="grid size-11 shrink-0 place-items-center rounded-xl bg-brand-soft text-brand-ink">
                  <CtIcon name={ct.icon} className="size-5" />
                </span>
                <div className="min-w-0">
                  <h2 className="truncate font-semibold">{ct.name}</h2>
                  <span className="font-mono text-xs text-faint">/{ct.slug}</span>
                </div>
              </div>
              <div className="mt-4 flex gap-2">
                {isAdmin && (
                  <Link href={`/content-types/${ct.slug}`} className="flex-1">
                    <Button variant="ghost" className="w-full">
                      {t("Structure", "Struktur")}
                    </Button>
                  </Link>
                )}
                <Link href={`/content-types/${ct.slug}/entries`} className="flex-1">
                  <Button variant="ghost" className="w-full">
                    {t("Entries", "Entri")}
                  </Button>
                </Link>
              </div>
            </li>
          ))}
        </ul>
      )}
    </div>
  );
}
