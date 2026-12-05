# design.md — Agent Abroad UI/UX Design System

Rules for every UI in Agent Abroad. Built with **shadcn/ui** (base), **Magic UI** (highlights), **Motion** (`motion/react`, formerly Framer Motion) as the **only** animation system (micro-interactions, layout, shared-element and scroll-linked), and **dnd-kit** for drag-and-drop, on **Tailwind CSS**.

Quality bar: feel as fast and calm as Linear, Raycast and the Vercel dashboard. Study them for spacing, density and keyboard-first use.

---

## 1. Design principles

1. **Clarity over decoration.** Deadlines, money and match scores must be readable at a glance.
2. **Calm, focused, hopeful.** Applying abroad is stressful; the UI should feel organized and encouraging, not noisy.
3. **Mobile-first, desktop-complete.** Design at 375px first, then give desktop (≥1024px) its own layout: sidebar, multi-column content, split screens. Never ship a stretched phone column. The app is an installable PWA (desktop window + home-screen app). Playwright runs every test at phone (Pixel 7) and desktop (1440×900) widths.
4. **Motion with purpose.** Animate to show change, hierarchy or feedback, never just to impress.
5. **Bilingual by default.** Every layout must work in বাংলা and English (Bangla text is taller/longer).
6. **Trust signals everywhere.** Source link, "last verified", confidence badge.

---

## 2. Tokens

### Color (CSS variables, shadcn convention, dark mode default)

| Token | Purpose | Dark | Light |
|---|---|---|---|
| `--background` | App background | `#0B0D12` | `#FAFAFB` |
| `--card` | Cards | `#12151C` | `#FFFFFF` |
| `--foreground` | Main text | `#E8EAF0` | `#0F1115` |
| `--muted-foreground` | Secondary text | `#8A90A2` | `#5B6172` |
| `--primary` | Brand (actions, focus). Text on it: dark `#0B0D12` in dark mode (white fails AA) | `#6C7BFF` (indigo) | `#4F5BEB` |
| `--highlight` | Brand highlights (teal). shadcn's `--accent` stays a subtle hover surface | `#22D3B6` | `#0EA5A0` |
| `--success` | Free / eligible / positive | `#22C55E` | `#16A34A` |
| `--warning` | Conditional / unclear / soon | `#F5B83D` | `#D97706` |
| `--destructive` | None / expired / negative | `#F05252` | `#DC2626` |
| `--phd` | PhD mode tag | `#6C7BFF` 🔵 | |
| `--ms` | Masters mode tag | `#A78BFA` 🟣 | |
| `--border` | Borders | `#1F2430` | `#E6E8EE` |

- Never use color alone for meaning: always pair it with an icon or label (✅ ⚠️ ❌).
- Contrast: WCAG AA minimum (4.5:1 body text).

### Typography
- **English:** Geist Sans (or Inter). **Bangla:** Hind Siliguri (or Noto Sans Bengali). Load via `next/font`.
- **Numbers / deadlines / scores:** tabular numbers (`font-variant-numeric: tabular-nums`), Geist Mono for countdowns.
- Scale: `text-xs 12` · `sm 14` · `base 16` · `lg 18` · `xl 20` · `2xl 24` · `3xl 30`.
- Bangla line-height ≥ 1.6. Never use all-caps in Bangla.

### Spacing, radius, shadow
- 4px grid (Tailwind default). Card padding `p-4` (mobile) / `p-5` (desktop).
- Radius: `--radius: 0.875rem` (cards `rounded-2xl`, buttons `rounded-xl`, badges `rounded-full`).
- Shadows: subtle in light mode; in dark mode use borders + a faint glow instead of shadows.

### Icons
- **lucide-react** only. 16px inline, 20px buttons, 24px nav.

---

## 3. Library roles (who does what)

