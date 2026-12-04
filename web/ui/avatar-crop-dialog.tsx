"use client"

import { useMemo } from "react"
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "./dialog"
import { Button } from "./button"
import { Slider } from "./slider"
import { useImageCrop } from "../hooks/use-image-crop"

const VIEWPORT_SIZE = 288

interface Props {
  file: File | null
  onConfirm: (blob: Blob) => void | Promise<void>
  onCancel: () => void
}

export function AvatarCropDialog({ file, onConfirm, onCancel }: Props) {
  const src = useMemo(() => (file ? URL.createObjectURL(file) : null), [file])
  const { getCroppedBlob, handleImageLoad, handlePointerDown, handlePointerMove, handlePointerUp, handleZoomChange, imgRef, isReady, maxZoom, minZoom, zoom } = useImageCrop(VIEWPORT_SIZE)

  async function handleSave() {
    const blob = await getCroppedBlob()
    if (blob) await onConfirm(blob)
  }

  return (
    <Dialog
      open={file !== null}
      onOpenChange={(open) => {
        if (!open) onCancel()
      }}
    >
      <DialogContent className="modal-responsive sm:max-w-md" showClose={false}>
        <DialogHeader>
          <DialogTitle>Adjust your photo</DialogTitle>
          <DialogDescription>Drag to reposition. Use the slider to zoom.</DialogDescription>
        </DialogHeader>

        <div className="flex justify-center py-2">
          {src && (
            <div
              aria-label="Drag to reposition photo"
              className="relative h-72 w-72 max-w-full touch-none select-none overflow-hidden rounded-full border border-border bg-muted"
              onPointerDown={handlePointerDown}
              onPointerLeave={handlePointerUp}
              onPointerMove={handlePointerMove}
              onPointerUp={handlePointerUp}
            >
              {/* eslint-disable-next-line @next/next/no-img-element -- needs a raw <img> ref for direct style/canvas manipulation during drag; next/image's wrapper doesn't expose that */}
              <img
                alt="Crop preview"
                className="absolute left-1/2 top-1/2 max-w-none -translate-x-1/2 -translate-y-1/2 cursor-grab active:cursor-grabbing"
                draggable={false}
                ref={imgRef}
                src={src}
                onLoad={handleImageLoad}
              />
            </div>
          )}
        </div>

        <div className="flex items-center gap-3 px-1">
          <span className="text-xs text-muted-foreground">Zoom</span>
          <Slider
            aria-label="Zoom photo"
            disabled={!isReady}
            max={maxZoom}
            min={minZoom}
            step={0.01}
            value={[zoom]}
            onValueChange={handleZoomChange}
          />
        </div>

        <DialogFooter>
          <Button type="button" variant="outline" onClick={onCancel}>
            Cancel
          </Button>
          <Button disabled={!isReady} type="button" onClick={handleSave}>
            Save photo
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}
