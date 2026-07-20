"use client";

import { useRef, useState } from "react";
import { Upload } from "lucide-react";
import { useT } from "@/lib/i18n";

// Drag-and-drop upload zone. Calls onFiles with the dropped/chosen files (one
// unless multiple is set).
export function Dropzone({
  onFiles,
  multiple = false,
  accept = "image/*",
  busy = false,
}: {
  onFiles: (files: File[]) => void;
  multiple?: boolean;
  accept?: string;
  busy?: boolean;
}) {
  const t = useT();
  const inputRef = useRef<HTMLInputElement>(null);
  const [over, setOver] = useState(false);

  function handle(list: FileList | null) {
    if (!list || list.length === 0) return;
    onFiles(multiple ? Array.from(list) : [list[0]]);
  }

  return (
    <div
      role="button"
      tabIndex={0}
      onClick={() => inputRef.current?.click()}
      onKeyDown={(e) => (e.key === "Enter" || e.key === " ") && inputRef.current?.click()}
      onDragOver={(e) => {
        e.preventDefault();
        setOver(true);
      }}
      onDragLeave={() => setOver(false)}
      onDrop={(e) => {
        e.preventDefault();
        setOver(false);
        handle(e.dataTransfer.files);
      }}
      className={`flex cursor-pointer flex-col items-center justify-center gap-3 rounded-box border-2 border-dashed p-8 text-center transition-colors ${
        over ? "border-primary bg-brand-soft/40" : "border-base-300 hover:border-primary/60"
      }`}
    >
      <input
        ref={inputRef}
        type="file"
        accept={accept}
        multiple={multiple}
        className="hidden"
        onChange={(e) => {
          handle(e.target.files);
          e.target.value = "";
        }}
      />
      <span className="grid size-11 place-items-center rounded-lg bg-primary text-primary-content">
        <Upload className="size-5" strokeWidth={2} />
      </span>
      <p className="text-sm text-muted">
        {busy ? (
          t("Uploading…", "Mengunggah…")
        ) : (
          <>
            {t("Drag & Drop or", "Tarik & Lepas atau")}{" "}
            <span className="font-medium text-brand">{t("choose file", "pilih file")}</span>{" "}
            {t("to upload", "untuk unggah")}
          </>
        )}
      </p>
      <p className="text-xs text-faint">
        {t("Supported formats: JPEG, PNG", "Format didukung: JPEG, PNG")}
      </p>
    </div>
  );
}
