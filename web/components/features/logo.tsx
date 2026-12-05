import { cn } from "@/lib/utils";

/**
 * Agent Abroad wordmark: gradient mark + name. Names are never translated.
 * compact hides the name below 640px (header with the mode toggle); screen readers still get it.
 */
export function Logo({ className, compact }: { className?: string; compact?: boolean }) {
  return (
    <span className={cn("inline-flex items-center gap-2 font-semibold tracking-tight whitespace-nowrap", className)}>
      <span
        aria-hidden
        className="grid size-7 place-items-center rounded-lg bg-linear-to-br from-primary to-highlight text-[0.8rem] font-bold text-primary-foreground shadow-[0_0_24px_-4px_var(--primary)]"
      >
        A
      </span>
      <span className={cn(compact && "max-sm:sr-only")}>Agent Abroad</span>
    </span>
  );
}
