import { cn } from "../lib/utils";

interface IllustrationProps {
  className?: string;
}

const SVG_CLASS = "h-auto w-48";

function Sparkle({ x, y, size }: { x: number; y: number; size: number }) {
  return (
    <path
      className="fill-primary/40"
      d={`M${x} ${y - size} Q${x} ${y} ${x + size} ${y} Q${x} ${y} ${x} ${y + size} Q${x} ${y} ${x - size} ${y} Q${x} ${y} ${x} ${y - size}Z`}
    />
  );
}

export function NotFoundIllustration({ className }: IllustrationProps) {
  return (
    <svg aria-hidden className={cn(SVG_CLASS, className)} fill="none" viewBox="0 0 200 140">
      <ellipse className="fill-muted" cx="100" cy="124" rx="76" ry="9" />
      <path
        className="stroke-muted-foreground/50"
        d="M16 114 C56 114 44 92 84 92 S128 102 148 90"
        strokeDasharray="1 9"
        strokeLinecap="round"
        strokeWidth="3"
      />
      <ellipse className="fill-primary/15" cx="150" cy="88" rx="12" ry="4" />
      <path
        className="fill-primary"
        d="M150 14 a26 26 0 0 1 26 26 c0 18-26 46-26 46 s-26-28-26-46 a26 26 0 0 1 26-26z"
      />
      <circle className="fill-card" cx="150" cy="40" r="14" />
      <text className="fill-primary" fontSize="20" fontWeight="700" textAnchor="middle" x="150" y="47">
        ?
      </text>
      <Sparkle size={6} x={38} y={52} />
      <Sparkle size={4} x={64} y={30} />
      <Sparkle size={5} x={104} y={46} />
    </svg>
  );
}

export function ErrorIllustration({ className }: IllustrationProps) {
  return (
    <svg aria-hidden className={cn(SVG_CLASS, className)} fill="none" viewBox="0 0 200 140">
      <ellipse className="fill-muted" cx="100" cy="124" rx="76" ry="9" />
      <path
        className="fill-destructive/10 stroke-destructive"
        d="M100 16 L154 108 Q158 116 148 116 H52 Q42 116 46 108 Z"
        strokeLinejoin="round"
        strokeWidth="5"
      />
      <path className="stroke-destructive" d="M100 52 V80" strokeLinecap="round" strokeWidth="7" />
      <circle className="fill-destructive" cx="100" cy="97" r="4.500" />
      <Sparkle size={6} x={30} y={56} />
      <Sparkle size={4} x={54} y={28} />
      <Sparkle size={6} x={170} y={50} />
      <Sparkle size={4} x={148} y={24} />
    </svg>
  );
}
