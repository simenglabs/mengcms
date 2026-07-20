"use client";

import Quill from "quill";
import "quill/dist/quill.snow.css";
import { useEffect, useRef, useState } from "react";
import type { Media } from "@/lib/types";
import { MediaPicker } from "../MediaPicker";

// Quill is initialised once against a plain div and owns its own DOM, so parent
// re-renders never disturb it (this is why we moved off CKEditor). Content is
// captured as semantic HTML and reported via onChange.
export default function QuillEditor({
  initialData,
  onChange,
}: {
  initialData: string;
  onChange: (html: string) => void;
}) {
  const holderRef = useRef<HTMLDivElement>(null);
  const quillRef = useRef<Quill | null>(null);
  const onChangeRef = useRef(onChange);
  const savedRange = useRef<{ index: number; length: number } | null>(null);
  const [pickerOpen, setPickerOpen] = useState(false);

  // Keep the latest onChange without re-initialising Quill.
  useEffect(() => {
    onChangeRef.current = onChange;
  }, [onChange]);

  useEffect(() => {
    if (quillRef.current || !holderRef.current) return;
    const quill = new Quill(holderRef.current, {
      theme: "snow",
      modules: {
        toolbar: {
          container: [
            [{ header: [2, 3, false] }],
            ["bold", "italic", "underline"],
            [{ list: "ordered" }, { list: "bullet" }],
            ["blockquote", "link", "image"],
            ["clean"],
          ],
          handlers: {
            // Override the default (base64) image button with our media picker.
            image() {
              savedRange.current = quill.getSelection(true);
              setPickerOpen(true);
            },
          },
        },
      },
    });
    // Seed initial content before attaching the listener so it doesn't fire.
    if (initialData) quill.clipboard.dangerouslyPasteHTML(initialData, "silent");
    quill.on("text-change", () => onChangeRef.current(quill.getSemanticHTML()));
    quillRef.current = quill;
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  function insertImage(m: Media) {
    const quill = quillRef.current;
    if (quill) {
      const range = savedRange.current ?? quill.getSelection(true) ?? { index: quill.getLength(), length: 0 };
      quill.insertEmbed(range.index, "image", `/api/media/${m.id}`, "user");
      quill.setSelection(range.index + 1, 0);
      onChangeRef.current(quill.getSemanticHTML());
    }
    setPickerOpen(false);
  }

  return (
    <>
      <div className="quill-mengcms overflow-hidden rounded-box border border-base-300">
        <div ref={holderRef} />
      </div>
      {pickerOpen && (
        <MediaPicker imagesOnly onSelect={insertImage} onClose={() => setPickerOpen(false)} />
      )}
    </>
  );
}
