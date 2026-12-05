"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { AnimatePresence, m, useAnimate, useReducedMotion } from "motion/react";
import { ArrowLeft, ArrowRight, Check, Loader2, ShieldCheck } from "lucide-react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { useLocale, useTranslations } from "next-intl";
import { useCallback, useEffect, useState, useTransition } from "react";
import { toast } from "sonner";
import { setLocale } from "@/app/actions";
import { Backdrop } from "@/components/features/backdrop";
import { Logo } from "@/components/features/logo";
import {
  CountryPicker,
  DegreeCards,
  IntakePicker,
  InterestsField,
  PapersField,
  ScoresFields,
  TextField,
} from "@/components/features/profile/fields";
import { ProfileFacts } from "@/components/features/profile/profile-facts";
import { ShimmerButton } from "@/components/magicui/shimmer-button";
import { Button } from "@/components/ui/button";
import { ApiError, getProfile, updateProfile } from "@/lib/api/client";
import { duration, ease, spring, tap } from "@/lib/motion";
import { clearDraft, emptyDraft, loadDraft, saveDraft, stepValid, toInput, type Draft } from "@/lib/profile";
import { cn } from "@/lib/utils";

type StepKey =
  | "language" | "countries" | "department" | "papers" | "degree"
  | "intake" | "nationality" | "scores" | "interests" | "review";

// PRD F2 order; steps 3 (papers), 7 (scores) and 8 (interests) can be skipped.
const STEPS: { key: StepKey; valid?: (d: Draft) => boolean; skip?: Partial<Draft> }[] = [
  { key: "language" },
  { key: "countries", valid: stepValid.countries },
  { key: "department", valid: stepValid.department },
  { key: "papers", valid: stepValid.papers, skip: { papers: "unknown", paper_links: [] } },
  { key: "degree", valid: stepValid.degree },
  { key: "intake", valid: stepValid.intake },
  { key: "nationality", valid: stepValid.nationality },
  { key: "scores", valid: stepValid.scores, skip: { cgpa: "", ielts: "", toefl: "", gre: "" } },
  { key: "interests", valid: stepValid.interests, skip: { interests: [] } },
  { key: "review" },
];

const INTRO_SEEN = "agent-abroad:intro-seen";

const slide = {
  enter: (dir: number) => ({ opacity: 0, x: dir * 24 }),
  center: { opacity: 1, x: 0, transition: { duration: duration.standard, ease: ease.out } },
  exit: (dir: number) => ({ opacity: 0, x: dir * -24, transition: { duration: duration.micro } }),
};