| Library | Use for | Don't use for |
|---|---|---|
| **shadcn/ui** | All base components: Button, Card, Badge, Tabs, Dialog, Sheet, Drawer, Command, Form, Input, Select, Table, Tooltip, Toast (Sonner), Skeleton, Progress, ScrollArea, Toggle Group | — (default choice) |
| **Magic UI** | A few "delight" moments: `NumberTicker` (savings, match %), `AnimatedList` (new feed items), `BorderBeam` (top-match card), `ShimmerButton` (primary CTA in onboarding), `Confetti` (positive reply / acceptance), `AnimatedCircularProgressBar` (match score), `BlurFade` (section entrance) | Everyday components, data tables, forms |
| **Motion** (`motion/react`) | All animation: hover/tap, layout animations (`layout`, `AnimatePresence`), shared-element transitions (`layoutId`), favourite heart pop, card expand (requirements), tab/mode switch, toast/chat message entrance, scroll-linked roadmap line (`useScroll` + `useTransform`), onboarding intro | Drag-and-drop logic (use dnd-kit) |
| **dnd-kit** (`@dnd-kit/core`, `@dnd-kit/sortable`) | Favourites kanban: drag cards within and **between** columns, keyboard + touch sensors, accessible announcements | Animation (Motion handles the `layout` animation of dropped cards) |

**Budget rule:** max **one Magic UI highlight per screen** and **one scroll-linked or timeline sequence per page**. If in doubt, leave it out.

Install notes:
- shadcn: `pnpm dlx shadcn@latest init`, then `add` components as needed.
- Magic UI components are added through the shadcn registry (see magicui.design docs); they live in `/components/magicui`.
- Motion: `pnpm add motion` → `import { motion, AnimatePresence } from "motion/react"`.
- dnd-kit: `pnpm add @dnd-kit/core @dnd-kit/sortable @dnd-kit/utilities`.
- No GSAP: Motion covers scroll-linked and timeline animation, so we keep one animation system (smaller bundle, no conflicts). Motion's `Reorder` is single-axis only; never use it for the multi-column board.

---

## 4. Motion rules

- **One source of truth:** every duration, easing, spring and stagger lives in `web/lib/motion.ts` (e.g. `spring.tap`, `duration.micro`, `stagger.list`, plus shared `variants` such as `fadeUp`). Components import from it; no inline magic numbers.
- **Durations:** micro 120–180ms · standard 200–300ms · large/layout 350–500ms. Nothing over 600ms except the roadmap scroll sequence.
- **Easing:** Motion spring `{ type: "spring", stiffness: 400, damping: 30 }` for taps; `easeOut` for entrances; `easeInOut` for layout.
- **Stagger:** 40–60ms between list items, max 8 items animated (the rest appear instantly).
- **Reduced motion:** set `<MotionConfig reducedMotion="user">` once at the root and use `useReducedMotion()` for custom cases → disable transforms, keep opacity fades ≤ 150ms.
- Never animate layout-shifting properties on scroll; animate `transform` and `opacity` only.
- Animations must never block interaction or delay data.

### 4.1 Shared-element transitions (signature effect)
- Feed card → Detail page: the university name, title and match ring morph into the Detail sticky header. Use Motion `layoutId` (keyed by post id) within the same layout, or React `<ViewTransition>` across routes (built into React 19.3 / Next.js 16, no flag needed).
- Also: favourite card → Detail, professor row → email generator header, chat tool card → the item it created.
- Duration 350–450ms, `easeInOut`; falls back to a simple fade with reduced motion.

### 4.2 Perceived speed is part of the animation
- **Optimistic updates** for favourite, status change and checklist ticks (TanStack Query `onMutate` + rollback on error with a toast).
- **Prefetch** on hover/focus/viewport (`<Link prefetch>`, `queryClient.prefetchQuery`) so detail pages open instantly.
- **Stream** chat tokens; tool calls render as cards that change state in place (pending: "Searching professors…" shimmer → done: result card) using `layout` + `AnimatePresence mode="popLayout"`.
- Skeletons match the final layout so content swaps in without shifting.

---

## 5. Layout & navigation

```
┌─────────────────────────────────────────┐
│ Agent Abroad  [🔵 PhD | 🟣 Masters]  🔔 👤 │  ← toggle only if mode = both; language + sign-out live in Profile (👤)
├─────────────────────────────────────────┤
│ Today's tasks card                      │
│ Feed / screen content                   │
│                                         │
├─────────────────────────────────────────┤
│ 💬 Ask Agent Abroad… (always visible)   │
├─────────────────────────────────────────┤
│ 🏠 Feed  🎓 Scholarships  ❤️ Favs  📧 Tracker  👤 Profile │  ← mobile bottom nav
└─────────────────────────────────────────┘
```

