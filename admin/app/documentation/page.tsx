"use client";

import { useEffect, useState } from "react";
import { api } from "@/lib/api";
import type { ContentType, Field, FieldType } from "@/lib/types";
import { Button, inputClass, useFieldTypeLabel } from "@/components/ui";
import { useT } from "@/lib/i18n";

// Live tester: hit the Delivery API from the browser and show the real response
// plus a copy-paste curl. Uses the same-origin /api proxy.
function ApiTester({ slug, authed }: { slug: string; authed: boolean }) {
  const t = useT();
  const [id, setId] = useState("");
  const [token, setToken] = useState("");
  const [loading, setLoading] = useState(false);
  const [res, setRes] = useState<{ status: number; body: string } | null>(null);

  const path = `/api/${slug}${id.trim() ? `/${id.trim()}` : ""}`;
  const origin = typeof window !== "undefined" ? window.location.origin : "";
  const curl =
    `curl ${origin}${path}` +
    (authed && token.trim() ? ` \\\n  -H "Authorization: Bearer ${token.trim()}"` : "");

  async function send() {
    setLoading(true);
    setRes(null);
    try {
      const r = await fetch(path, {
        headers: authed && token.trim() ? { Authorization: `Bearer ${token.trim()}` } : {},
        cache: "no-store",
      });
      const text = await r.text();
      let body = text;
      try {
        body = JSON.stringify(JSON.parse(text), null, 2);
      } catch {}
      setRes({ status: r.status, body });
    } catch (e) {
      setRes({ status: 0, body: String(e) });
    } finally {
      setLoading(false);
    }
  }

  return (
    <div className="space-y-3 rounded-box border border-base-300 bg-base-100 p-4">
      <p className="text-sm font-semibold">{t("Try it", "Coba langsung")}</p>
      <div className="flex flex-wrap items-end gap-3">
        <label className="flex-1 text-xs text-muted">
          {t("Entry id or slug (optional)", "ID/slug entri (opsional)")}
          <input
            className={inputClass + " mt-1"}
            value={id}
            onChange={(e) => setId(e.target.value)}
            placeholder={t("blank = list all", "kosong = daftar semua")}
          />
        </label>
        {authed && (
          <label className="flex-1 text-xs text-muted">
            {t("API token", "API token")}
            <input
              className={inputClass + " mt-1 font-mono"}
              value={token}
              onChange={(e) => setToken(e.target.value)}
              placeholder="mcms_…"
            />
          </label>
        )}
        <Button onClick={send} disabled={loading}>
          {loading ? t("Sending…", "Mengirim…") : t("Send request", "Kirim")}
        </Button>
      </div>

      <div>
        <p className="mb-1 text-xs text-muted">curl</p>
        <pre className="overflow-x-auto rounded-lg bg-[#0f1720] p-3 font-mono text-xs text-[#e6edf3]">
          {curl}
        </pre>
      </div>

      {res && (
        <div>
          <p className="mb-1 text-xs text-muted">
            {t("Response", "Respons")} ·{" "}
            <span className={res.status >= 200 && res.status < 300 ? "text-success" : "text-error"}>
              {res.status || "error"}
            </span>
          </p>
          <pre className="max-h-80 overflow-auto rounded-lg bg-[#0f1720] p-3 font-mono text-xs text-[#e6edf3]">
            {res.body}
          </pre>
        </div>
      )}
    </div>
  );
}

// sampleValue produces a representative value per field type for the example.
function sampleValue(f: Field): unknown {
  switch (f.type as FieldType) {
    case "number":
      return 42;
    case "boolean":
      return true;
    case "relation":
      return ["<id-entri-terkait>"];
    case "media":
      return "<id-media>";
    case "json":
      return { key: "value" };
    case "dropdown": {
      const opts = (f.config?.options as string[]) ?? [];
      return opts[0] ?? "option";
    }
    default:
      return `sample ${f.label.toLowerCase()}`;
  }
}

function exampleEntry(ct: ContentType): string {
  const data: Record<string, unknown> = { id: "0f8c…", status: "published" };
  for (const f of ct.fields) data[f.key] = sampleValue(f);
  data.createdAt = "2026-01-01T00:00:00Z";
  data.updatedAt = "2026-01-01T00:00:00Z";
  return JSON.stringify({ data }, null, 2);
}

