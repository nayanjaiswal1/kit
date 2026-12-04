import type { ReactNode } from "react";
import type { LucideIcon } from "lucide-react";
import { Badge } from "./badge";
import { cn } from "../lib/utils";

interface MetaChipProps {
  icon?: LucideIcon;
  className?: string;
  children: ReactNode;
}

export function MetaChip({ icon: Icon, className, children }: MetaChipProps) {
  return (
    <Badge className={cn("gap-1.5 px-2.5 py-1 text-sm font-normal text-muted-foreground", className)} variant="outline">
      {Icon && <Icon aria-hidden className="h-3.5 w-3.5 shrink-0" />}
      {children}
    </Badge>
  );
}
