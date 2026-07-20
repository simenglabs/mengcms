import type { Metadata } from "next";
import { Manrope, Geist_Mono } from "next/font/google";
import "./globals.css";
import { AppShell } from "@/components/AppShell";
import { MeProvider } from "@/lib/me";
import { I18nProvider } from "@/lib/i18n";
import { ThemeProvider } from "@/lib/theme";
import { DialogProvider } from "@/lib/dialog";

// Applied before paint to avoid a light→dark flash: stored theme, else system.
const noFlashTheme = `(function(){try{var t=localStorage.getItem('gocms_theme');if(t==='light')t='mengcms';if(t==='dark')t='mengcmsdark';if(t!=='mengcms'&&t!=='mengcmsdark')t=matchMedia('(prefers-color-scheme: dark)').matches?'mengcmsdark':'mengcms';document.documentElement.setAttribute('data-theme',t);var l=localStorage.getItem('gocms_locale');if(l)document.documentElement.lang=l;}catch(e){}})();`;

// Manrope: geometric-humanist sans — clean, modern, minimalist across UI + headings.
const sans = Manrope({ variable: "--font-app-sans", subsets: ["latin"], display: "swap" });
const mono = Geist_Mono({ variable: "--font-app-mono", subsets: ["latin"], display: "swap" });

export const metadata: Metadata = {
  title: "MengCMS — Builder",
  description: "Bangun struktur konten sendiri, tanpa kode.",
};

export default function RootLayout({ children }: Readonly<{ children: React.ReactNode }>) {
  return (
    <html
      lang="en"
      className={`${sans.variable} ${mono.variable} h-full antialiased`}
      // The no-flash script sets data-theme on <html> before hydration, so the
      // server markup won't match. This is intentional; suppress the warning.
      suppressHydrationWarning
    >
      <head>
        <script dangerouslySetInnerHTML={{ __html: noFlashTheme }} />
      </head>
      <body className="min-h-full">
        <ThemeProvider>
          <I18nProvider>
            <DialogProvider>
              <MeProvider>
                <AppShell>{children}</AppShell>
              </MeProvider>
            </DialogProvider>
          </I18nProvider>
        </ThemeProvider>
      </body>
    </html>
  );
}
