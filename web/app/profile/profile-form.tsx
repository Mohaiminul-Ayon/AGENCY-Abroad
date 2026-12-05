"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { AnimatePresence, m } from "motion/react";
import { Loader2, LogOut, RotateCcw } from "lucide-react";
import { useRouter } from "next/navigation";
import { useLocale, useTranslations } from "next-intl";
import { useEffect, useState } from "react";
import { toast } from "sonner";
import { signOut } from "@/app/actions";
import { LanguageSwitch } from "@/components/features/language-switch";
import {
  CountryPicker,
  DegreeCards,
  IntakePicker,
  InterestsField,
  PapersField,
  ScoresFields,
  TextField,
} from "@/components/features/profile/fields";
import { Button } from "@/components/ui/button";
import { Skeleton } from "@/components/ui/skeleton";
import { ApiError, getProfile, undoLastAction, updateProfile } from "@/lib/api/client";
import type { Profile } from "@/lib/api/schemas";
import { container, fadeUp, tap } from "@/lib/motion";
import { draftFromProfile, stepValid, toInput, type Draft } from "@/lib/profile";
import { cn } from "@/lib/utils";

export function ProfileForm() {
  const t = useTranslations("profilePage");
  const router = useRouter();
  const profile = useQuery({
    queryKey: ["profile"],
    queryFn: getProfile,
    retry: (n, err) => !(err instanceof ApiError && err.status === 404) && n < 1,
  });
  const notFound = profile.error instanceof ApiError && profile.error.status === 404;
  useEffect(() => {
    if (notFound) router.replace("/onboarding");
  }, [notFound, router]);

  if (profile.isSuccess) {
    // Remount on every saved version (save or undo) so the form always shows what is stored.
    return <Editor key={profile.data.updated_at} profile={profile.data} />;
  }
  if (profile.isError && !notFound) {
    return (
      <div className="mt-8 flex items-center justify-between gap-3 rounded-2xl border p-4 text-sm">
        <span className="text-destructive">{t("loadError")}</span>
        <Button size="sm" variant="outline" onClick={() => profile.refetch()}>
          <RotateCcw aria-hidden /> {t("retry")}
        </Button>
      </div>
    );
  }
  return (
    <div className="mt-8 grid gap-4">
      {Array.from({ length: 4 }, (_, i) => (
        <Skeleton key={i} className="h-36 rounded-2xl" />
      ))}
    </div>
  );
}

function Section({ title, children, wide }: { title: string; children: React.ReactNode; wide?: boolean }) {
  return (
    <m.section variants={fadeUp} className={cn("rounded-2xl border bg-card p-4 sm:p-5", wide && "lg:col-span-2")}>
      <h2 className="mb-4 text-sm font-medium text-muted-foreground">{title}</h2>
      {children}
    </m.section>
  );
}

function Editor({ profile }: { profile: Profile }) {
  const t = useTranslations("profilePage");
  const tf = useTranslations("fields");
  const locale = useLocale() as Draft["language"];
  const qc = useQueryClient();
  const [initial] = useState(() => draftFromProfile(profile));
  const [draft, setDraft] = useState(initial);
  const patch = (p: Partial<Draft>) => setDraft((d) => ({ ...d, ...p }));

  const dirty = JSON.stringify(draft) !== JSON.stringify(initial);
  const valid = Object.values(stepValid).every((check) => check(draft));

  const undo = useMutation({
    mutationFn: undoLastAction,
    onSuccess: () => qc.invalidateQueries({ queryKey: ["profile"] }),
  });
  const save = useMutation({
    // The UI language is the one in use now (changed from the switch below).
    mutationFn: () => updateProfile(toInput({ ...draft, language: locale })),
    onSuccess: (p) => {
      qc.setQueryData(["profile"], p);
      toast.success(t("saved"), { action: { label: t("undo"), onClick: () => undo.mutate() } });
    },
    onError: (err) => toast.error(t("error"), { description: err instanceof ApiError ? err.message : undefined }),
  });

  return (
    <>
      <m.div variants={container} initial="hidden" animate="show" className="mt-8 grid items-start gap-4 pb-24 lg:grid-cols-2">
        <Section title={tf("degree")}>
          <DegreeCards value={draft.degree_mode} onChange={(degree_mode) => patch({ degree_mode })} />
        </Section>
        <Section title={tf("intake")}>
          <IntakePicker value={draft.intake} onChange={(intake) => patch({ intake })} />
        </Section>
        <Section title={tf("countries")} wide>
          <CountryPicker value={draft.countries} onChange={(countries) => patch({ countries })} />
        </Section>
        <Section title={`${tf("department")} · ${tf("nationality")}`}>
          <div className="grid gap-4 sm:grid-cols-2">
            <TextField
              label={tf("department")}
              value={draft.department}
              placeholder={tf("departmentPlaceholder")}
              onChange={(department) => patch({ department })}
            />
            <TextField label={tf("nationality")} value={draft.nationality} onChange={(nationality) => patch({ nationality })} />
          </div>
        </Section>
        <Section title={`${tf("scores")} · ${tf("optional")}`}>
          <ScoresFields draft={draft} onChange={patch} />
        </Section>
        <Section title={`${tf("interests")} · ${tf("optional")}`}>
          <InterestsField value={draft.interests} onChange={(interests) => patch({ interests })} />
        </Section>
        <Section title={`${tf("papers")} · ${tf("optional")}`}>
          <PapersField papers={draft.papers} links={draft.paper_links} onChange={patch} />
        </Section>
        <Section title={t("settings")}>
          <div className="flex flex-wrap items-center justify-between gap-3">
            <span className="text-sm">{tf("language")}</span>
            <LanguageSwitch />
          </div>
          <form action={signOut} className="mt-4 border-t pt-4">
            <Button type="submit" variant="ghost" className="h-11 rounded-xl text-destructive hover:text-destructive">
              <LogOut aria-hidden /> {t("signOut")}
            </Button>
          </form>
        </Section>
      </m.div>

      <AnimatePresence>
        {dirty && (
          <m.div
            variants={fadeUp}
            initial="hidden"
            animate="show"
            exit="hidden"
            className="fixed inset-x-0 bottom-[calc(4rem+env(safe-area-inset-bottom))] z-40 border-t bg-background/90 px-4 py-3 backdrop-blur-xl lg:bottom-0 lg:left-60 lg:px-10"
          >
            <div className="mx-auto flex max-w-5xl justify-end gap-2">
              <Button variant="ghost" onClick={() => setDraft(initial)} className="h-11 rounded-xl">
                {t("discard")}
              </Button>
              <m.div {...tap}>
                <Button onClick={() => save.mutate()} disabled={!valid || save.isPending} className="h-11 rounded-xl px-5">
                  {save.isPending && <Loader2 className="animate-spin" aria-hidden />}
                  {save.isPending ? t("saving") : t("save")}
                </Button>
              </m.div>
            </div>
          </m.div>
        )}
      </AnimatePresence>
    </>
  );
}
