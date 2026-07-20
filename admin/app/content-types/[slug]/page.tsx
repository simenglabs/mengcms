"use client";

import {
  DndContext,
  DragEndEvent,
  PointerSensor,
  pointerWithin,
  useDraggable,
  useDroppable,
  useSensor,
  useSensors,
} from "@dnd-kit/core";
import { GripVertical } from "lucide-react";
import Link from "next/link";
import { use, useEffect, useState } from "react";
import { api, ApiError } from "@/lib/api";
import { useT } from "@/lib/i18n";
import { buildRows, MAX_PER_ROW, spanClass } from "@/lib/layout";
import type { ContentType, Field, FieldType } from "@/lib/types";
import {
  Button,
  FIELD_TYPES,
  Field as FormField,
  TypeBadge,
  inputClass,
  selectClass,
  textareaClass,
  useFieldTypeLabel,
} from "@/components/ui";

type Draft = {
  label: string;
  key: string;
  required: boolean;
  min: string;
  max: string;
  options: string; // one per line
  target: string;
  multiple: boolean; // media: allow more than one file
};

const EMPTY_DRAFT: Draft = {
  label: "",
  key: "",
  required: false,
  min: "",
  max: "",
  options: "",
  target: "",
  multiple: false,
};

function draftFromField(f: Field): Draft {
  const v = f.validation ?? {};
  const c = f.config ?? {};
  return {
    label: f.label,
    key: f.key,
    required: Boolean(v.required),
    min: v.min !== undefined ? String(v.min) : "",
    max: v.max !== undefined ? String(v.max) : "",
    options: Array.isArray(c.options) ? (c.options as string[]).join("\n") : "",
    target: typeof c.target === "string" ? c.target : "",
    multiple: Boolean(c.multiple),
  };
}

function buildPayload(type: FieldType, d: Draft, existing?: Field["config"]) {
  const validation: Record<string, unknown> = { required: d.required };
  // Preserve layout (row grouping) already stored on the field.
  const config: Record<string, unknown> = existing?.row !== undefined ? { row: existing.row } : {};
  if (type === "number") {
    if (d.min !== "") validation.min = Number(d.min);
    if (d.max !== "") validation.max = Number(d.max);
  }
  if (type === "dropdown") {
    config.options = d.options
      .split("\n")
      .map((s) => s.trim())
      .filter(Boolean);
  }
  if (type === "relation") config.target = d.target;
  if (type === "media") config.multiple = d.multiple;
  return { validation, config };
}

