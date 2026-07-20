"use client";

import type { FC } from "react";
import { useEffect, useState } from "react";
import dynamic from "next/dynamic";
import { api } from "@/lib/api";
import { useT } from "@/lib/i18n";
import type { Field, FieldType } from "@/lib/types";
import { inputClass, selectClass, textareaClass } from "../ui";
import { MediaPicker } from "../MediaPicker";
import { Dropzone } from "../Dropzone";

// Quill touches `window`, so load it client-only (no SSR).
const RichTextEditor = dynamic(() => import("./QuillEditor"), {
  ssr: false,
  loading: () => <p className="text-xs text-muted">…</p>,
});

// Uniform interface for every field editor (doc 4.2): field + value + onChange.
export interface FieldInputProps {
  field: Field;
  value: unknown;
  onChange: (v: unknown) => void;
  error?: string;
}

function ErrText({ error }: { error?: string }) {
  return error ? <p className="mt-1 text-xs text-danger">{error}</p> : null;
}

function TextInput({ field, value, onChange, error }: FieldInputProps) {
  return (
    <div>
      <input
        id={field.key}
        className={inputClass}
        placeholder={field.label}
        value={(value as string) ?? ""}
        onChange={(e) => onChange(e.target.value)}
      />
      <ErrText error={error} />
    </div>
  );
}

function NumberInput({ field, value, onChange, error }: FieldInputProps) {
  return (
    <div>
      <input
        id={field.key}
        type="number"
        className={inputClass}
        value={value === undefined || value === null ? "" : String(value)}
        onChange={(e) => onChange(e.target.value === "" ? undefined : Number(e.target.value))}
      />
      <ErrText error={error} />
    </div>
  );
}

function Toggle({ field, value, onChange }: FieldInputProps) {
  return (
    <label className="flex items-center gap-2 text-sm">
      <input
        type="checkbox"
        className="toggle toggle-primary"
        checked={Boolean(value)}
        onChange={(e) => onChange(e.target.checked)}
      />
      {field.label}
    </label>
  );
}

function RichTextInput({ value, onChange, error }: FieldInputProps) {
  // Capture the initial HTML once (lazy state); the memoized editor owns content
  // afterwards and reports changes via the (stable) onChange, so it never re-renders.
  const [initial] = useState(() => (typeof value === "string" ? value : ""));
  return (
    <div>
      <RichTextEditor initialData={initial} onChange={onChange} />
      <ErrText error={error} />
    </div>
  );
}

function SelectInput({ field, value, onChange, error }: FieldInputProps) {
  const t = useT();
  const options = (field.config?.options as string[] | undefined) ?? [];
  return (
    <div>
      <select
        id={field.key}
        className={selectClass}
        value={(value as string) ?? ""}
        onChange={(e) => onChange(e.target.value || undefined)}
      >
        <option value="">{t("— choose —", "— pilih —")}</option>
        {options.map((o) => (
          <option key={o} value={o}>
            {o}
          </option>
        ))}
      </select>
      <ErrText error={error} />
    </div>
  );
}

function MediaInput({ field, value, onChange, error }: FieldInputProps) {
  const t = useT();
  const [open, setOpen] = useState(false);
  const [busy, setBusy] = useState(false);
  const [upErr, setUpErr] = useState("");
  const multiple = Boolean(field.config?.multiple);
  const ids: string[] = multiple
    ? Array.isArray(value)
      ? (value as string[])
      : []
    : typeof value === "string" && value
      ? [value]
      : [];

  function setIds(next: string[]) {
    onChange(multiple ? next : next[0]); // single → id | undefined
  }
  function removeId(id: string) {
    setIds(ids.filter((x) => x !== id));
  }
  function addFromLibrary(id: string) {
    setIds(multiple ? (ids.includes(id) ? ids : [...ids, id]) : [id]);
    setOpen(false);
  }
  async function uploadFiles(files: File[]) {
    setUpErr("");
    setBusy(true);
    try {
      const uploaded: string[] = [];
      for (const f of files) uploaded.push((await api.uploadMedia(f)).id);
      setIds(multiple ? [...ids, ...uploaded] : uploaded.slice(-1));
    } catch (e) {
      setUpErr(e instanceof Error ? e.message : t("Upload failed", "Gagal mengunggah"));
    } finally {
      setBusy(false);
    }
  }

  return (
    <div className="space-y-3">
      {ids.length > 0 && (
        <div className="flex flex-wrap gap-3">
          {ids.map((id) => (
            <div key={id} className="group relative">
              {/* eslint-disable-next-line @next/next/no-img-element */}
              <img
                src={`/api/media/${id}?size=low`}
                alt=""
                className="size-20 rounded-lg border border-base-300 object-cover"
              />
              <button
                type="button"
                onClick={() => removeId(id)}
                aria-label={t("Remove", "Hapus")}
                className="absolute -right-2 -top-2 grid size-5 place-items-center rounded-full bg-error text-xs leading-none text-white shadow"
              >
                ×
              </button>
            </div>
          ))}
        </div>
      )}

      {(multiple || ids.length === 0) && <Dropzone onFiles={uploadFiles} multiple={multiple} busy={busy} />}

      <button
        type="button"
        onClick={() => setOpen(true)}
        className="text-xs text-brand hover:underline"
      >
        {t("or choose from library", "atau pilih dari pustaka")}
      </button>

      <ErrText error={upErr || error} />
      {open && (
        <MediaPicker imagesOnly onSelect={(m) => addFromLibrary(m.id)} onClose={() => setOpen(false)} />
      )}
    </div>
  );
}

