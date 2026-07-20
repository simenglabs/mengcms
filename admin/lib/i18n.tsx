"use client";

import { createContext, useContext, useEffect, useState } from "react";

export type Locale = "en" | "id";
const KEY = "gocms_locale";

const Ctx = createContext<{ locale: Locale; setLocale: (l: Locale) => void }>({
  locale: "en",
  setLocale: () => {},
});

export function I18nProvider({ children }: { children: React.ReactNode }) {
  // English is the default/source; a stored preference overrides it after mount.
  const [locale, setState] = useState<Locale>("en");

  useEffect(() => {
    const saved = localStorage.getItem(KEY) as Locale | null;
    if (saved === "en" || saved === "id") setState(saved);
  }, []);

  function setLocale(l: Locale) {
    setState(l);
    localStorage.setItem(KEY, l);
    document.documentElement.lang = l;
  }

  return <Ctx.Provider value={{ locale, setLocale }}>{children}</Ctx.Provider>;
}

export const useLocale = () => useContext(Ctx);

// useT returns a translator. Both languages live inline at the call site:
// t("Settings", "Pengaturan"). ponytail: 2 languages only — switch to a keyed
// dictionary if a third is ever added.
export function useT() {
  const { locale } = useContext(Ctx);
  return (en: string, id: string) => (locale === "id" ? id : en);
}
