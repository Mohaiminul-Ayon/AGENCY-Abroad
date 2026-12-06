"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { AnimatePresence, m } from "motion/react";
import { Loader2, RefreshCw, RotateCcw, Search, Users } from "lucide-react";
import { useRouter } from "next/navigation";
import { useLocale, useTranslations } from "next-intl";
import { useEffect, useState } from "react";
import { toast } from "sonner";
import { ProfessorRow } from "@/components/features/professors/professor-row";
import { Button } from "@/components/ui/button";
import { Skeleton } from "@/components/ui/skeleton";
import { ApiError, getProfile, listProfessors, refreshProfessors, undoLastAction, voteProfessor } from "@/lib/api/client";
import type { ProfessorMatch, Vote } from "@/lib/api/schemas";
import { container, fadeUp, tap } from "@/lib/motion";
import { countryName } from "@/lib/profile";
import { cn } from "@/lib/utils";

type ListData = { items: ProfessorMatch[]; needs_refresh: boolean };

export function ProfessorsView() {
  const t = useTranslations("professors");
  const locale = useLocale();
  const router = useRouter();
  const qc = useQueryClient();
  const [country, setCountry] = useState<string | undefined>();

  const profile = useQuery({ queryKey: ["profile"], queryFn: getProfile, retry: false });
  const listKey = ["professors", country ?? "all"];
  const list = useQuery({ queryKey: listKey, queryFn: () => listProfessors(country), retry: false });

  const noProfile = list.error instanceof ApiError && list.error.status === 404;
  useEffect(() => {
    if (noProfile) router.replace("/onboarding");
  }, [noProfile, router]);

  const refresh = useMutation({
    mutationFn: refreshProfessors,
    onSuccess: (res) => {
      toast.success(t("refreshed", { candidates: res.candidates, updated: res.updated }), {
        description: res.skipped_links > 0 ? t("skipped", { count: res.skipped_links }) : undefined,
      });
      void qc.invalidateQueries({ queryKey: ["professors"] });
    },
    onError: (err) =>
      toast.error(err instanceof ApiError && err.status === 503 ? t("disabled") : t("error"), {
        description: err instanceof ApiError && err.status !== 503 ? err.message : undefined,
      }),
  });

  // Optimistic vote: the button flips at once; a failure restores the list.
  const vote = useMutation({
    mutationFn: ({ id, kind }: { id: string; kind: Vote }) => voteProfessor(id, kind),
    onMutate: async ({ id, kind }) => {
      await qc.cancelQueries({ queryKey: listKey });
      const prev = qc.getQueryData<ListData>(listKey);
      if (prev) {
        qc.setQueryData<ListData>(listKey, {
          ...prev,
          items: prev.items.map((p) => (p.openalex_id === id ? { ...p, my_vote: kind === "none" ? null : kind } : p)),
        });
      }
      return { prev };
    },
    onError: (_e, _v, ctx) => {
      if (ctx?.prev) qc.setQueryData(listKey, ctx.prev);
      toast.error(t("error"));
    },
    onSuccess: (_d, { kind }) => {
      if (kind !== "none") {
        toast.success(t("voted"), {
          action: { label: t("undo"), onClick: () => void undoLastAction().then(() => qc.invalidateQueries({ queryKey: ["professors"] })) },
        });
      }
    },
    onSettled: () => qc.invalidateQueries({ queryKey: ["professors"] }),
  });

  const countries = profile.data?.countries ?? [];
  const data = list.data;
  const searching = refresh.isPending;

  return (
    <div className="mt-6 space-y-5">
      <div className="flex flex-wrap items-center justify-between gap-3">
        {countries.length > 1 ? (
          <div role="radiogroup" aria-label={t("allCountries")} className="flex flex-wrap gap-2">
            {[undefined, ...countries].map((c) => (
              <button
                key={c ?? "all"}
                role="radio"
                aria-checked={country === c}
                onClick={() => setCountry(c)}
                className={cn(
                  "h-9 rounded-full border px-3 text-sm transition-colors focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none",
                  country === c ? "border-primary/50 bg-primary/15 text-foreground" : "text-muted-foreground hover:text-foreground",
                )}
              >
                {c ? countryName(c, locale) : t("allCountries")}
              </button>
            ))}
          </div>
        ) : (
          <span />
        )}
        {data && !data.needs_refresh && (
          <Button variant="outline" onClick={() => refresh.mutate()} disabled={searching} className="h-11 rounded-xl sm:h-9">
            {searching ? <Loader2 className="animate-spin" aria-hidden /> : <RefreshCw aria-hidden />}
            {searching ? t("searching") : t("refresh")}
          </Button>
        )}
      </div>

      <AnimatePresence mode="wait" initial={false}>
        {list.isPending || noProfile || (searching && !data?.items.length) ? (
          <m.div key="loading" variants={fadeUp} initial="hidden" animate="show" exit="hidden" className="grid gap-4 xl:grid-cols-2" aria-busy>
            {searching && <p className="text-sm text-muted-foreground xl:col-span-2" aria-live="polite">{t("searching")}</p>}
            {Array.from({ length: 4 }, (_, i) => (
              <div key={i} className="space-y-3 rounded-2xl border p-5">
                <div className="flex gap-4">
                  <Skeleton className="size-16 rounded-full" />
                  <div className="flex-1 space-y-2">
                    <Skeleton className="h-5 w-48" />
                    <Skeleton className="h-4 w-64" />
                  </div>
                </div>
                <Skeleton className="h-16 w-full rounded-xl" />
              </div>
            ))}
          </m.div>
        ) : list.isError ? (
          <m.div key="error" variants={fadeUp} initial="hidden" animate="show" className="flex items-center justify-between gap-3 rounded-2xl border p-4 text-sm">
            <span className="text-destructive">{t("error")}</span>
            <Button size="sm" variant="outline" onClick={() => list.refetch()}>
              <RotateCcw aria-hidden /> {t("retry")}
            </Button>
          </m.div>
        ) : data?.needs_refresh ? (
          <m.div
            key="empty"
            variants={fadeUp}
            initial="hidden"
            animate="show"
            className="flex flex-col items-center gap-4 rounded-2xl border border-dashed px-6 py-14 text-center"
          >
            <span className="grid size-14 place-items-center rounded-2xl bg-primary/15 text-primary">
              <Users className="size-7" aria-hidden />
            </span>
            <div className="max-w-sm space-y-1">
              <p className="font-medium">{t("emptyTitle")}</p>
              <p className="text-sm text-muted-foreground">{t("emptyBody")}</p>
            </div>
            <m.div {...tap}>
              <Button onClick={() => refresh.mutate()} className="h-11 rounded-xl px-5">
                <Search aria-hidden /> {t("find")}
              </Button>
            </m.div>
          </m.div>
        ) : data && data.items.length === 0 ? (
          <m.p key="none" variants={fadeUp} initial="hidden" animate="show" className="rounded-2xl border border-dashed p-8 text-center text-sm text-muted-foreground">
            {t("noResults")}
          </m.p>
        ) : (
          <m.div key="list" variants={container} initial="hidden" animate="show" className="grid items-start gap-4 xl:grid-cols-2">
            {data?.items.map((p, i) => (
              <ProfessorRow
                key={p.openalex_id}
                prof={p}
                highlight={i === 0 && p.my_vote !== "down"}
                voting={vote.isPending}
                onVote={(kind) => vote.mutate({ id: p.openalex_id, kind })}
              />
            ))}
          </m.div>
        )}
      </AnimatePresence>
    </div>
  );
}
