import {
  Calendar,
  FileText,
  Film,
  Folder,
  Image,
  LayoutGrid,
  type LucideIcon,
  Newspaper,
  Package,
  ShoppingCart,
  Star,
  Tag,
  User,
} from "lucide-react";

// Curated content-type icons. The stored `icon` value is one of these names
// (a lucide icon name), not an emoji.
export const CT_ICONS: Record<string, LucideIcon> = {
  Folder,
  FileText,
  Newspaper,
  ShoppingCart,
  Tag,
  Package,
  Image,
  Film,
  User,
  Calendar,
  Star,
  LayoutGrid,
};

export const CT_ICON_NAMES = Object.keys(CT_ICONS);

export function CtIcon({ name, className }: { name?: string; className?: string }) {
  const Icon = (name && CT_ICONS[name]) || Folder;
  return <Icon className={className} strokeWidth={2} />;
}
