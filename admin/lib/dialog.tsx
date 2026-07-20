"use client";

import { createContext, useCallback, useContext, useState } from "react";
import { useT } from "./i18n";

type Opts = {
  title?: string;
  confirmText?: string;
  cancelText?: string;
  danger?: boolean;
  placeholder?: string;
  initial?: string;
  password?: boolean;
};

type Req = Opts & {
  kind: "alert" | "confirm" | "prompt";
  message: string;
  resolve: (v: boolean | string | null) => void;
};

const DialogCtx = createContext<{
  alert: (message: string, opts?: Opts) => Promise<void>;
  confirm: (message: string, opts?: Opts) => Promise<boolean>;
  prompt: (message: string, opts?: Opts) => Promise<string | null>;
}>({
  alert: async () => {},
  confirm: async () => false,
  prompt: async () => null,
});

export function DialogProvider({ children }: { children: React.ReactNode }) {
  const t = useT();
  const [req, setReq] = useState<Req | null>(null);
  const [value, setValue] = useState("");

  const alert = useCallback(
    (message: string, opts?: Opts) =>
      new Promise<void>((resolve) => setReq({ kind: "alert", message, ...opts, resolve: () => resolve() })),
    [],
  );
  const confirm = useCallback(
    (message: string, opts?: Opts) =>
      new Promise<boolean>((resolve) =>
        setReq({ kind: "confirm", message, ...opts, resolve: (v) => resolve(Boolean(v)) }),
      ),
    [],
  );
  const prompt = useCallback(
    (message: string, opts?: Opts) =>
      new Promise<string | null>((resolve) => {
        setValue(opts?.initial ?? "");
        setReq({ kind: "prompt", message, ...opts, resolve: (v) => resolve(v as string | null) });
      }),
    [],
  );

  function finish(result: boolean | string | null) {
    req?.resolve(result);
    setReq(null);
    setValue("");
  }

  return (
    <DialogCtx.Provider value={{ alert, confirm, prompt }}>
      {children}
      {req && (
        <div className="modal modal-open">
          <div className="modal-box">
            {req.title && <h3 className="mb-1 text-base font-semibold">{req.title}</h3>}
            <p className="text-sm text-muted">{req.message}</p>

            {req.kind === "prompt" && (
              <input
                autoFocus
                type={req.password ? "password" : "text"}
                className="input mt-3 w-full"
                placeholder={req.placeholder}
                value={value}
                onChange={(e) => setValue(e.target.value)}
                onKeyDown={(e) => {
                  if (e.key === "Enter") finish(value);
                  if (e.key === "Escape") finish(null);
                }}
              />
            )}

            <div className="modal-action">
              {req.kind !== "alert" && (
                <button className="btn btn-sm btn-ghost" onClick={() => finish(req.kind === "prompt" ? null : false)}>
                  {req.cancelText ?? t("Cancel", "Batal")}
                </button>
              )}
              <button
                className={`btn btn-sm ${req.danger ? "btn-error" : "btn-primary"}`}
                onClick={() => finish(req.kind === "prompt" ? value : req.kind === "confirm" ? true : true)}
              >
                {req.confirmText ?? (req.kind === "alert" ? t("OK", "OK") : t("Confirm", "Konfirmasi"))}
              </button>
            </div>
          </div>
          <button type="button" className="modal-backdrop" aria-label="Close" onClick={() => finish(req.kind === "prompt" ? null : false)} />
        </div>
      )}
    </DialogCtx.Provider>
  );
}

export const useDialog = () => useContext(DialogCtx);
