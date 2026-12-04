"use client";

import { Toaster as Sonner, type ToasterProps } from "sonner";
import { usePageTheme } from "../hooks/use-page-theme";

export function Toaster(props: ToasterProps) {
  const theme = usePageTheme() ?? "system";
  return <Sonner closeButton richColors className="toaster group" position="bottom-right" theme={theme} {...props} />;
}
