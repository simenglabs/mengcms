"use client";

import { createContext, useContext, useEffect, useState } from "react";
import { api } from "./api";
import type { Me } from "./types";

type Action = "create" | "read" | "update" | "delete" | "publish";

const MeContext = createContext<{ me: Me | null; ready: boolean; refresh: () => void }>({
  me: null,
  ready: false,
  refresh: () => {},
});

export function MeProvider({ children }: { children: React.ReactNode }) {
  const [me, setMe] = useState<Me | null>(null);
  const [ready, setReady] = useState(false);

  function refresh() {
    api
      .me()
      .then(setMe)
      .catch(() => setMe(null))
      .finally(() => setReady(true));
  }
  useEffect(() => {
    refresh();
  }, []);

  return <MeContext.Provider value={{ me, ready, refresh }}>{children}</MeContext.Provider>;
}

export const useMe = () => useContext(MeContext);

// can mirrors the server's enforcement so the UI can hide controls the caller
// cannot use. The server remains the source of truth.
export function can(me: Me | null, slug: string, action: Action): boolean {
  if (!me) return false;
  if (me.isAdmin) return true;
  const p = me.rules?.[slug];
  if (!p) return false;
  return Boolean(p[action]);
}
