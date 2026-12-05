"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { m } from "motion/react";
import { useTranslations } from "next-intl";
import { toast } from "sonner";
import { getProfile, setMode } from "@/lib/api/client";
import type { Mode, Profile } from "@/lib/api/schemas";
import { spring } from "@/lib/motion";
import { cn } from "@/lib/utils";

const OPTIONS = [
  { value: "phd", pill: "bg-phd/20", text: "text-phd" },
  { value: "ms", pill: "bg-ms/20", text: "text-ms" },
] as const;

/** PhD | Masters switch (PRD F3). Rendered only when the profile's degree_mode is "both". */
export function ModeToggle() {
  const t = useTranslations();
  const qc = useQueryClient();
  const profile = useQuery({ queryKey: ["profile"], queryFn: getProfile, retry: false });

  // Optimistic: the pill moves instantly; a failed request snaps it back.
  const change = useMutation({
    mutationFn: setMode,
    onMutate: async (mode: Mode) => {
      await qc.cancelQueries({ queryKey: ["profile"] });
      const prev = qc.getQueryData<Profile>(["profile"]);
      if (prev) qc.setQueryData<Profile>(["profile"], { ...prev, active_mode: mode });
      return { prev };
    },
    onError: (_err, _mode, ctx) => {
      if (ctx?.prev) qc.setQueryData(["profile"], ctx.prev);
      toast.error(t("profilePage.error"));
    },
    onSuccess: (p) => qc.setQueryData(["profile"], p),
  });

  if (profile.data?.degree_mode !== "both") return null;
  const active = profile.data.active_mode;

  return (
    <div role="radiogroup" aria-label={t("header.mode")} className="relative inline-flex rounded-full border bg-card/60 p-0.5">
      {OPTIONS.map((o) => (
        <button
          key={o.value}
          role="radio"
          aria-checked={active === o.value}
          onClick={() => active !== o.value && change.mutate(o.value)}
          className={cn(
            "relative z-10 h-9 min-w-11 rounded-full px-3 text-xs font-semibold text-muted-foreground transition-colors focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none",
            active === o.value && o.text,
          )}
        >
          {active === o.value && (
            <m.span layoutId="mode-pill" transition={spring.layout} className={cn("absolute inset-0 -z-10 rounded-full", o.pill)} />
          )}
          {t(`fields.${o.value}`)}
        </button>
      ))}
    </div>
  );
}
