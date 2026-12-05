"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { AnimatePresence, m } from "motion/react";
import { CheckCircle2, Pencil, RotateCcw, XCircle } from "lucide-react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { useTranslations } from "next-intl";
import { useEffect } from "react";
import { toast } from "sonner";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Skeleton } from "@/components/ui/skeleton";
import { ApiError, getHealth, getProfile, undoLastAction } from "@/lib/api/client";
import { ProfileFacts } from "@/components/features/profile/profile-facts";
import { container, fadeUp } from "@/lib/motion";

export function Dashboard() {
  return (
    <m.div variants={container} initial="hidden" animate="show" className="mt-8 grid items-start gap-4 lg:grid-cols-[minmax(0,1fr)_20rem]">
      <div className="lg:order-2">
        <StatusCard />
      </div>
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
  const router = useRouter();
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
  // First sign-in (PRD §5): no profile yet → straight into onboarding.
  useEffect(() => {
    if (notFound) router.replace("/onboarding");
  }, [notFound, router]);

  return (
    <Panel
      title={t("title")}
      action={
        <div className="flex items-center gap-1">
          <Button size="sm" variant="ghost" onClick={() => undo.mutate()} disabled={undo.isPending} className="text-muted-foreground">
            <RotateCcw aria-hidden /> <span className="max-sm:sr-only">{t("undo")}</span>
          </Button>
          {profile.isSuccess && (
            <Button size="sm" variant="outline" asChild>
              <Link href="/profile">
                <Pencil aria-hidden /> {t("edit")}
              </Link>
            </Button>
          )}
        </div>
      }
    >
      {profile.isPending || notFound ? (
        <div className="grid gap-3 sm:grid-cols-2">
          {Array.from({ length: 6 }, (_, i) => (
            <div key={i} className="space-y-1.5">
              <Skeleton className="h-3.5 w-20" />
              <Skeleton className="h-5 w-36" />
            </div>
          ))}
        </div>
      ) : profile.isSuccess ? (
        <ProfileFacts input={profile.data} />
      ) : (
        <div className="flex items-center justify-between gap-3 text-sm">
          <span className="text-destructive">{t("error")}</span>
          <Button size="sm" variant="outline" onClick={() => profile.refetch()} aria-label={t("error")}>
            <RotateCcw aria-hidden />
          </Button>
        </div>
      )}
    </Panel>
  );
}
