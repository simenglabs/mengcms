import type {
  AdminUser,
  ApiToken,
  Branding,
  ContentType,
  DeliveryAccess,
  Entry,
  Field,
  FieldError,
  FieldType,
  Me,
  Media,
  Role,
  Rules,
  Version,
} from "./types";

// Same-origin: Next rewrites /admin/* to the Go Management API (see next.config.ts).
export class ApiError extends Error {
  status: number;
  fieldErrors: FieldError[];
  constructor(status: number, message: string, fieldErrors: FieldError[] = []) {
    super(message);
    this.status = status;
    this.fieldErrors = fieldErrors;
  }
}

const TOKEN_KEY = "gocms_token";
export const getToken = () =>
  typeof window === "undefined" ? null : localStorage.getItem(TOKEN_KEY);
export const setToken = (t: string) => localStorage.setItem(TOKEN_KEY, t);
export const clearToken = () => localStorage.removeItem(TOKEN_KEY);

async function req<T>(method: string, path: string, body?: unknown): Promise<T> {
  const headers: Record<string, string> = {};
  if (body !== undefined) headers["Content-Type"] = "application/json";
  const token = getToken();
  if (token) headers["Authorization"] = `Bearer ${token}`;

  const res = await fetch(`/admin${path}`, {
    method,
    headers,
    body: body !== undefined ? JSON.stringify(body) : undefined,
    cache: "no-store",
  });

  // Session gone/invalid → bounce to login.
  if (res.status === 401 && typeof window !== "undefined") {
    clearToken();
    if (!window.location.pathname.startsWith("/login")) window.location.href = "/login";
  }
  if (res.status === 204) return undefined as T;
  const json = await res.json().catch(() => null);
  if (!res.ok) {
    throw new ApiError(res.status, json?.error ?? "Terjadi kesalahan", json?.errors ?? []);
  }
  return json as T;
}

export interface EntryList {
  data: Entry[];
  meta: { page: number; pageSize: number; total: number };
}

export const api = {
  login: (email: string, password: string) =>
    req<{ token: string }>("POST", "/auth/login", { email, password }),
  setupStatus: () => req<{ needsSetup: boolean }>("GET", "/auth/setup"),
  register: (email: string, password: string) =>
    req<{ token: string }>("POST", "/auth/register", { email, password }),
  me: () => req<Me>("GET", "/me"),

  listContentTypes: () =>
    req<{ data: ContentType[] }>("GET", "/content-types").then((r) => r.data),
  getContentType: (slug: string) => req<ContentType>("GET", `/content-types/${slug}`),
  createContentType: (body: { slug: string; name: string; icon?: string }) =>
    req<ContentType>("POST", "/content-types", body),
  updateContentType: (
    slug: string,
    body: { name?: string; icon?: string; deliveryAccess?: DeliveryAccess },
  ) => req<void>("PATCH", `/content-types/${slug}`, body),

  createField: (
    slug: string,
    body: { key: string; label: string; type: FieldType; validation?: object; config?: object },
  ) => req<Field>("POST", `/content-types/${slug}/fields`, body),
  updateField: (id: string, body: { label?: string; validation?: object; config?: object }) =>
    req<void>("PATCH", `/fields/${id}`, body),
  deleteField: (id: string) => req<void>("DELETE", `/fields/${id}`),
  reorderFields: (slug: string, order: string[]) =>
    req<void>("PATCH", `/content-types/${slug}/fields/reorder`, { order }),

  listRoles: () => req<{ data: Role[] }>("GET", "/roles").then((r) => r.data),
  createRole: (name: string) => req<Role>("POST", "/roles", { name, rules: {} }),
  updateRole: (name: string, rules: Rules) => req<void>("PATCH", `/roles/${name}`, rules),
  listUsers: () => req<{ data: AdminUser[] }>("GET", "/users").then((r) => r.data),
  createUser: (email: string, password: string, role: string) =>
    req<{ id: string; email: string }>("POST", "/users", { email, password, role }),
  updateUser: (id: string, body: { role?: string; password?: string }) =>
    req<void>("PATCH", `/users/${id}`, body),
  deleteUser: (id: string) => req<void>("DELETE", `/users/${id}`),

  listEntries: (slug: string) => req<EntryList>("GET", `/entries/${slug}`),
  getEntry: (slug: string, id: string) => req<Entry>("GET", `/entries/${slug}/${id}`),
  createEntry: (slug: string, body: Record<string, unknown>) =>
    req<Entry>("POST", `/entries/${slug}`, body),
  updateEntry: (slug: string, id: string, body: Record<string, unknown>) =>
    req<Entry>("PATCH", `/entries/${slug}/${id}`, body),
  deleteEntry: (slug: string, id: string) => req<void>("DELETE", `/entries/${slug}/${id}`),

  listMedia: () => req<{ data: Media[] }>("GET", "/media").then((r) => r.data),
  uploadMedia: async (file: File): Promise<Media> => {
    const headers: Record<string, string> = {};
    const token = getToken();
    if (token) headers["Authorization"] = `Bearer ${token}`;
    const fd = new FormData();
    fd.append("file", file);
    const res = await fetch("/admin/media", { method: "POST", headers, body: fd });
    if (res.status === 401 && typeof window !== "undefined") {
      clearToken();
      window.location.href = "/login";
    }
    const json = await res.json().catch(() => null);
    if (!res.ok) throw new ApiError(res.status, json?.error ?? "Gagal mengunggah");
    return json as Media;
  },
  deleteMedia: (id: string) => req<void>("DELETE", `/media/${id}`),

  // Branding — admin reads/writes via Management API; the public copy (login
  // screen, API consumers) is served unauthenticated by the Delivery API.
  getBranding: () => req<Branding>("GET", "/settings"),
  updateBranding: (body: Branding) => req<Branding>("PATCH", "/settings", body),
  publicBranding: async (): Promise<Branding> => {
    const res = await fetch("/api/branding", { cache: "no-store" });
    if (!res.ok) throw new ApiError(res.status, "Gagal memuat branding");
    return (await res.json()) as Branding;
  },

  listTokens: () => req<{ data: ApiToken[] }>("GET", "/tokens").then((r) => r.data),
  createToken: (name: string) =>
    req<{ token: string; meta: ApiToken }>("POST", "/tokens", { name }),
  revokeToken: (id: string) => req<void>("DELETE", `/tokens/${id}`),

  listVersions: (slug: string, id: string) =>
    req<{ data: Version[] }>("GET", `/entries/${slug}/${id}/versions`).then((r) => r.data),
  revertEntry: (slug: string, id: string, versionId: string) =>
    req<Entry>("POST", `/entries/${slug}/${id}/revert/${versionId}`),
};
