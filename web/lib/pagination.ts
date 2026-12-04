export interface Page<T> {
  items: T[];
  next_cursor?: string;
}

export function entriesToPage<T>(envelope: { entries?: T[] | null; next_cursor?: string }): Page<T> {
  return { items: envelope.entries ?? [], next_cursor: envelope.next_cursor };
}

export const OFFSET_PAGE_SIZE = 100;

export function offsetPage<T>(items: T[], offset = 0): Page<T> {
  return { items, next_cursor: items.length === OFFSET_PAGE_SIZE ? String(offset + items.length) : undefined };
}

const MAX_PAGE_LIMIT = 200;

export function withCursor(path: string, cursor?: string): string {
  if (!cursor) return path;
  return `${path}${path.includes("?") ? "&" : "?"}cursor=${encodeURIComponent(cursor)}`;
}

export async function fetchAllPages<T>(get: (path: string) => Promise<Page<T>>, path: string): Promise<T[]> {
  const sep = path.includes("?") ? "&" : "?";
  const items: T[] = [];
  let cursor: string | undefined;
  do {
    const page = await get(withCursor(`${path}${sep}limit=${MAX_PAGE_LIMIT}`, cursor));
    items.push(...page.items);
    cursor = page.next_cursor;
  } while (cursor);
  return items;
}
