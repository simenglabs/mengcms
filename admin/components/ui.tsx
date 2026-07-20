import type { ButtonHTMLAttributes, ReactNode } from "react";
import type { FieldType, Status } from "@/lib/types";
import { useT } from "@/lib/i18n";

// Field-type registry metadata: label + accent. Adding a type here + a component
// in fields/registry.tsx is all it takes — no screen is rewritten per type.
export const FIELD_TYPES: Record<FieldType, { label: string; hue: string }> = {
  string: { label: "Text", hue: "#5b5bd6" },
  number: { label: "Number", hue: "#0e7490" },
  boolean: { label: "Boolean", hue: "#7c3aed" },
  dropdown: { label: "Choice", hue: "#0f766e" },
  richtext: { label: "Rich text", hue: "#4338ca" },
  relation: { label: "Relation", hue: "#b45309" },
  media: { label: "Media", hue: "#be185d" },
  json: { label: "JSON", hue: "#52525b" },
};

// Indonesian labels for the field types (English lives in FIELD_TYPES above).
export const FIELD_TYPE_ID: Record<FieldType, string> = {
  string: "Teks",
  number: "Angka",
  boolean: "Boolean",
  dropdown: "Pilihan",
  richtext: "Teks Kaya",
  relation: "Relasi",
  media: "Media",
  json: "JSON",
};

// useFieldTypeLabel returns a locale-aware label for a field type.
export function useFieldTypeLabel() {
  const t = useT();
  return (type: FieldType) => t(FIELD_TYPES[type].label, FIELD_TYPE_ID[type]);
}

export function TypeBadge({ type }: { type: FieldType }) {
  const t = FIELD_TYPES[type];
  return (
    <span className="badge badge-outline badge-sm gap-1.5 font-mono">
      <span className="size-2 rounded-full" style={{ backgroundColor: t.hue }} />
      {type}
    </span>
  );
}

export function StatusBadge({ status }: { status: Status }) {
  const t = useT();
  const published = status === "published";
  return (
    <span className={`badge badge-sm gap-1.5 ${published ? "badge-success badge-soft" : "badge-ghost"}`}>
      <span
        className="size-1.5 rounded-full"
        style={{ backgroundColor: published ? "currentColor" : "#9a9aa4" }}
      />
      {published ? t("Published", "Terbit") : t("Draft", "Draf")}
    </span>
  );
}

type BtnProps = ButtonHTMLAttributes<HTMLButtonElement> & {
  variant?: "primary" | "ghost" | "danger";
  children: ReactNode;
};

export function Button({ variant = "primary", className = "", children, ...rest }: BtnProps) {
  const variants: Record<string, string> = {
    primary: "btn-primary",
    ghost: "btn-ghost",
    danger: "btn-error btn-outline",
  };
  return (
    <button className={`btn btn-sm gap-1.5 ${variants[variant]} ${className}`} {...rest}>
      {children}
    </button>
  );
}

export function Field({ label, children }: { label: string; children: ReactNode }) {
  return (
    <label className="block">
      <span className="mb-1 block text-xs font-medium text-muted">{label}</span>
      {children}
    </label>
  );
}

// DaisyUI form-control classes. v5 controls are bordered by default.
export const inputClass = "input w-full";
export const selectClass = "select w-full";
export const textareaClass = "textarea w-full";
