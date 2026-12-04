import type * as React from "react";
import { cn } from "../lib/utils";

export function Card({
  className,
  as: Comp = "div",
  ...props
}: React.HTMLAttributes<HTMLElement> & { as?: "div" | "section" | "article" | "li" }) {
  return <Comp className={cn("card-base", className)} {...props} />;
}
