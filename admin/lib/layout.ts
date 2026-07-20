import type { Field } from "./types";

// Fields are grouped into visual rows via config.row (a row-group index). Fields
// without a numeric row render on their own row. Order within/without follows
// sortOrder. A row holds at most 3 fields; width is derived from the count.
export function buildRows(fields: Field[]): Field[][] {
  const sorted = [...fields].sort((a, b) => a.sortOrder - b.sortOrder);
  const groups = new Map<string, Field[]>();
  const order: string[] = [];
  for (const f of sorted) {
    const r = f.config?.row;
    const key = typeof r === "number" ? `r${r}` : `s${f.id}`;
    if (!groups.has(key)) {
      groups.set(key, []);
      order.push(key);
    }
    groups.get(key)!.push(f);
  }
  return order.map((k) => groups.get(k)!);
}

export const MAX_PER_ROW = 3;

// Grid span for a field, given how many share its row (6-col grid, stacks on mobile).
export function spanClass(rowCount: number): string {
  return rowCount >= 3
    ? "col-span-6 sm:col-span-2"
    : rowCount === 2
      ? "col-span-6 sm:col-span-3"
      : "col-span-6";
}
