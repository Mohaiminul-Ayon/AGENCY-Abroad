"use client";

import { m } from "motion/react";
import { useLocale, useTranslations } from "next-intl";
import { useRouter } from "next/navigation";
import { useTransition } from "react";
import { setLocale } from "@/app/actions";
import { spring } from "@/lib/motion";
import { cn } from "@/lib/utils";

const OPTIONS = [
  { value: "en", label: "EN" },
  { value: "bn", label: "বাং" },
] as const;

/** Segmented EN | বাং switch; the active pill slides with a shared layoutId. */
export function LanguageSwitch({ className }: { className?: string }) {
  const t = useTranslations("header");
  const locale = useLocale();
  const router = useRouter();
  const [pending, startTransition] = useTransition();

  return (
    <div
      role="radiogroup"
      aria-label={t("language")}
      className={cn("relative inline-flex rounded-full border bg-card/60 p-0.5 backdrop-blur", pending && "opacity-70", className)}
    >
      {OPTIONS.map((o) => {
        const active = o.value === locale;
        return (
          <button
            key={o.value}
            role="radio"
            aria-checked={active}
            onClick={() =>
              startTransition(async () => {
                await setLocale(o.value);
                router.refresh();
              })
            }
            className="relative z-10 h-8 min-w-11 rounded-full px-3 text-xs font-medium text-muted-foreground transition-colors focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none aria-checked:text-foreground"
          >
            {active && (
              <m.span layoutId="lang-pill" transition={spring.layout} className="absolute inset-0 -z-10 rounded-full bg-muted" />
            )}
            {o.label}
          </button>
        );
      })}
    </div>
  );
}
