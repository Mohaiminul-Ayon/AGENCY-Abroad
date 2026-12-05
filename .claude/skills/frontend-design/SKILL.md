---
name: frontend-design
description: Use for any UI work in /web — screens, components, animation, theming, i18n strings — following design.md (shadcn, Magic UI, Motion, dnd-kit).
---

# Frontend design

Read `design.md` first. This is Next.js 16: read `web/node_modules/next/dist/docs/` before using an API you're unsure of (middleware is `proxy.ts`; `<ViewTransition>` ships with React 19.3).

## Building a screen
1. Server Component page; `"use client"` only for state, effects, animation.
2. Data: TanStack Query + functions from `lib/api/client.ts` (Zod-validated). Optimistic updates for favourite/status/checklist changes.
3. Design every state: loading = `Skeleton` matching the final layout; empty = icon + one sentence + one action; error = message + retry.
4. Base components: `pnpm dlx shadcn@latest add <name>` → `components/ui`. Magic UI: `pnpm dlx shadcn@latest add @magicui/<name>`, then move the file to `components/magicui`. **Max one Magic UI highlight per screen.**
5. Feature components live in `components/features/<area>/`.

## Motion
- Import timings from `lib/motion.ts` (`duration`, `ease`, `spring`, `fadeUp`, `container`, `tap`, `staggerDelay`). No inline numbers.
- Use `m.*` components (the app runs inside `LazyMotion` + `MotionConfig reducedMotion="user"`). Hide purely decorative loops (e.g. BorderBeam) when `useReducedMotion()` is true.
- Animate `transform`/`opacity` only. Shared elements: `layoutId` or `<ViewTransition name=…>`.

## Tokens
- Colors via Tailwind tokens: `bg-card`, `text-muted-foreground`, `text-success`, `text-warning`, `text-destructive`, `bg-highlight` (teal brand), `text-phd`, `text-ms`. Never raw hex in components.
- Never color alone: pair with an icon + label. Numbers/deadlines use the `tabular` class (+ `font-mono` for countdowns).
- Tap targets ≥ 44px (`h-11`/`size-11`).

## i18n
- No hard-coded strings: add keys to **both** `messages/en.json` and `messages/bn.json` (a Vitest test fails on mismatched keys or `{placeholders}`).
- Never translate names, emails, URLs, dates or amounts.

## Verify
`pnpm typecheck && pnpm lint && pnpm test && pnpm build`, then check 375px, dark + light, en + bn (`SCREENSHOTS=1 pnpm test:e2e` writes screenshots to `test-results/`).
