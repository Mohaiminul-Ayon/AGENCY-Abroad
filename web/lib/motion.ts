import type { Transition, Variants } from "motion/react";

// Single source of truth for motion (design.md §4). Components import from here; no inline numbers.

/** Seconds. micro: hovers/taps · standard: entrances · large: layout/shared elements. */
export const duration = { micro: 0.15, standard: 0.25, large: 0.4 } as const;

export const ease = {
  out: [0.16, 1, 0.3, 1],
  inOut: [0.65, 0, 0.35, 1],
} as const satisfies Record<string, Transition["ease"]>;

export const spring = {
  tap: { type: "spring", stiffness: 400, damping: 30 },
  layout: { type: "spring", stiffness: 300, damping: 32 },
} as const satisfies Record<string, Transition>;

/** 40–60ms between items; only the first `max` items animate. */
export const stagger = { list: 0.05, max: 8 } as const;

/** Delay for the i-th list item, capped so long lists never wait. */
export function staggerDelay(i: number): number {
  return Math.min(i, stagger.max) * stagger.list;
}

export const fadeUp: Variants = {
  hidden: { opacity: 0, y: 8 },
  show: { opacity: 1, y: 0, transition: { duration: duration.standard, ease: ease.out } },
};

export const container: Variants = {
  hidden: {},
  show: { transition: { staggerChildren: stagger.list } },
};

export const tap = { whileTap: { scale: 0.97 }, transition: spring.tap } as const;
