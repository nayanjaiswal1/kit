"use client"

import { useEffect, useRef } from "react"

export function useKeyboardShortcut(
  enabled: boolean,
  matches: (e: KeyboardEvent) => boolean,
  onTrigger: (e: KeyboardEvent) => void,
  capture = false,
) {
  const matchesRef = useRef(matches)
  const onTriggerRef = useRef(onTrigger)

  useEffect(() => {
    matchesRef.current = matches
    onTriggerRef.current = onTrigger
  })

  useEffect(() => {
    if (!enabled) return

    function onKeyDown(e: KeyboardEvent) {
      if (!matchesRef.current(e)) return
      e.preventDefault()
      if (capture) e.stopPropagation()
      onTriggerRef.current(e)
    }

    window.addEventListener("keydown", onKeyDown, capture)
    return () => window.removeEventListener("keydown", onKeyDown, capture)
  }, [enabled, capture])
}

export const isSaveCombo = (e: KeyboardEvent): boolean =>
  (e.ctrlKey || e.metaKey) && e.key.toLowerCase() === "s"

export const isRunCombo = (e: KeyboardEvent): boolean =>
  (e.ctrlKey || e.metaKey) && e.key === "Enter"