export default function Onboarding() {
  const t = useTranslations("onboarding");
  const locale = useLocale() as Draft["language"];
  const router = useRouter();
  const qc = useQueryClient();
  const reduce = useReducedMotion();

  // Rendered client-only (see page.tsx), so reading storage during init is safe.
  const [{ step: savedStep, ...saved }] = useState(() => loadDraft(window.localStorage));
  const [draft, setDraft] = useState<Draft>(() => ({ ...emptyDraft(locale), ...saved, language: locale }));
  const [step, setStep] = useState(() => Math.min(Math.max(savedStep ?? 0, 0), STEPS.length - 1));
  const [dir, setDir] = useState(1);
  const [intro, setIntro] = useState(() => !reduce && step === 0 && !window.sessionStorage.getItem(INTRO_SEEN));

  useEffect(() => saveDraft(window.localStorage, draft, step), [draft, step]);

  // Stable, so re-renders of this component don't restart the intro animation.
  const finishIntro = useCallback(() => {
    window.sessionStorage.setItem(INTRO_SEEN, "1");
    setIntro(false);
  }, []);

  const existing = useQuery({ queryKey: ["profile"], queryFn: getProfile, retry: false });
  const submit = useMutation({
    mutationFn: () => updateProfile(toInput(draft)),
    onSuccess: (p) => {
      clearDraft(window.localStorage);
      qc.setQueryData(["profile"], p);
      toast.success(t("done"));
      router.replace("/");
    },
    onError: (err) =>
      toast.error(t("saveError"), { description: err instanceof ApiError ? err.message : undefined }),
  });

  // Already onboarded (e.g. a second tab): go to the profile page. Not after our own submit,
  // which also fills the profile cache and navigates home.
  useEffect(() => {
    if (existing.isSuccess && submit.isIdle) router.replace("/profile");
  }, [existing.isSuccess, submit.isIdle, router]);

  const current = STEPS[step];
  const valid = current.valid?.(draft) ?? true;
  const patch = (p: Partial<Draft>) => setDraft((d) => ({ ...d, ...p }));
  const go = (to: number) => {
    setDir(to > step ? 1 : -1);
    setStep(to);
  };
  const skip = () => {
    patch(current.skip ?? {});
    go(step + 1);
  };

  if (intro) return <Intro onDone={finishIntro} />;

  return (
    <div className="relative isolate min-h-dvh lg:grid lg:grid-cols-[20rem_1fr]">
      <Backdrop />
      <StepList step={step} onPick={go} />
      <main className="mx-auto flex min-h-dvh w-full max-w-xl flex-col px-4 pt-6 pb-4 sm:px-6 lg:pt-16">
        <header className="space-y-4">
          <div className="flex items-center justify-between">
            <Logo className="lg:invisible" />
            <span className="tabular text-xs text-muted-foreground">
              {t("progress", { current: step + 1, total: STEPS.length })}
            </span>
          </div>
          <div className="h-1.5 overflow-hidden rounded-full bg-muted" aria-hidden>
            <m.div
              className="h-full origin-left rounded-full bg-linear-to-r from-primary to-highlight"
              animate={{ scaleX: (step + 1) / STEPS.length }}
              transition={spring.layout}
            />
          </div>
        </header>

        <AnimatePresence mode="wait" custom={dir} initial={false}>
          <m.section
            key={current.key}
            custom={dir}
            variants={slide}
            initial="enter"
            animate="center"
            exit="exit"
            className="flex-1 py-8"
            aria-labelledby={`step-${current.key}`}
          >
            <h1 id={`step-${current.key}`} className="text-2xl font-semibold tracking-tight text-balance">
              {t(`${current.key}.title`)}
            </h1>
            <p className="mt-2 text-sm text-muted-foreground">{t(`${current.key}.body`)}</p>
            <div className="mt-6">
              <StepBody step={current.key} draft={draft} patch={patch} />
            </div>
          </m.section>
        </AnimatePresence>

        <footer className="sticky bottom-0 -mx-4 flex items-center gap-2 border-t bg-background/80 px-4 pt-3 pb-[max(env(safe-area-inset-bottom),0.75rem)] backdrop-blur-xl">
          {step > 0 && (
            <Button variant="ghost" onClick={() => go(step - 1)} className="h-11 rounded-xl" aria-label={t("back")}>
              <ArrowLeft aria-hidden className="rtl:rotate-180" /> <span className="max-sm:sr-only">{t("back")}</span>
            </Button>
          )}
          <div className="flex-1" />
          {current.skip && (
            <Button variant="ghost" onClick={skip} className="h-11 rounded-xl text-muted-foreground">
              {t("skip")}
            </Button>
          )}
          {current.key === "review" ? (
            <ShimmerButton
              onClick={() => submit.mutate()}
              disabled={submit.isPending}
              background="var(--primary)"
              borderRadius="0.75rem"
              className="h-11 gap-2 px-5 text-sm font-medium text-primary-foreground disabled:opacity-70"
            >
              {submit.isPending ? <Loader2 className="size-4 animate-spin" aria-hidden /> : null}
              {submit.isPending ? t("saving") : t("finish")}
            </ShimmerButton>
          ) : (
            <m.div {...tap}>
              <Button onClick={() => go(step + 1)} disabled={!valid} className="h-11 rounded-xl px-5">
                {t("next")} <ArrowRight aria-hidden className="rtl:rotate-180" />
              </Button>
            </m.div>
          )}
        </footer>
      </main>
    </div>
  );
}

// Short labels for the desktop step list; full questions are the step headings.
const STEP_LABEL: Record<StepKey, string> = {
  language: "fields.language", countries: "fields.countries", department: "fields.department",
  papers: "fields.papers", degree: "fields.degree", intake: "fields.intake",
  nationality: "fields.nationality", scores: "fields.scores", interests: "fields.interests",
  review: "onboarding.review.title",
};

/** Desktop-only overview of all steps; finished steps can be revisited. */
function StepList({ step, onPick }: { step: number; onPick: (i: number) => void }) {
  const t = useTranslations();
  return (
    <aside className="sticky top-0 hidden h-dvh flex-col gap-10 border-e bg-card/40 p-8 lg:flex">
      <div className="space-y-3">
        <Logo className="text-lg" />
        <p className="text-sm text-muted-foreground">{t("app.tagline")}</p>
      </div>
      <ol className="space-y-1">
        {STEPS.map(({ key }, i) => {
          const done = i < step;
          const current = i === step;
          return (
            <li key={key}>
              <button
                type="button"
                disabled={!done}
                onClick={() => onPick(i)}
                aria-current={current ? "step" : undefined}
                className={cn(
                  "flex h-10 w-full items-center gap-3 rounded-xl px-2 text-start text-sm transition-colors enabled:hover:bg-muted",
                  current ? "font-medium text-foreground" : done ? "text-foreground/80" : "text-muted-foreground",
                )}
              >
                <span
                  className={cn(
                    "grid size-6 shrink-0 place-items-center rounded-full border text-xs tabular",
                    done && "border-primary bg-primary text-primary-foreground",
                    current && "border-primary text-primary",
                  )}
                >
                  {done ? <Check className="size-3.5" aria-hidden /> : i + 1}
                </span>
                {t(STEP_LABEL[key] as Parameters<typeof t>[0])}
              </button>
            </li>
          );
        })}
      </ol>
    </aside>
  );
}

