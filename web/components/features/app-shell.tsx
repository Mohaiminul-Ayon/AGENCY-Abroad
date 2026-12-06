"use client";

import { m } from "motion/react";
import { GraduationCap, Heart, Home, Mail, Moon, Newspaper, Sun, UserRound, Users, type LucideIcon } from "lucide-react";
import Link from "next/link";
import { usePathname } from "next/navigation";
import { useTranslations } from "next-intl";
import { useTheme } from "next-themes";
import type { ReactNode } from "react";
import { Button } from "@/components/ui/button";
import { spring } from "@/lib/motion";
import { cn } from "@/lib/utils";
import { Logo } from "./logo";
import { ModeToggle } from "./mode-toggle";

type NavKey = "home" | "professors" | "feed" | "scholarships" | "favourites" | "tracker" | "profile";

// design.md §5. Items without href ship in later milestones and render as "Soon".
const NAV: { key: NavKey; icon: LucideIcon; href?: string }[] = [
  { key: "home", icon: Home, href: "/" },
  { key: "professors", icon: Users, href: "/professors" },
  { key: "feed", icon: Newspaper },
  { key: "scholarships", icon: GraduationCap },
  { key: "favourites", icon: Heart },
  { key: "tracker", icon: Mail },
  { key: "profile", icon: UserRound, href: "/profile" },
];

/**
 * Responsive app frame: left sidebar on desktop (≥1024px), bottom nav on phones (design.md §5).
 * The right-side chat panel joins in M6.
 */
export function AppShell({ children }: { children: ReactNode }) {
  return (
    <div className="min-h-dvh lg:grid lg:grid-cols-[15rem_1fr]">
      <Sidebar />
      <div className="flex min-w-0 flex-col">
        <TopBar />
        <main className="flex-1 px-4 pt-6 pb-28 sm:px-6 lg:px-10 lg:pt-8 lg:pb-12">{children}</main>
      </div>
      <BottomNav />
    </div>
  );
}

function useActive() {
  const path = usePathname();
  return (href?: string) => !!href && (href === "/" ? path === "/" : path.startsWith(href));
}

function Sidebar() {
  const t = useTranslations("nav");
  const isActive = useActive();
  return (
    <aside className="sticky top-0 hidden h-dvh flex-col gap-6 border-e bg-card/40 px-3 py-5 lg:flex">
      <Link href="/" className="rounded-lg px-3 focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none">
        <Logo />
      </Link>
      <nav aria-label={t("label")} className="flex flex-col gap-1">
        {NAV.map(({ key, icon: Icon, href }) => {
          const active = isActive(href);
          const body = (
            <>
              {active && (
                <m.span layoutId="sidebar-pill" transition={spring.layout} className="absolute inset-0 -z-10 rounded-xl bg-muted" />
              )}
              <Icon className="size-[18px]" aria-hidden />
              <span className="flex-1">{t(key)}</span>
              {!href && <span className="rounded-full border px-1.5 text-[10px] text-muted-foreground">{t("soon")}</span>}
            </>
          );
          const cls = cn(
            "relative z-0 flex h-10 items-center gap-3 rounded-xl px-3 text-sm transition-colors",
            active ? "font-medium text-foreground" : "text-muted-foreground",
          );
          return href ? (
            <Link key={key} href={href} aria-current={active ? "page" : undefined} className={cn(cls, "hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none")}>
              {body}
            </Link>
          ) : (
            <span key={key} aria-disabled className={cn(cls, "cursor-default opacity-60")}>
              {body}
            </span>
          );
        })}
      </nav>
    </aside>
  );
}

function ThemeButton() {
  const t = useTranslations("header");
  const { resolvedTheme, setTheme } = useTheme();
  return (
    <Button
      variant="ghost"
      size="icon-lg"
      aria-label={t("theme")}
      onClick={() => setTheme(resolvedTheme === "dark" ? "light" : "dark")}
      className="size-11 rounded-full"
    >
      <Sun className="hidden size-5 dark:block" aria-hidden />
      <Moon className="size-5 dark:hidden" aria-hidden />
    </Button>
  );
}

function TopBar() {
  return (
    <header className="sticky top-0 z-40 border-b bg-background/70 backdrop-blur-xl">
      <div className="flex h-14 items-center justify-between gap-2 px-4 sm:px-6 lg:justify-end lg:px-10">
        {/* The sidebar carries the logo on desktop. */}
        <Link href="/" className="rounded-lg focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none lg:hidden">
          <Logo compact />
        </Link>
        <div className="flex items-center gap-1">
          <ModeToggle />
          <ThemeButton />
        </div>
      </div>
    </header>
  );
}

function BottomNav() {
  const t = useTranslations("nav");
  const isActive = useActive();
  return (
    <nav
      aria-label={t("label")}
      className="fixed inset-x-0 bottom-0 z-40 border-t bg-background/85 pb-[env(safe-area-inset-bottom)] backdrop-blur-xl lg:hidden"
    >
      <ul className="mx-auto flex max-w-lg justify-around">
        {/* Phones show shipped screens only; "Soon" items live in the desktop sidebar. */}
        {NAV.filter((n) => n.href).map(({ key, icon: Icon, href }) => {
          const active = isActive(href);
          const body = (
            <>
              <Icon className={cn("size-5", active && "text-primary")} aria-hidden />
              <span className="max-w-full truncate px-0.5">{t(key)}</span>
            </>
          );
          const cls = "flex h-16 flex-col items-center justify-center gap-1 text-[10px]";
          return (
            <li key={key} className="flex-1">
              {href ? (
                <Link href={href} aria-current={active ? "page" : undefined} className={cn(cls, active ? "font-medium text-foreground" : "text-muted-foreground")}>
                  {body}
                </Link>
              ) : (
                <span aria-disabled title={t("soon")} className={cn(cls, "text-muted-foreground opacity-40")}>
                  {body}
                </span>
              )}
            </li>
          );
        })}
      </ul>
    </nav>
  );
}