- **Mobile:** bottom nav (5 items) + chat bar docked above it; the chat opens as a shadcn `Drawer`.
- **Desktop (≥1024px):** left sidebar nav, content center (max-w-3xl for feeds), chat as a right-side panel (`Sheet` or resizable column).
- **Mode toggle:** shadcn `ToggleGroup`, colored indicator animated with Motion `layoutId`.
- Command palette: shadcn `Command` (⌘K / Ctrl+K) mirrors chat tools for power use.

---

## 6. Key components (specs)

### 6.1 Feed card (`features/feed/post-card.tsx`)
```
[Mode tag] [Country flag] University · Lab           [Match 82% ◔]
Title (2 lines max)
💰 Full funding · 📅 Jan 15 (41 days) · Fee: Free ✅
[▼ Requirements to apply]
   • IELTS 6.5 ✅  • LOR ×2 ⚠️  • GRE not required
[❤️] [+ Roadmap] [✉️ Email professor] [↗ Source]   Verified 2d ago
```
- shadcn `Card`, `Badge`, `Collapsible` (Motion height animation).
- Deadline color: > 30 days muted · 8–30 warning · ≤ 7 destructive + pulse dot.
- Top-ranked card of the day gets a Magic UI `BorderBeam`.
- ❤️ uses a Motion scale pop (1 → 1.25 → 1) + haptic feel; optimistic update.
- New items enter with Magic UI `AnimatedList` (feed top only).

### 6.2 Scholarship card
- Coverage chips (Tuition / Stipend / Flight / Insurance).
- Mini horizontal **timeline** (steps with dates) using shadcn `Progress` + markers.
- "Covers N of your favourites" badge.

### 6.3 Waiver badge
- ✅ `Free` (success) · 🟡 `Waiver: request` (warning) · ❌ `$90` (muted) · ⚠️ `Unclear` (warning outline).
- Savings summary uses Magic UI `NumberTicker` (USD + BDT).

### 6.4 Favourites pipeline
- Mobile: segmented `Tabs` per status (long-press a card → move to a status via a `Drawer`). Desktop: kanban columns with **dnd-kit** (`DndContext` + one `SortableContext` per column, `DragOverlay` for the lifted card), Motion `layout` for cards settling into place.
- Keyboard drag (dnd-kit `KeyboardSensor`) and screen-reader announcements are required. Dropping into a column runs `update_status` optimistically.
- Card shows countdown + checklist progress (`Progress`).

### 6.5 Detail page
- Sticky header: university + program + deadline countdown. It is the target of the feed card's shared-element transition (§4.1).
- shadcn `Tabs` or anchored sections: Overview · Deadlines · Fee & Waiver · Requirements · Professors · Scholarships · Notes.
- **Professor row:** avatar initials, name, match `AnimatedCircularProgressBar` (small), latest paper link, grant/position badges, email (copy button), `Write email` button.

### 6.6 Email generator
- shadcn `Sheet` (desktop) / `Drawer` (mobile).
- Tone `ToggleGroup`, editable `Textarea` with live word count (target 150–200).
- Checklist above Send: "mentions a specific paper ✅", "under 200 words ✅", "correct name ✅".
- **Send** opens a confirm `AlertDialog` showing the recipient + subject. Never send on a single click.

### 6.7 Email tracker
- shadcn `Table` (desktop) / stacked cards (mobile).
- Status badges with color + icon. Follow-up due → warning row highlight.
- "Paste reply" → `Dialog` with `Textarea` → AI result card (classification + next action + reminder button).
- Positive reply → Magic UI `Confetti` (once).

### 6.8 Roadmap
- Vertical timeline; Motion `useScroll({ target })` + `useTransform` drives `scaleY` on the progress line as you scroll; milestones stagger in with `whileInView` (once).
- Done items: check animation (Motion). Overdue: destructive.

