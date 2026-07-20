"use client";

import { useRouter } from "next/navigation";
import { useState } from "react";
import { Controller, useForm } from "react-hook-form";
import { api, ApiError } from "@/lib/api";
import { useT } from "@/lib/i18n";
import type { ContentType, Entry, Field as FieldDef, Status } from "@/lib/types";
import { FieldInput } from "./fields/registry";
import { Button, Field, inputClass } from "./ui";
import { buildRows, spanClass } from "@/lib/layout";

function defaultFor(f: FieldDef, data: Record<string, unknown>, relations: Record<string, string[]>) {
  if (f.type === "relation") return relations[f.key] ?? [];
  if (f.type === "boolean") return data[f.key] ?? false;
  return data[f.key] ?? undefined;
}

export function EntryForm({ ct, entry }: { ct: ContentType; entry?: Entry }) {
  const router = useRouter();
  const t = useT();
  const [status, setStatus] = useState<Status>(entry?.status ?? "draft");
  const [formError, setFormError] = useState("");

  const data = entry?.data ?? {};
  const relations = entry?.relations ?? {};
  const { control, handleSubmit, setError, formState } = useForm({
    defaultValues: ct.fields.reduce<Record<string, unknown>>((acc, f) => {
      acc[f.key] = defaultFor(f, data, relations);
      return acc;
    }, {}),
  });

  async function onSubmit(values: Record<string, unknown>) {
    setFormError("");
    try {
      const payload = { ...values, status };
      if (entry) await api.updateEntry(ct.slug, entry.id, payload);
      else await api.createEntry(ct.slug, payload);
      router.push(`/content-types/${ct.slug}/entries`);
      router.refresh();
    } catch (e) {
      if (e instanceof ApiError && e.fieldErrors.length) {
        for (const fe of e.fieldErrors) setError(fe.field, { message: fe.message });
      } else {
        setFormError(e instanceof Error ? e.message : t("Failed to save", "Gagal menyimpan"));
      }
    }
  }

  return (
    <form onSubmit={handleSubmit(onSubmit)} className="space-y-5">
      {ct.fields.length === 0 && (
        <p className="text-sm text-muted">
          {t(
            "This content-type has no fields yet. Add some in the Structure tab first.",
            "Content-type ini belum punya field. Tambahkan dulu di tab Struktur.",
          )}
        </p>
      )}

      <div className="flex justify-between gap-3 pb-4">
        <div className=""></div>
        <div className="flex items-center justify-end gap-3  pt-4">
        <label className="text-xs font-medium text-muted">{t("Status", "Status")}</label>
        <select
          value={status}
          onChange={(e) => setStatus(e.target.value as Status)}
          className={inputClass + " w-auto"}
        >
          <option value="draft">{t("Draft", "Draf")}</option>
          <option value="published">{t("Published", "Terbit")}</option>
        </select>
        <Button type="submit" disabled={formState.isSubmitting}>
          {formState.isSubmitting ? t("Saving…", "Menyimpan…") : t("Save", "Simpan")}
        </Button>
      </div>
      </div>

      <div className="grid grid-cols-6 gap-x-4 gap-y-5">
        {buildRows(ct.fields).flatMap((row) =>
          row.map((f) => (
            <div key={f.id} className={spanClass(row.length)}>
              <Field label={f.label + (f.validation?.required ? " *" : "")}>
                <Controller
                  name={f.key}
                  control={control}
                  rules={f.validation?.required ? { required: t("Required", "Wajib diisi") } : {}}
                  render={({ field: rhf, fieldState }) => (
                    <FieldInput
                      field={f}
                      value={rhf.value}
                      onChange={rhf.onChange}
                      error={fieldState.error?.message}
                    />
                  )}
                />
              </Field>
            </div>
          )),
        )}
      </div>

      {formError && <p className="text-sm text-danger">{formError}</p>}

      
    </form>
  );
}
