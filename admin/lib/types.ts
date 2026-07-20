// Mirrors the Go models (internal/schema, internal/content).

export type FieldType =
  | "string"
  | "number"
  | "richtext"
  | "boolean"
  | "relation"
  | "media"
  | "dropdown"
  | "json";

export interface Field {
  id: string;
  key: string;
  label: string;
  type: FieldType;
  config?: Record<string, unknown>;
  validation?: Record<string, unknown>;
  sortOrder: number;
}

export type DeliveryAccess = "public" | "authenticated";

export interface ContentType {
  id: string;
  slug: string;
  name: string;
  icon?: string;
  isSingle: boolean;
  deliveryAccess: DeliveryAccess;
  config?: Record<string, unknown>;
  fields: Field[];
  createdAt: string;
  updatedAt: string;
}

export interface Branding {
  platformName: string;
  logoMediaId: string;
}

export interface ApiToken {
  id: string;
  name: string;
  createdAt: string;
  lastUsedAt?: string;
  revokedAt?: string;
}

export type Status = "draft" | "published";

export interface Entry {
  id: string;
  status: Status;
  data: Record<string, unknown>;
  relations?: Record<string, string[]>;
  createdAt: string;
  updatedAt: string;
  publishedAt?: string;
}

export interface Media {
  id: string;
  filename: string;
  mime: string;
  size: number;
  url: string;
  createdAt: string;
}

export interface Version {
  id: string;
  data: Record<string, unknown>;
  status: Status;
  createdBy?: string;
  createdAt: string;
}

export interface FieldError {
  field: string;
  message: string;
}

// Permission (Fase 5) — mirrors internal/permission.
export interface FieldPerm {
  read?: boolean;
  update?: boolean;
}

export interface ActionPerm {
  create: boolean;
  read: boolean;
  update: boolean;
  delete: boolean;
  publish: boolean;
  field_permissions?: Record<string, FieldPerm>;
  row_filter?: Record<string, string>;
}

export type Rules = Record<string, ActionPerm>;

export interface Role {
  id: string;
  name: string;
  rules: Rules;
}

export interface AdminUser {
  id: string;
  email: string;
  role: string;
}

export interface Me {
  userId: string;
  role: string;
  isAdmin: boolean;
  rules: Rules;
}
