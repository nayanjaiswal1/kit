"use client";

import * as React from "react";
import { useRouter } from "next/navigation";

interface RefreshPollerProps {
  active: boolean;
  intervalMs?: number;
}

export function RefreshPoller({ active, intervalMs = 5_000 }: RefreshPollerProps) {
  const router = useRouter();

  React.useEffect(() => {
    if (!active) return;
    const id = setInterval(() => {
      if (document.visibilityState === "visible") router.refresh();
    }, intervalMs);
    return () => clearInterval(id);
  }, [active, intervalMs, router]);

  return null;
}