export default function DocumentationPage() {
  const t = useT();
  const fieldTypeLabel = useFieldTypeLabel();
  const [cts, setCts] = useState<ContentType[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");

  useEffect(() => {
    api
      .listContentTypes()
      .then((list) => Promise.all(list.map((c) => api.getContentType(c.slug))))
      .then(setCts)
      .catch((e) => setError(e instanceof Error ? e.message : t("Failed to load", "Gagal memuat")))
      .finally(() => setLoading(false));
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  if (loading) return <p className="text-sm text-muted">{t("Loading…", "Memuat…")}</p>;
  if (error) return <p className="text-sm text-danger">{error}</p>;

  return (
    <div className="max-w-3xl space-y-8">
      <div>
        <h1 className="text-2xl font-semibold tracking-tight">{t("API documentation", "Dokumentasi API")}</h1>
        <p className="mt-1 text-sm text-muted">
          {t(
            "Generated automatically from your schema. The Delivery API is read-only and serves only entries with status",
            "Dibuat otomatis dari schema Anda. Delivery API bersifat read-only dan hanya menyajikan entri berstatus",
          )}{" "}
          <span className="font-mono">published</span>.
        </p>
      </div>

      <section className="space-y-2 rounded-xl border border-border bg-surface p-5 text-sm">
        <h2 className="font-semibold">{t("Authentication", "Autentikasi")}</h2>
        <p className="text-muted">
          {t(
            "Content-types with Public access can be read without authentication. Authenticated content-types require the header:",
            "Content-type ber-akses Publik bisa dibaca tanpa autentikasi. Content-type Perlu token memerlukan header:",
          )}
        </p>
        <pre className="overflow-x-auto rounded-lg bg-[#0f1720] p-3 font-mono text-xs text-[#e6edf3]">
          Authorization: Bearer &lt;api-token&gt;
        </pre>
        <p className="text-muted">
          {t("Create a token in the", "Buat token di menu")}{" "}
          <span className="font-medium">{t("API tokens", "API Token")}</span> {t("menu.", "")}
        </p>
      </section>

      {cts.length === 0 && (
        <p className="text-sm text-faint">{t("No content-types yet.", "Belum ada content-type.")}</p>
      )}

      {cts.map((ct) => (
        <section key={ct.id} className="space-y-3">
          <div className="flex items-center gap-2">
            <h2 className="text-lg font-semibold">{ct.name}</h2>
            <span
              className={`rounded-full px-2 py-0.5 text-[11px] font-medium ${
                ct.deliveryAccess === "authenticated"
                  ? "bg-brand-soft text-brand-ink"
                  : "bg-[#f1f1f4] text-muted"
              }`}
            >
              {ct.deliveryAccess === "authenticated"
                ? t("Needs token", "Perlu token")
                : t("Public", "Publik")}
            </span>
          </div>

          <div className="space-y-1 rounded-xl border border-border bg-surface p-4 font-mono text-xs">
            <p>
              <span className="font-semibold text-brand">GET</span> /api/{ct.slug}
              <span className="ml-2 font-sans text-muted">
                — {t("list entries (page, pageSize, sort, filter[…])", "daftar entri (page, pageSize, sort, filter[…])")}
              </span>
            </p>
            <p>
              <span className="font-semibold text-brand">GET</span> /api/{ct.slug}/&#123;id&#125;
              <span className="ml-2 font-sans text-muted">
                — {t("one entry (id or slug)", "satu entri (id atau slug)")}
              </span>
            </p>
          </div>

          {ct.fields.length > 0 && (
            <table className="table table-sm rounded-box border border-base-300">
              <thead>
                <tr>
                  <th className="px-3 py-2 font-medium">{t("Field", "Field")}</th>
                  <th className="px-3 py-2 font-medium">{t("Key", "Key")}</th>
                  <th className="px-3 py-2 font-medium">{t("Type", "Tipe")}</th>
                  <th className="px-3 py-2 font-medium">{t("Required", "Wajib")}</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-border">
                {ct.fields.map((f) => (
                  <tr key={f.id}>
                    <td className="px-3 py-2">{f.label}</td>
                    <td className="px-3 py-2 font-mono text-xs text-muted">{f.key}</td>
                    <td className="px-3 py-2">{fieldTypeLabel(f.type as FieldType)}</td>
                    <td className="px-3 py-2">{f.validation?.required ? t("Yes", "Ya") : "—"}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          )}

          <div>
            <p className="mb-1 text-xs font-medium text-muted">{t("Example response", "Contoh respons")}</p>
            <pre className="overflow-x-auto rounded-lg bg-[#0f1720] p-3 font-mono text-xs text-[#e6edf3]">
              {exampleEntry(ct)}
            </pre>
          </div>

          <ApiTester slug={ct.slug} authed={ct.deliveryAccess === "authenticated"} />
        </section>
      ))}
    </div>
  );
}
