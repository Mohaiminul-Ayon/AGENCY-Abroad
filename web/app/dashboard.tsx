"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { AnimatePresence, m } from "motion/react";
import { CheckCircle2, RotateCcw, Sparkles, XCircle } from "lucide-react";
import { useTranslations } from "next-intl";
import { toast } from "sonner";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Skeleton } from "@/components/ui/skeleton";
import { ApiError, getHealth, getProfile, undoLastAction } from "@/lib/api/client";
import type { Profile } from "@/lib/api/schemas";
import { container, fadeUp, tap } from "@/lib/motion";

export function Dashboard() {
  return (
    <m.div variants={container} initial="hidden" animate="show" className="mt-8 grid gap-4">
      <StatusCard />
      <ProfileCard />
    </m.div>
  );
}

function Panel({ title, children, action }: { title: string; children: React.ReactNode; action?: React.ReactNode }) {
  return (
    <m.section variants={fadeUp} className="rounded-2xl border bg-card p-4 sm:p-5">
      <div className="mb-3 flex items-center justify-between gap-2">
        <h2 className="text-sm font-medium text-muted-foreground">{title}</h2>
        {action}
      </div>
      {children}
    </m.section>
  );
}

function StatusCard() {
  const t = useTranslations("home.status");
  const health = useQuery({ queryKey: ["health"], queryFn: getHealth, retry: 0 });

  return (
    <Panel title={t("title")}>
      <div className="flex items-center justify-between gap-3">
        <span className="font-medium">{t("api")}</span>
        <AnimatePresence mode="wait" initial={false}>
          {health.isPending ? (
            <Skeleton key="s" className="h-6 w-24 rounded-full" />
          ) : health.isSuccess ? (
            <m.span key="ok" variants={fadeUp} initial="hidden" animate="show">
              <Badge className="gap-1 rounded-full bg-success/15 text-success">
                <CheckCircle2 aria-hidden /> {t("ok")}
              </Badge>
            </m.span>
          ) : (
            <m.span key="down" variants={fadeUp} initial="hidden" animate="show" className="flex items-center gap-2">
              <Badge className="gap-1 rounded-full bg-destructive/15 text-destructive">
                <XCircle aria-hidden /> {t("down")}
              </Badge>
              <Button size="sm" variant="outline" onClick={() => health.refetch()}>
                {t("retry")}
              </Button>
            </m.span>
          )}
        </AnimatePresence>
      </div>
    </Panel>
  );
}

function ProfileCard() {
  const t = useTranslations("home.profile");
  const qc = useQueryClient();
  const profile = useQuery({
    queryKey: ["profile"],
    queryFn: getProfile,
    retry: (n, err) => !(err instanceof ApiError && err.status === 404) && n < 1,
  });
  const undo = useMutation({
    mutationFn: undoLastAction,
    onSuccess: (res) => {
      toast.success(t("undone", { action: res.action }));
      void qc.invalidateQueries({ queryKey: ["profile"] });
    },
    onError: (err) => toast.error(err instanceof ApiError && err.status === 404 ? t("nothingToUndo") : t("error")),
  });

  const notFound = profile.error instanceof ApiError && profile.error.status === 404;

  return (
    <Panel
      title={t("title")}
      action={
        <Button size="sm" variant="ghost" onClick={() => undo.mutate()} disabled={undo.isPending} className="text-muted-foreground">
          <RotateCcw aria-hidden /> {t("undo")}
        </Button>
      }
    >
      {profile.isPending ? (
        <div className="space-y-2">
          <Skeleton className="h-5 w-40" />
          <Skeleton className="h-4 w-64" />
        </div>
      ) : profile.isSuccess ? (
        <ProfileSummary p={profile.data} />
      ) : notFound ? (
        <div className="flex flex-col items-start gap-3 rounded-xl border border-dashed p-4">
          <span className="grid size-10 place-items-center rounded-full bg-primary/15 text-primary">
            <Sparkles className="size-5" aria-hidden />
          </span>
          <div>
            <p className="font-medium">{t("emptyTitle")}</p>
            <p className="text-sm text-muted-foreground">{t("emptyBody")}</p>
          </div>
          <m.div {...tap}>
            <Button disabled className="h-11 rounded-xl px-4">
              {t("start")} · {t("soon")}
            </Button>
          </m.div>
        </div>
      ) : (
        <div className="flex items-center justify-between gap-3 text-sm">
          <span className="text-destructive">{t("error")}</span>
          <Button size="sm" variant="outline" onClick={() => profile.refetch()}>
            <RotateCcw aria-hidden />
          </Button>
        </div>
      )}
    </Panel>
  );
}

function ProfileSummary({ p }: { p: Profile }) {
  const t = useTranslations("home.profile");
  const modeClass = { phd: "bg-phd/15 text-phd", ms: "bg-ms/15 text-ms", both: "bg-primary/15 text-primary" }[p.degree_mode];
  return (
    <dl className="grid grid-cols-2 gap-x-4 gap-y-3 text-sm sm:grid-cols-3">
      <div>
        <dt className="text-muted-foreground">{t("mode")}</dt>
        <dd className="mt-1">
          <Badge className={`rounded-full uppercase ${modeClass}`}>{p.degree_mode}</Badge>
        </dd>
      </div>
      <div>
        <dt className="text-muted-foreground">{t("intake")}</dt>
        <dd className="mt-1 font-medium tabular">{p.intake || "—"}</dd>
      </div>
      <div className="col-span-2 sm:col-span-1">
        <dt className="text-muted-foreground">{t("countries")}</dt>
        <dd className="mt-1 font-medium">{p.countries.join(", ") || "—"}</dd>
      </div>
    </dl>
  );
}
