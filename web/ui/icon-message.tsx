import type { LucideIcon } from "lucide-react";
import { cn } from "../lib/utils";

const TONE_CLASSES: Record<string, string> = {
  neutral: "border-border bg-muted text-foreground",
  success: "border-border bg-muted text-foreground",
  destructive: "border-destructive/30 bg-destructive/10 text-destructive",
};

const ICON_TONE_CLASSES: Record<string, string> = {
  neutral: "text-muted-foreground",
  success: "text-primary",
  destructive: "text-destructive",
  ai: "text-ai",
};

const VARIANT_CLASSES: Record<string, string> = {
  card: "rounded-md border px-3 py-2.5",
  strip: "border-b px-4 py-2.5",
  plain: "",
};

const SIZE_CLASSES = {
  xs: { text: "text-xs", icon: "h-3.5 w-3.5" },
  sm: { text: "text-sm", icon: "h-4 w-4" },
  md: { text: "text-sm", icon: "h-5 w-5" },
} as const;

interface IconMessageProps {
  icon: LucideIcon;
  tone?: "neutral" | "success" | "destructive" | "ai";
  variant?: "card" | "strip" | "plain";
  size?: "xs" | "sm" | "md";
  role?: "alert" | "status";
  className?: string;
  iconClassName?: string;
  action?: React.ReactNode;
  children: React.ReactNode;
}

export function IconMessage({
  icon: Icon,
  tone = "neutral",
  variant = "card",
  size = "sm",
  role,
  className,
  iconClassName,
  action,
  children,
}: IconMessageProps) {
  return (
    <div
      className={cn(
        "flex items-start gap-2",
        VARIANT_CLASSES[variant],
        variant !== "plain" && TONE_CLASSES[tone],
        SIZE_CLASSES[size].text,
        className,
      )}
      role={role}
    >
      <Icon
        aria-hidden
        className={cn(SIZE_CLASSES[size].icon, "mt-0.5 shrink-0", ICON_TONE_CLASSES[tone], iconClassName)}
      />
      <div className="min-w-0 flex-1">{children}</div>
      {action && <div className="shrink-0">{action}</div>}
    </div>
  );
}
