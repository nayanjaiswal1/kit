"use client";

import { useEffect, useState } from "react";

export type PageTheme = "light" | "dark";

const DARK_QUERY = "(prefers-color-scheme: dark)";

export function pageTheme(): PageTheme {
  const html = document.documentElement;
  const set = html.dataset.theme ?? (html.classList.contains("dark") ? "dark" : html.classList.contains("light") ? "light" : "");
  if (set === "dark" || set === "light") return set;
  return window.matchMedia(DARK_QUERY).matches ? "dark" : "light";
}

export function usePageTheme(): PageTheme | undefined {
  const [theme, setTheme] = useState<PageTheme>();
  useEffect(() => {
    const update = () => setTheme(pageTheme());
    update();
    const attrs = new MutationObserver(update);
    attrs.observe(document.documentElement, { attributes: true, attributeFilter: ["class", "data-theme"] });
    const media = window.matchMedia(DARK_QUERY);
    media.addEventListener("change", update);
    return () => {
      attrs.disconnect();
      media.removeEventListener("change", update);
    };
  }, []);
  return theme;
}