function JsonInput({ value, onChange, error }: FieldInputProps) {
  const t = useT();
  const [text, setText] = useState(() =>
    value === undefined || value === null ? "" : JSON.stringify(value, null, 2),
  );
  const [localErr, setLocalErr] = useState("");
  return (
    <div>
      <textarea
        rows={6}
        className={textareaClass + " font-mono text-xs"}
        placeholder='{ "key": "value" }'
        value={text}
        onChange={(e) => {
          const currentText = e.target.value;
          setText(currentText);
          if (currentText.trim() === "") {
            onChange(undefined);
            setLocalErr("");
            return;
          }
          try {
            onChange(JSON.parse(currentText));
            setLocalErr("");
          } catch {
            setLocalErr(t("Invalid JSON", "JSON tidak valid"));
          }
        }}
      />
      <ErrText error={localErr || error} />
    </div>
  );
}

function firstLabel(data: Record<string, unknown>): string {
  for (const v of Object.values(data)) {
    if (typeof v === "string" && v.trim()) return v;
  }
  return "";
}

function RelationPicker({ field, value, onChange }: FieldInputProps) {
  const t = useT();
  const target = field.config?.target as string | undefined;
  const [opts, setOpts] = useState<{ id: string; label: string }[]>([]);
  const [err, setErr] = useState("");
  const selected = Array.isArray(value) ? (value as string[]) : [];

  useEffect(() => {
    if (!target) return;
    api
      .listEntries(target)
      .then((r) => setOpts(r.data.map((e) => ({ id: e.id, label: firstLabel(e.data) || e.id }))))
      .catch((e) => setErr(e instanceof Error ? e.message : t("Failed to load relations", "Gagal memuat relasi")));
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [target]);

  if (!target)
    return <p className="text-xs text-danger">{t("This relation field has no target.", "Field relasi belum punya target.")}</p>;
  if (err) return <p className="text-xs text-danger">{err}</p>;

  return (
    <div className="max-h-48 space-y-1 overflow-auto rounded-lg border border-border bg-surface p-2">
      {opts.length === 0 && (
        <p className="text-xs text-faint">
          {t("No entries in", "Belum ada entri di")} &ldquo;{target}&rdquo;.
        </p>
      )}
      {opts.map((o) => (
        <label key={o.id} className="flex items-center gap-2 text-sm">
          <input
            type="checkbox"
            className="checkbox checkbox-sm"
            checked={selected.includes(o.id)}
            onChange={(e) =>
              onChange(e.target.checked ? [...selected, o.id] : selected.filter((x) => x !== o.id))
            }
          />
          <span className="truncate">{o.label}</span>
        </label>
      ))}
    </div>
  );
}

const registry: Record<FieldType, FC<FieldInputProps>> = {
  string: TextInput,
  number: NumberInput,
  boolean: Toggle,
  richtext: RichTextInput,
  dropdown: SelectInput,
  media: MediaInput,
  json: JsonInput,
  relation: RelationPicker,
};

export function FieldInput(props: FieldInputProps) {
  const Comp = registry[props.field.type] ?? TextInput;
  return <Comp {...props} />;
}
