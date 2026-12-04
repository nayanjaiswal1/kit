import { useEffect, useRef, useState } from "react"
import type { OnMount } from "@monaco-editor/react"
import { EditorEcho } from "../lib/editor-echo"

type MonacoInstance = Parameters<OnMount>[0]

export function useEditorValueSync(value: string, onChange?: (value: string) => void) {
  const [editor, setEditor] = useState<MonacoInstance | null>(null)
  const echo = useRef(new EditorEcho())
  const applying = useRef(false)

  useEffect(() => {
    if (!echo.current.isExternal(value) || !editor) return
    const model = editor.getModel()
    if (!model || model.getValue() === value) return
    applying.current = true
    editor.pushUndoStop()
    model.pushEditOperations([], [{ range: model.getFullModelRange(), text: value }], () => null)
    editor.pushUndoStop()
    applying.current = false
  }, [value, editor])

  const handleChange = (next: string | undefined) => {
    if (applying.current) return
    echo.current.typed(next ?? "")
    onChange?.(next ?? "")
  }

  return { onMount: setEditor, editor, handleChange }
}
