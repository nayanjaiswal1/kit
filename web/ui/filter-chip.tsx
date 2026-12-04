"use client";

import Link from "next/link";
import { Check, ChevronDown } from "lucide-react";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from "./dropdown-menu";
import { filterChipClass } from "../lib/filter-chip-class";
import { cn } from "../lib/utils";

export interface FilterOption {
  label: string;
  href: string;
  active: boolean;
}

interface FilterChipProps {
  label: string;
  options: FilterOption[];
  filtered: boolean;
  showValue?: boolean;
  onSelect?: (label: string) => void;
}

const capitalize = (text: string) => text.charAt(0).toUpperCase() + text.slice(1);

export function FilterChip({ label, options, filtered, showValue = filtered, onSelect }: FilterChipProps) {
  const current = options.find((o) => o.active);
  return (
    <DropdownMenu>
      <DropdownMenuTrigger className={cn(filterChipClass(filtered), "group")}>
        {showValue && current ? `${label}: ${capitalize(current.label)}` : label}
        <ChevronDown
          aria-hidden
          className="h-4 w-4 opacity-70 transition-transform duration-fast group-data-[state=open]:rotate-180"
        />
      </DropdownMenuTrigger>
      <DropdownMenuContent align="start" className="min-w-44 p-1.5">
        {options.map((o) => (
          <DropdownMenuItem
            asChild
            className={cn("min-h-9 px-3 text-sm", o.active ? "font-medium text-primary" : "text-foreground")}
            key={o.label}
          >
            <Link aria-current={o.active ? "true" : undefined} href={o.href} replace scroll={false} onClick={() => onSelect?.(o.label)}>
              <span className="flex-1">{capitalize(o.label)}</span>
              {o.active && <Check aria-hidden className="ml-3 h-4 w-4 text-primary" />}
            </Link>
          </DropdownMenuItem>
        ))}
      </DropdownMenuContent>
    </DropdownMenu>
  );
}
