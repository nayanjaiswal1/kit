import Link from "next/link";
import type { CSSProperties } from "react";
import type { LucideIcon } from "lucide-react";
import { Button } from "./button";
import { cn } from "../lib/utils";

export interface SegmentedOption<T extends string> {
  value: T;
  label: string;
  icon?: LucideIcon;
  href?: string;
}

interface SegmentedProps<T extends string> {
  options: readonly SegmentedOption<T>[];
  value: T;
  ariaLabel: string;
  onChange?: (value: T) => void;
  showLabels?: boolean;
  itemWidth?: string;
  className?: string;
}

const LABEL_WIDTH = "6.5rem";

export function Segmented<T extends string>({ options, value, ariaLabel, onChange, showLabels, itemWidth, className }: SegmentedProps<T>) {
  const activeIndex = Math.max(options.findIndex((o) => o.value === value), 0);
  const width = itemWidth ?? (showLabels ? LABEL_WIDTH : undefined);
  const size = width ? { width } : undefined;
  return (
    // eslint-disable-next-line jsx-a11y/prefer-tag-over-role -- segmented switch over links/buttons; not a form fieldset, so native tags would change the look
    <div aria-label={ariaLabel} className={cn("segmented", className)} role="group">
      <span aria-hidden className="segmented-pill" style={{ "--i": activeIndex, ...size } as CSSProperties} />
      {options.map((o) => {
        const Icon = o.icon;
        const common = {
          "aria-label": showLabels ? undefined : o.label,
          "aria-pressed": o.value === value,
          className: cn("segmented-item", showLabels && "shrink-0 gap-1.5 whitespace-nowrap px-3 text-sm font-medium"),
          style: size,
          onClick: onChange && (() => onChange(o.value)),
          title: showLabels ? undefined : o.label,
        };
        const content = (
          <>
            {Icon && <Icon aria-hidden className="h-4 w-4" />}
            {showLabels && o.label}
          </>
        );
        return o.href ? (
          <Link {...common} href={o.href} key={o.value} replace scroll={false}>
            {content}
          </Link>
        ) : (
          <Button {...common} key={o.value} type="button" variant="unstyled">
            {content}
          </Button>
        );
      })}
    </div>
  );
}