### 6.9 Chat bar & agent messages
- Input with mic button (optional) and send; placeholder rotates examples in the current language.
- Messages enter with Motion (y: 8 → 0, opacity).
- **Tool results render as rich cards** (e.g., "Added to favourites ✅ [Undo]"), not plain text.
- Confirmation requests render as cards with **Confirm / Cancel** buttons.
- Streaming text with a subtle cursor; a typing indicator while tools run ("Searching professors…").

### 6.10 Onboarding
- One question per screen, progress bar on top, big tap targets.
- Motion intro sequence (`useAnimate` timeline) on the first screen only (logo + tagline, ≤ 1.5s, skippable).
- Primary CTA: Magic UI `ShimmerButton`. Language picker first.

### 6.11 Health page (`/health`)
```
┌───────────────────────────────────────────────┐
│  Harness Health      [ 84 ]  Grade B   ▲ +3   │  ← AnimatedCircularProgressBar + NumberTicker
│  "Extraction accuracy dropped: 3 deadlines…"  │  ← top reasons
├───────────────────────────────────────────────┤
│ Extraction 88 │ Freshness 92 │ Match 79 │ Agent 81 │
│ Correctness 90 │ Reliability 95 │ Email 60 │ Budget 85 │  ← component cards, color by grade
├───────────────────────────────────────────────┤
│ 30-day trend (line chart, overall + selected) │
├───────────────────────────────────────────────┤
│ Tabs: Runs · Sources · Agent · LLM · Evals · Improvements │
│ Filterable table (date, status, component)    │
└───────────────────────────────────────────────┘
```
- Score colors: A/B success · C warning · D/F destructive (always with the letter grade).
- Component card click → drill-down: score history, top failing cases, related log rows.
- **Improvements tab:** timeline of L1/L2/L3 actions with before → after score; L2 items have **Roll back**; L3 items have **Copy for Claude Code** (diagnosis + failing examples + proposed fix) and **Mark done**.
- **Evals tab:** per-case expected vs actual diff (red/green), "Add to eval set" from reported items.
- Log tables: shadcn `Table` + `ScrollArea`, status badges, monospace timestamps, row expand for JSON details.
- Charts: one simple line chart (Recharts via shadcn charts); no animation beyond a short draw-in.
- Header score uses the page's one Magic UI highlight; nothing else animates on this page.

---

## 7. States

Every view must design:
- **Loading:** shadcn `Skeleton` matching the final layout (no spinners for lists).
- **Empty:** friendly illustration/icon + one sentence + one action ("No favourites yet → Browse feed").
- **Error:** what happened + retry + (if relevant) "source may be down".
- **Stale/unclear data:** ⚠️ badge with tooltip "Verify on the official page".

---

## 8. Accessibility

- All interactive elements keyboard reachable; visible focus ring (`ring-2 ring-primary`).
- Tap targets ≥ 44×44px.
- `aria-live="polite"` for chat responses and toasts.
- Icons that convey meaning have labels; decorative ones `aria-hidden`.
- Reduced motion respected everywhere (§4).

---

## 9. Bilingual rules

- Test every component with Bangla strings (≈ 30% longer, taller glyphs).
- Avoid fixed widths on text containers; allow wrapping.
- Dates: show localized format, but keep the ISO date in a tooltip. Numbers stay in Latin digits for deadlines and money (clarity), Bangla digits optional elsewhere.

---

## 10. Performance

- Lazy-load dnd-kit and heavy Magic UI components (`next/dynamic`); use Motion's `LazyMotion` + `m` components with `domAnimation` (load `domMax` only where `layout`/drag is needed) only on pages that use them.
- Animations: `transform`/`opacity` only; `will-change` sparingly.
- Images via `next/image`; university logos optional and cached.
- Lighthouse mobile ≥ 90 (Performance, Accessibility).

---

## 11. Do / Don't

| Do | Don't |
|---|---|
| Use shadcn first, then add Magic UI for one highlight | Stack multiple flashy effects on one screen |
| Pair color with icon + label | Use red/green alone |
| Show source + last verified on every fact | Hide where information came from |
| Keep deadline and money in big, tabular numbers | Bury deadlines in paragraphs |
| Animate feedback (save, send, status change) | Animate on every scroll or hover |
| Design empty/loading/error states | Leave blank screens |
