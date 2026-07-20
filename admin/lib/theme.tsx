"use client";

import { createContext, useContext, useEffect, useState } from "react";

export type Theme = "light" | "dark";
const KEY = "gocms_theme";
// DaisyUI data-theme names (kept distinct from the built-in light/dark so our
// custom emerald themes always win).
const NAME: Record<Theme, string> = { light: "mengcms", dark: "mengcmsdark" };

const Ctx = createContext<{ theme: Theme; toggle: () => void }>({
  theme: "light",
  toggle: () => {},
});

export function ThemeProvider({ children }: { children: React.ReactNode }) {
  const [theme, setTheme] = useState<Theme>("light");

  // Read what the no-flash script (in layout) already applied to <html>.
  useEffect(() => {
    const current = document.documentElement.getAttribute("data-theme");
    setTheme(current === NAME.dark ? "dark" : "light");
  }, []);

  function toggle() {
    const next: Theme = theme === "dark" ? "light" : "dark";
    setTheme(next);
    document.documentElement.setAttribute("data-theme", NAME[next]);
    localStorage.setItem(KEY, NAME[next]);
  }

  return <Ctx.Provider value={{ theme, toggle }}>{children}</Ctx.Provider>;
}

export const useTheme = () => useContext(Ctx);
