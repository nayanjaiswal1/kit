import { useMemo, useSyncExternalStore } from "react";

const READING_BAND = "-96px 0px -60% 0px";

function createStore(ids: string[]) {
  let active: string | null = ids[0] ?? null;
  const inBand = new Set<string>();
  const listeners = new Set<() => void>();
  let observer: IntersectionObserver | null = null;

  function start() {
    observer = new IntersectionObserver(
      (entries) => {
        for (const e of entries) {
          if (e.isIntersecting) inBand.add(e.target.id);
          else inBand.delete(e.target.id);
        }
        const next = ids.findLast((id) => inBand.has(id)) ?? active;
        if (next === active) return;
        active = next;
        listeners.forEach((l) => l());
      },
      { rootMargin: READING_BAND },
    );
    for (const id of ids) {
      const el = document.getElementById(id);
      if (el) observer.observe(el);
    }
  }

  return {
    subscribe: (listener: () => void) => {
      listeners.add(listener);
      if (listeners.size === 1) start();
      return () => {
        listeners.delete(listener);
        if (listeners.size === 0) observer?.disconnect();
      };
    },
    get: () => active,
  };
}

export function useActiveAnchor(ids: string[]): string | null {
  const key = ids.join("|");
  // eslint-disable-next-line react-hooks/exhaustive-deps -- `key` is the content of `ids`; a new array with the same ids keeps the store
  const store = useMemo(() => createStore(ids), [key]);
  return useSyncExternalStore(store.subscribe, store.get, () => null);
}
