"use client";

import { LogOut, Moon, Sun } from "lucide-react";
import { useTranslations } from "next-intl";
import { useTheme } from "next-themes";
import { signOut } from "@/app/actions";
import { Button } from "@/components/ui/button";
import { LanguageSwitch } from "./language-switch";
import { Logo } from "./logo";

export function AppHeader() {
  const t = useTranslations("header");
  const { resolvedTheme, setTheme } = useTheme();

  return (
    <header className="sticky top-0 z-40 border-b bg-background/70 backdrop-blur-xl">
      <div className="mx-auto flex h-14 max-w-3xl items-center justify-between gap-3 px-4">
        <Logo />
        <div className="flex items-center gap-1.5">
          <LanguageSwitch />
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
          <form action={signOut}>
            <Button type="submit" variant="ghost" size="icon-lg" aria-label={t("signOut")} className="size-11 rounded-full">
              <LogOut className="size-5" aria-hidden />
            </Button>
          </form>
        </div>
      </div>
    </header>
  );
}
