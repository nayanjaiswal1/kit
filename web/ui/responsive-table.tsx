"use client";

import type * as React from "react";
import { cn } from "../lib/utils";

interface ResponsiveTableProps {
  className?: string;
  children: React.ReactNode;
}

function labelCells(root: HTMLElement) {
  for (const table of root.querySelectorAll("table")) {
    const headRows = table.tHead?.rows;
    if (!headRows?.length) continue;
    const headers = Array.from(headRows[headRows.length - 1].cells, (c) => c.textContent?.trim() ?? "");
    for (const body of table.tBodies) {
      for (const row of body.rows) {
        if (row.cells.length !== headers.length) continue;
        Array.from(row.cells).forEach((cell, i) => {
          if (cell.getAttribute("data-label") !== headers[i]) cell.setAttribute("data-label", headers[i]);
        });
      }
    }
  }
}

const attach = (root: HTMLDivElement | null) => {
  if (!root) return;
  labelCells(root);
  const observer = new MutationObserver(() => labelCells(root));
  observer.observe(root, { childList: true, subtree: true });
  return () => observer.disconnect();
};

export function ResponsiveTable({ className, children }: ResponsiveTableProps) {
  return (
    <div className={cn("table-responsive table-cards", className)} ref={attach}>
      {children}
    </div>
  );
}