function StepBody({ step, draft, patch }: { step: StepKey; draft: Draft; patch: (p: Partial<Draft>) => void }) {
  const tf = useTranslations("fields");
  const t = useTranslations("onboarding.review");
  switch (step) {
    case "language":
      return <LanguageCards value={draft.language} onChange={(language) => patch({ language })} />;
    case "countries":
      return <CountryPicker value={draft.countries} onChange={(countries) => patch({ countries })} />;
    case "department":
      return (
        <TextField
          label={tf("department")}
          hideLabel
          value={draft.department}
          placeholder={tf("departmentPlaceholder")}
          onChange={(department) => patch({ department })}
        />
      );
    case "papers":
      return <PapersField papers={draft.papers} links={draft.paper_links} onChange={patch} />;
    case "degree":
      return <DegreeCards value={draft.degree_mode} onChange={(degree_mode) => patch({ degree_mode })} />;
    case "intake":
      return <IntakePicker value={draft.intake} onChange={(intake) => patch({ intake })} />;
    case "nationality":
      return (
        <TextField label={tf("nationality")} hideLabel value={draft.nationality} onChange={(nationality) => patch({ nationality })} />
      );
    case "scores":
      return <ScoresFields draft={draft} onChange={patch} />;
    case "interests":
      return <InterestsField value={draft.interests} onChange={(interests) => patch({ interests })} />;
    case "review":
      return (
        <div className="space-y-5">
          <div className="rounded-2xl border bg-card/60 p-4">
            <ProfileFacts input={toInput(draft)} />
          </div>
          <div className="flex gap-3 rounded-2xl border border-warning/30 bg-warning/10 p-4 text-sm">
            <ShieldCheck className="mt-0.5 size-5 shrink-0 text-warning" aria-hidden />
            <div className="space-y-1">
              <p className="font-medium">{t("privacyTitle")}</p>
              <p className="text-muted-foreground">{t("privacyBody")}</p>
              <Link href="/privacy" target="_blank" className="inline-block font-medium text-primary underline-offset-4 hover:underline">
                {t("privacyLink")}
              </Link>
            </div>
          </div>
        </div>
      );
  }
}

const LANGUAGES = [
  { value: "bn", label: "বাংলা", sub: "Bangla" },
  { value: "en", label: "English", sub: "ইংরেজি" },
] as const;

/** Picking a language switches the UI immediately (cookie + refresh), not just the saved profile. */
function LanguageCards({ value, onChange }: { value: Draft["language"]; onChange: (v: Draft["language"]) => void }) {
  const router = useRouter();
  const [pending, startTransition] = useTransition();
  return (
    <div role="radiogroup" className="grid grid-cols-2 gap-3">
      {LANGUAGES.map((l) => (
        <m.button
          key={l.value}
          type="button"
          role="radio"
          aria-checked={value === l.value}
          lang={l.value}
          {...tap}
          disabled={pending}
          onClick={() => {
            onChange(l.value);
            startTransition(async () => {
              await setLocale(l.value);
              router.refresh();
            });
          }}
          className="flex h-28 flex-col items-center justify-center gap-1 rounded-2xl border bg-card/60 text-lg font-semibold transition-colors focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none aria-checked:border-primary/60 aria-checked:bg-primary/10"
        >
          {l.label}
          <span className="text-xs font-normal text-muted-foreground">{l.sub}</span>
        </m.button>
      ))}
    </div>
  );
}

/** First-visit intro (design.md §6.10): ≤ 1.5s, skippable, never shown with reduced motion. */
function Intro({ onDone }: { onDone: () => void }) {
  const t = useTranslations();
  const [scope, animate] = useAnimate();
  useEffect(() => {
    let cancelled = false;
    (async () => {
      await animate("[data-logo]", { opacity: [0, 1], scale: [0.85, 1] }, { duration: duration.large, ease: ease.out });
      await animate("[data-tagline]", { opacity: [0, 1], y: [8, 0] }, { duration: duration.standard, ease: ease.out });
      await animate(scope.current, { opacity: 1 }, { duration: 0.6 }); // hold
      if (!cancelled) onDone();
    })();
    return () => {
      cancelled = true;
    };
  }, [animate, onDone, scope]);

  return (
    <main ref={scope} className="relative isolate grid min-h-dvh place-items-center px-4">
      <Backdrop />
      <div className="flex flex-col items-center gap-3 text-center">
        <div data-logo style={{ opacity: 0 }}>
          <Logo className="text-3xl" />
        </div>
        <p data-tagline style={{ opacity: 0 }} className="max-w-xs text-sm text-balance text-muted-foreground">
          {t("app.tagline")}
        </p>
      </div>
      <Button variant="ghost" size="sm" onClick={onDone} className="absolute end-4 top-4 h-11 text-muted-foreground">
        {t("onboarding.skipIntro")}
      </Button>
    </main>
  );
}
