"use client";

import { useEffect, useState, type RefObject } from "react";

export function useFullscreen(ref?: RefObject<HTMLElement | null>) {
  const [isFullscreen, setIsFullscreen] = useState(false);

  useEffect(() => {
    function handleChange() {
      setIsFullscreen(document.fullscreenElement === (ref ? ref.current : document.documentElement));
    }
    document.addEventListener("fullscreenchange", handleChange);
    return () => document.removeEventListener("fullscreenchange", handleChange);
  }, [ref]);

  function toggle() {
    const target = ref ? ref.current : document.documentElement;
    const request = document.fullscreenElement ? document.exitFullscreen() : target?.requestFullscreen?.();
    void request?.catch(() => undefined);
  }

  return { isFullscreen, toggle };
}
