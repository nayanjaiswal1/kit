"use client";

import { Button } from "./button";

interface InfiniteSentinelProps {
  hasMore: boolean;
  loading: boolean;
  onVisible: () => void;
  label?: string;
}

export function InfiniteSentinel({ hasMore, loading, onVisible, label = "Load more" }: InfiniteSentinelProps) {
  if (!hasMore) return null;
  return (
    <div
      className="flex justify-center pt-4"
      ref={(el) => {
        if (!el || typeof IntersectionObserver === "undefined") return;
        const observer = new IntersectionObserver((entries) => entries[0]?.isIntersecting && onVisible(), {
          rootMargin: "400px",
        });
        observer.observe(el);
        return () => observer.disconnect();
      }}
    >
      <Button disabled={loading} variant="outline" onClick={onVisible}>
        {loading ? "Loading…" : label}
      </Button>
    </div>
  );
}
