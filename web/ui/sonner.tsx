"use client";

import { useEffect, useState } from "react";
import { Toaster as Sonner, type ToasterProps } from "sonner";

function pageTheme(): ToasterProps["theme"] {
  const html = document.documentElement;
  const t = html.dataset.theme ?? (html.classList.contains("dark") ? "dark" : html.classList.contains("light") ? "light" : "");
  return t === "dark" || t === "light" ? t : "system";
}

export function Toaster(props: ToasterProps) {
  const [theme, setTheme] = useState<ToasterProps["theme"]>("system");
  useEffect(() => {
    setTheme(pageTheme());
    const watch = new MutationObserver(() => setTheme(pageTheme()));
    watch.observe(document.documentElement, { attributes: true, attributeFilter: ["class", "data-theme"] });
    return () => watch.disconnect();
  }, []);
  return <Sonner closeButton richColors className="toaster group" position="bottom-right" theme={theme} {...props} />;
}
