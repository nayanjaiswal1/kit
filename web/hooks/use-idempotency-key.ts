"use client";

import { useRef } from "react";

export function useIdempotencyKey(): <T>(request: (key: string) => Promise<T>) => Promise<T> {
  const ref = useRef<string | null>(null);
  return async (request) => {
    const key = (ref.current ??= crypto.randomUUID());
    try {
      return await request(key);
    } finally {
      ref.current = null;
    }
  };
}