export default function BuilderPage({ params }: { params: Promise<{ slug: string }> }) {
  const { slug } = use(params);
  const t = useT();
  const [ct, setCt] = useState<ContentType | null>(null);
  const [allSlugs, setAllSlugs] = useState<string[]>([]);
  const [selectedId, setSelectedId] = useState<string | null>(null);
  const [pendingType, setPendingType] = useState<FieldType | null>(null);
  const [error, setError] = useState("");

  const sensors = useSensors(useSensor(PointerSensor, { activationConstraint: { distance: 4 } }));

  async function load() {
    const [c, list] = await Promise.all([api.getContentType(slug), api.listContentTypes()]);
    setCt(c);
    setAllSlugs(list.map((x) => x.slug));
  }
  useEffect(() => {
    load().catch((e) => setError(e instanceof Error ? e.message : t("Failed to load", "Gagal memuat")));
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [slug]);

  function startPending(type: FieldType) {
    setSelectedId(null);
    setPendingType(type);
  }

  // Persist a new row layout: rows is an array of rows, each a list of field ids.
  // Each field's config.row becomes its row index; global order = flattened.
  async function persistLayout(rows: string[][]) {
    if (!ct) return;
    const byId = Object.fromEntries(ct.fields.map((f) => [f.id, f]));
    const nextFields = rows.flatMap((row, ri) =>
      row.map((id) => ({ ...byId[id], config: { ...(byId[id].config ?? {}), row: ri } })),
    );
    setCt({ ...ct, fields: nextFields }); // optimistic
    try {
      await Promise.all(
        rows.flatMap((row, ri) =>
          row
            .filter((id) => byId[id].config?.row !== ri)
            .map((id) => api.updateField(id, { config: { ...(byId[id].config ?? {}), row: ri } })),
        ),
      );
      await api.reorderFields(slug, rows.flat());
    } catch {
      load();
    }
  }

  function onDragEnd(e: DragEndEvent) {
    const { active, over } = e;
    if (!over || !ct) return;
    const activeId = String(active.id);
    if (activeId.startsWith("palette:")) {
      startPending(activeId.slice("palette:".length) as FieldType);
      return;
    }
    const overId = String(over.id);
    if (overId === activeId) return;

    // Work on rows of ids; pull the dragged field out first.
    let rows = buildRows(ct.fields).map((r) => r.map((f) => f.id));
    rows = rows.map((r) => r.filter((id) => id !== activeId)).filter((r) => r.length > 0);

    if (overId === "end" || overId === "canvas") {
      rows.push([activeId]); // its own new row at the bottom
    } else if (overId.startsWith("before:")) {
      const anchor = overId.slice("before:".length);
      const ri = rows.findIndex((r) => r.includes(anchor));
      rows.splice(ri < 0 ? rows.length : ri, 0, [activeId]); // its own new row
    } else {
      // Dropped onto a field → join that field's row (auto 2-up, then 3-up).
      const ri = rows.findIndex((r) => r.includes(overId));
      if (ri < 0) {
        rows.push([activeId]);
      } else if (rows[ri].length >= MAX_PER_ROW) {
        rows.splice(ri + 1, 0, [activeId]); // row full → new row below
      } else {
        rows[ri].splice(rows[ri].indexOf(overId) + 1, 0, activeId);
      }
    }
    persistLayout(rows);
  }

  if (error) return <p className="text-sm text-danger">{error}</p>;
  if (!ct) return <p className="text-sm text-muted">{t("Loading…", "Memuat…")}</p>;

  const selected = ct.fields.find((f) => f.id === selectedId) ?? null;

  return (
    <div className="space-y-5">
      <div className="flex items-center justify-between">
        <div>
          <Link href="/content-types" className="text-xs text-muted hover:text-brand">
            ← {t("All content-types", "Semua content-type")}
          </Link>
          <h1 className="mt-1 text-2xl font-semibold tracking-tight">
            {ct.name} <span className="font-mono text-base font-normal text-faint">/{ct.slug}</span>
          </h1>
        </div>
        <div className="flex items-center gap-3">
          <label className="flex items-center gap-2 text-xs text-muted">
            {t("API access", "Akses API")}
            <select
              className={selectClass + " select-sm w-auto"}
              value={ct.deliveryAccess}
              onChange={async (e) => {
                const deliveryAccess = e.target.value as ContentType["deliveryAccess"];
                setCt({ ...ct, deliveryAccess });
                try {
                  await api.updateContentType(slug, { deliveryAccess });
                } catch {
                  load();
                }
              }}
            >
              <option value="public">{t("Public", "Publik")}</option>
              <option value="authenticated">{t("Needs token", "Perlu token")}</option>
            </select>
          </label>
          <Link href={`/content-types/${ct.slug}/entries`}>
            <Button variant="ghost">{t("View entries →", "Lihat entri →")}</Button>
          </Link>
        </div>
      </div>

      <DndContext sensors={sensors} collisionDetection={pointerWithin} onDragEnd={onDragEnd}>
        <div className="grid gap-4 lg:grid-cols-[200px_1fr_300px]">
          <Palette onPick={startPending} />
          <Canvas
            fields={ct.fields}
            selectedId={selectedId}
            pendingType={pendingType}
            onSelect={(id) => {
              setPendingType(null);
              setSelectedId(id);
            }}
          />
          {pendingType ? (
            <FieldSettings
              key={"new:" + pendingType}
              type={pendingType}
              isNew
              allSlugs={allSlugs}
              currentSlug={slug}
              initial={EMPTY_DRAFT}
              onSave={async (payload, d) => {
                await api.createField(slug, {
                  key: d.key,
                  label: d.label,
                  type: pendingType,
                  validation: payload.validation,
                  config: payload.config,
                });
                setPendingType(null);
                await load();
              }}
              onCancel={() => setPendingType(null)}
            />
          ) : selected ? (
            <FieldSettings
              key={selected.id}
              type={selected.type}
              allSlugs={allSlugs}
              currentSlug={slug}
              existingConfig={selected.config}
              initial={draftFromField(selected)}
              onSave={async (payload, draft) => {
                await api.updateField(selected.id, {
                  label: draft.label,
                  validation: payload.validation,
                  config: payload.config,
                });
                await load();
              }}
              onDelete={async () => {
                await api.deleteField(selected.id);
                setSelectedId(null);
                await load();
              }}
            />
          ) : (
            <aside className="rounded-xl border border-dashed border-border bg-surface p-4 text-sm text-faint">
              {t(
                "Select a field to configure it, or drag/click a type from the palette.",
                "Pilih field untuk mengatur, atau tarik/klik tipe dari palet.",
              )}
            </aside>
          )}
        </div>
      </DndContext>
    </div>
  );
}

function Palette({ onPick }: { onPick: (type: FieldType) => void }) {
  const t = useT();
  return (
    <aside className="space-y-2">
      <p className="text-xs font-medium text-muted">{t("Drag / click to add", "Tarik / klik untuk tambah")}</p>
      {(Object.keys(FIELD_TYPES) as FieldType[]).map((type) => (
        <PaletteItem key={type} type={type} onPick={onPick} />
      ))}
    </aside>
  );
}

function PaletteItem({ type, onPick }: { type: FieldType; onPick: (type: FieldType) => void }) {
  const meta = FIELD_TYPES[type];
  const fieldTypeLabel = useFieldTypeLabel();
  const { attributes, listeners, setNodeRef, isDragging } = useDraggable({ id: `palette:${type}` });
  return (
    <button
      type="button"
      ref={setNodeRef}
      onClick={() => onPick(type)}
      {...listeners}
      {...attributes}
      className={`flex w-full cursor-grab items-center gap-2 rounded-lg border border-border bg-surface px-3 py-2 text-left text-sm hover:border-brand active:cursor-grabbing ${
        isDragging ? "opacity-50" : ""
      }`}
    >
      <span className="size-2 rounded-full" style={{ backgroundColor: meta.hue }} />
      {fieldTypeLabel(type)}
    </button>
  );
}

function Canvas({
  fields,
  selectedId,
  pendingType,
  onSelect,
}: {
  fields: Field[];
  selectedId: string | null;
  pendingType: FieldType | null;
  onSelect: (id: string) => void;
}) {
  const t = useT();
  const { setNodeRef, isOver } = useDroppable({ id: "canvas" });
  const rows = buildRows(fields);
  return (
    <div
      ref={setNodeRef}
      className={`min-h-64 space-y-1 rounded-xl border p-3 ${
        isOver ? "border-brand bg-brand-soft/30" : "border-border bg-surface"
      }`}
    >
      {fields.length === 0 && !pendingType && (
        <div className="grid h-56 place-items-center text-center text-sm text-faint">
          {t(
            "Drag a field type here. Drop a field onto another to place them in the same row.",
            "Tarik tipe field ke sini. Jatuhkan satu field ke field lain agar sebaris.",
          )}
        </div>
      )}
      {rows.map((row) => (
        <div key={row[0].id}>
          <RowLine anchor={row[0].id} />
          <div className="grid grid-cols-6 gap-2">
            {row.map((f) => (
              <FieldCard
                key={f.id}
                field={f}
                span={spanClass(row.length)}
                selected={f.id === selectedId}
                onClick={() => onSelect(f.id)}
              />
            ))}
          </div>
        </div>
      ))}
      {rows.length > 0 && <RowLine anchor="end" />}
      {pendingType && (
        <div className="mt-1 flex items-center gap-2 rounded-lg border-2 border-dashed border-brand bg-brand-soft/50 px-3 py-2.5 text-sm">
          <TypeBadge type={pendingType} />
          <span className="text-muted">{t("New field — fill in details on the right →", "Field baru — isi detail di kanan →")}</span>
        </div>
      )}
    </div>
  );
}

// A thin drop target between/at the end of rows — dropping here puts the field
// on its own new row.
function RowLine({ anchor }: { anchor: string }) {
  const id = anchor === "end" ? "end" : `before:${anchor}`;
  const { setNodeRef, isOver } = useDroppable({ id });
  return (
    <div ref={setNodeRef} className="py-0.5">
      <div className={`h-1 rounded-full transition-colors ${isOver ? "bg-brand" : "bg-transparent"}`} />
    </div>
  );
}

function FieldCard({
  field,
  span,
  selected,
  onClick,
}: {
  field: Field;
  span: string;
  selected: boolean;
  onClick: () => void;
}) {
  const t = useT();
  const { setNodeRef: dragRef, listeners, attributes, isDragging } = useDraggable({ id: field.id });
  const { setNodeRef: dropRef, isOver } = useDroppable({ id: field.id });
  const setRef = (el: HTMLElement | null) => {
    dragRef(el);
    dropRef(el);
  };
  return (
    <div
      ref={setRef}
      onClick={onClick}
      className={`${span} flex items-center gap-2 rounded-lg border bg-surface px-3 py-2.5 text-sm ${
        selected ? "border-brand ring-1 ring-brand" : "border-border hover:border-faint"
      } ${isOver ? "ring-2 ring-brand" : ""} ${isDragging ? "opacity-40" : ""}`}
    >
      <button
        {...attributes}
        {...listeners}
        onClick={(e) => e.stopPropagation()}
        aria-label={t("Drag to move or merge into a row", "Tarik untuk pindah atau gabung sebaris")}
        className="shrink-0 cursor-grab select-none text-faint hover:text-ink active:cursor-grabbing"
      >
        <GripVertical className="size-4" strokeWidth={2} />
      </button>
      <span className="min-w-0 flex-1 truncate">
        {field.label}
        {field.validation?.required ? <span className="text-danger"> *</span> : null}
      </span>
      <TypeBadge type={field.type} />
    </div>
  );
}

function FieldSettings({
  type,
  isNew,
  initial,
  allSlugs,
  currentSlug,
  existingConfig,
  onSave,
  onDelete,
  onCancel,
}: {
  type: FieldType;
  isNew?: boolean;
  initial: Draft;
  allSlugs: string[];
  currentSlug: string;
  existingConfig?: Field["config"];
  onSave: (payload: ReturnType<typeof buildPayload>, draft: Draft) => Promise<void>;
  onDelete?: () => Promise<void>;
  onCancel?: () => void;
}) {
  const t = useT();
  const [d, setD] = useState<Draft>(initial);
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState(false);
  const set = (patch: Partial<Draft>) => setD((prev) => ({ ...prev, ...patch }));

  async function save() {
    setErr("");
    setBusy(true);
    try {
      await onSave(buildPayload(type, d, existingConfig), d);
    } catch (e) {
      setErr(
        e instanceof ApiError && e.fieldErrors.length
          ? e.fieldErrors.map((f) => f.message).join(", ")
          : e instanceof Error
            ? e.message
            : t("Failed", "Gagal"),
      );
    } finally {
      setBusy(false);
    }
  }

  const canSave = d.label.trim() && (isNew ? d.key.trim() : true);

  return (
    <aside className="space-y-3 rounded-xl border border-border bg-surface p-4">
      <div className="flex items-center justify-between">
        <h3 className="text-sm font-semibold">
          {isNew ? t("New field", "Field baru") : t("Field settings", "Pengaturan field")}
        </h3>
        <TypeBadge type={type} />
      </div>

      <FormField label={t("Label (what the editor sees)", "Label (yang dilihat pengisi)")}>
        <input
          className={inputClass}
          autoFocus
          value={d.label}
          onChange={(e) => {
            const label = e.target.value;
            const autoKey = label.toLowerCase().trim().replace(/[^a-z0-9]+/g, "_").replace(/^_+|_+$/g, "");
            set(isNew ? { label, key: d.key || autoKey } : { label });
          }}
        />
      </FormField>

      {isNew ? (
        <FormField label={t("Key (technical name, lowercase)", "Key (nama teknis, huruf kecil)")}>
          <input
            className={inputClass + " font-mono"}
            value={d.key}
            onChange={(e) => set({ key: e.target.value })}
          />
        </FormField>
      ) : (
        <p className="font-mono text-xs text-faint">key: {d.key}</p>
      )}

      {type === "number" && (
        <div className="flex gap-2">
          <FormField label="Min">
            <input
              type="number"
              className={inputClass}
              value={d.min}
              onChange={(e) => set({ min: e.target.value })}
            />
          </FormField>
          <FormField label="Max">
            <input
              type="number"
              className={inputClass}
              value={d.max}
              onChange={(e) => set({ max: e.target.value })}
            />
          </FormField>
        </div>
      )}

      {type === "dropdown" && (
        <FormField label={t("Options (one per line)", "Opsi (satu per baris)")}>
          <textarea
            rows={4}
            className={textareaClass}
            value={d.options}
            onChange={(e) => set({ options: e.target.value })}
          />
        </FormField>
      )}

      {type === "relation" && (
        <FormField label={t("Target content-type", "Target content-type")}>
          <select
            className={selectClass}
            value={d.target}
            onChange={(e) => set({ target: e.target.value })}
          >
            <option value="">{t("— choose —", "— pilih —")}</option>
            {allSlugs.map((s) => (
              <option key={s} value={s}>
                {s}
                {s === currentSlug ? t(" (self)", " (diri sendiri)") : ""}
              </option>
            ))}
          </select>
        </FormField>
      )}

      {type === "media" && (
        <label className="flex items-center gap-2 text-sm">
          <input
            type="checkbox"
            className="checkbox checkbox-sm"
            checked={d.multiple}
            onChange={(e) => set({ multiple: e.target.checked })}
          />
          {t("Allow multiple files", "Izinkan banyak file")}
        </label>
      )}

      <label className="flex items-center gap-2 text-sm">
        <input
          type="checkbox"
          className="checkbox checkbox-sm"
          checked={d.required}
          onChange={(e) => set({ required: e.target.checked })}
        />
        {t("Required", "Wajib diisi")}
      </label>

      {err && <p className="text-xs text-danger">{err}</p>}

      <div className="flex gap-2 pt-1">
        <Button disabled={busy || !canSave} onClick={save}>
          {isNew ? t("Save field", "Simpan field") : t("Save changes", "Simpan perubahan")}
        </Button>
        {onCancel && (
          <Button variant="ghost" onClick={onCancel}>
            {t("Cancel", "Batal")}
          </Button>
        )}
      </div>

      {onDelete && (
        <Button
          variant="danger"
          className="w-full"
          disabled={busy}
          onClick={async () => {
            setBusy(true);
            try {
              await onDelete();
            } finally {
              setBusy(false);
            }
          }}
        >
          {t("Delete field", "Hapus field")}
        </Button>
      )}
    </aside>
  );
}
