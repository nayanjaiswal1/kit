"use client";

import { useState } from "react";
import { Button } from "./button";
import { cn } from "../lib/utils";

export function ExpandableText({ text, className }: { text: string; className?: string }) {
  const [open, setOpen] = useState(false);
  const [cut, setCut] = useState(false);

  return (
    <div className="flex flex-col items-start gap-1">
      <p
        className={cn(className, !open && "line-clamp-3")}
        ref={(el) => {
          if (el && !open) setCut(el.scrollHeight > el.clientHeight + 1);
        }}
      >
        {text}
      </p>
      {cut && (
        <Button
          aria-expanded={open}
          className="h-auto p-0 text-xs"
          type="button"
          variant="link"
          onClick={() => setOpen((v) => !v)}
        >
          {open ? "Show less" : "Show more"}
        </Button>
      )}
    </div>
  );
}
