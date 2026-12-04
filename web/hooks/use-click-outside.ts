"use client"

import { useEffect, useRef } from "react"

export function useClickOutside<T extends HTMLElement>(onOutsideClick: () => void) {
  const ref = useRef<T>(null)
  const onOutsideClickRef = useRef(onOutsideClick)

  useEffect(() => {
    onOutsideClickRef.current = onOutsideClick
  })

  useEffect(() => {
    function onPointerDown(e: PointerEvent) {
      if (ref.current && !ref.current.contains(e.target as Node)) {
        onOutsideClickRef.current()
      }
    }
    document.addEventListener("pointerdown", onPointerDown)
    return () => document.removeEventListener("pointerdown", onPointerDown)
  }, [])

  return ref
}
