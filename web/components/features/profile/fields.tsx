"use client";

import { AnimatePresence, m } from "motion/react";
import { BookOpen, Check, FileText, GraduationCap, Layers, Plus, X, type LucideIcon } from "lucide-react";
import { useLocale, useTranslations } from "next-intl";
import { useId, useMemo, useState, type KeyboardEvent } from "react";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { fadeUp, spring, tap } from "@/lib/motion";
import {
  AREA_GROUPS,
  CGPA_SCALES,
  COUNTRIES,
  countryName,
  DEPARTMENTS,
  intakeYears,
  isCSDepartment,
  isPaperLink,
  MAX_INTERESTS,
  parseIntake,
  SEASONS,
  type Area,
  type Draft,
  type Season,
} from "@/lib/profile";
import { cn } from "@/lib/utils";

type Patch = (p: Partial<Draft>) => void;

/** A pill that toggles; selection is shown with a check icon, never colour alone. */
function Chip({ selected, onClick, children }: { selected: boolean; onClick: () => void; children: React.ReactNode }) {
  return (
    <m.button
      type="button"
      {...tap}
      aria-pressed={selected}
      onClick={onClick}
      className={cn(
        "inline-flex h-11 items-center gap-1.5 rounded-full border px-4 text-sm transition-colors focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none",
        selected ? "border-primary/50 bg-primary/15 text-foreground" : "bg-card/60 text-muted-foreground hover:text-foreground",
      )}
    >
      {selected && <Check className="size-4 text-primary" aria-hidden />}
      {children}
    </m.button>
  );
}

/** Common departments in a scrolling list, plus "Other" to type one (PRD F2 step 2). */
export function DepartmentPicker({ value, onChange }: { value: string; onChange: (v: string) => void }) {
  const t = useTranslations("fields");
  const known = (DEPARTMENTS as readonly string[]).includes(value);
  const [other, setOther] = useState(() => value !== "" && !known);
  return (
    <div className="space-y-3">
      <div className="max-h-72 overflow-y-auto overscroll-contain rounded-2xl border bg-card/40 p-2">
        <div className="flex flex-wrap gap-2">
          {DEPARTMENTS.map((d) => (
            <Chip
              key={d}
              selected={!other && value === d}
              onClick={() => {
                setOther(false);
                onChange(d);
              }}
            >
              {d}
            </Chip>
          ))}
          <Chip
            selected={other}
            onClick={() => {
              setOther(true);
              if (known) onChange("");
            }}
          >
            {t("departmentOther")}
          </Chip>
        </div>
      </div>
      {other && (
        <TextField label={t("department")} hideLabel value={value} placeholder={t("departmentPlaceholder")} onChange={onChange} />
      )}
    </div>
  );
}

export function CountryPicker({ value, onChange }: { value: string[]; onChange: (v: string[]) => void }) {
  const locale = useLocale();
  // Sorted by the name in the current language; codes are what we store.
  const sorted = useMemo(
    () => [...COUNTRIES].sort((a, b) => countryName(a, locale).localeCompare(countryName(b, locale), locale)),
    [locale],
  );
  const toggle = (c: string) => onChange(value.includes(c) ? value.filter((v) => v !== c) : [...value, c]);
  return (
    <div className="flex flex-wrap gap-2">
      {sorted.map((c) => (
        <Chip key={c} selected={value.includes(c)} onClick={() => toggle(c)}>
          {countryName(c, locale)}
        </Chip>
      ))}
    </div>
  );
}

const DEGREES: { value: "phd" | "ms" | "both"; icon: LucideIcon; tone: string }[] = [
  { value: "phd", icon: GraduationCap, tone: "bg-phd/15 text-phd" },
  { value: "ms", icon: BookOpen, tone: "bg-ms/15 text-ms" },
  { value: "both", icon: Layers, tone: "bg-primary/15 text-primary" },
];

export function DegreeCards({ value, onChange }: { value: Draft["degree_mode"]; onChange: (v: Draft["degree_mode"]) => void }) {
  const t = useTranslations("fields");
  return (
    <div role="radiogroup" aria-label={t("degree")} className="grid gap-3">
      {DEGREES.map(({ value: v, icon: Icon, tone }) => {
        const active = value === v;
        return (
          <m.button
            key={v}
            type="button"
            role="radio"
            aria-checked={active}
            {...tap}
            onClick={() => onChange(v)}
            className={cn(
              "relative flex items-center gap-4 rounded-2xl border bg-card/60 p-4 text-start transition-colors focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none",
              active ? "border-primary/60" : "hover:border-foreground/20",
            )}
          >
            <span className={cn("grid size-11 shrink-0 place-items-center rounded-xl", tone)}>
              <Icon className="size-5" aria-hidden />
            </span>
            <span className="flex-1">
              <span className="block font-medium">{t(v)}</span>
              <span className="block text-sm text-muted-foreground">{t(`${v}Body`)}</span>
            </span>
            <span
              className={cn(
                "grid size-6 place-items-center rounded-full border",
                active && "border-primary bg-primary text-primary-foreground",
              )}
            >
              {active && <Check className="size-3.5" aria-hidden />}
            </span>
          </m.button>
        );
      })}
    </div>
  );
}

export function IntakePicker({ value, onChange }: { value: string; onChange: (v: string) => void }) {
  const t = useTranslations("fields");
  const parsed = parseIntake(value);
  // Keep a half-finished choice (season without year) locally until both are picked.
  const [season, setSeason] = useState<Season | null>(parsed?.season ?? null);
  const [year, setYear] = useState<number | null>(parsed?.year ?? null);
  const pick = (s: Season | null, y: number | null) => {
    setSeason(s);
    setYear(y);
    onChange(s && y ? `${s} ${y}` : "");
  };
  return (
    <div className="space-y-5">
      <fieldset className="space-y-2">
        <legend className="mb-2 text-sm font-medium">{t("season")}</legend>
        <div className="flex flex-wrap gap-2">
          {SEASONS.map((s) => (
            <Chip key={s} selected={season === s} onClick={() => pick(s, year)}>
              {t(`seasons.${s}`)}
            </Chip>
          ))}
        </div>
      </fieldset>
      <fieldset className="space-y-2">
        <legend className="mb-2 text-sm font-medium">{t("year")}</legend>
        <div className="flex flex-wrap gap-2">
          {intakeYears().map((y) => (
            <Chip key={y} selected={year === y} onClick={() => pick(season, y)}>
              <span className="tabular">{y}</span>
            </Chip>
          ))}
        </div>
      </fieldset>
    </div>
  );
}

/** Free-text tags (interests, paper links). Enter or "Add" commits; duplicates are ignored. */
export function ChipInput({
  values,
  onChange,
  max,
  placeholder,
  label,
  validate,
  invalidMessage,
  hint,
}: {
  values: string[];
  onChange: (v: string[]) => void;
  max: number;
  placeholder: string;
  label: string;
  validate?: (s: string) => boolean;
  invalidMessage?: string;
  hint?: string;
}) {
  const t = useTranslations("fields");
  const id = useId();
  const [text, setText] = useState("");
  const [invalid, setInvalid] = useState(false);
  const full = values.length >= max;

  const commit = () => {
    const v = text.trim();
    if (!v || full) return;
    if (validate && !validate(v)) return setInvalid(true);
    if (!values.some((x) => x.toLowerCase() === v.toLowerCase())) onChange([...values, v]);
    setText("");
  };
  const onKeyDown = (e: KeyboardEvent<HTMLInputElement>) => {
    if (e.key === "Enter") {
      e.preventDefault();
      commit();
    } else if (e.key === "Backspace" && text === "" && values.length) {
      onChange(values.slice(0, -1));
    }
  };

  return (
    <div className="space-y-3">
      <Label htmlFor={id} className="sr-only">
        {label}
      </Label>
      <div className="flex gap-2">
        <Input
          id={id}
          value={text}
          disabled={full}
          placeholder={placeholder}
          aria-invalid={invalid}
          aria-describedby={`${id}-hint`}
          onChange={(e) => {
            setText(e.target.value);
            setInvalid(false);
          }}
          onKeyDown={onKeyDown}
          className="h-11 rounded-xl"
        />
        <Button type="button" variant="outline" onClick={commit} disabled={full || !text.trim()} className="h-11 rounded-xl">
          <Plus aria-hidden /> {t("addLink")}
        </Button>
      </div>
      <p id={`${id}-hint`} className={cn("text-xs", invalid ? "text-destructive" : "text-muted-foreground")} aria-live="polite">
        {invalid ? invalidMessage : hint}
      </p>
      <ul className="flex flex-wrap gap-2">
        <AnimatePresence initial={false}>
          {values.map((v) => (
            <m.li
              key={v}
              layout
              variants={fadeUp}
              initial="hidden"
              animate="show"
              exit="hidden"
              transition={spring.layout}
              className="inline-flex h-9 max-w-full items-center gap-1 rounded-full border bg-card/60 ps-3 pe-1 text-sm"
            >
              <span className="truncate">{v}</span>
              <button
                type="button"
                aria-label={t("remove", { item: v })}
                onClick={() => onChange(values.filter((x) => x !== v))}
                className="grid size-7 place-items-center rounded-full text-muted-foreground hover:bg-muted hover:text-foreground"
              >
                <X className="size-3.5" aria-hidden />
              </button>
            </m.li>
          ))}
        </AnimatePresence>
      </ul>
    </div>
  );
}

/**
 * Research interests (PRD F2 step 8). CS-like departments also get the CSRankings areas as
 * one-tap suggestions (F17.1); typed interests and picked areas share the 3–5 limit.
 */
export function InterestsField({
  interests,
  areas,
  department,
  onChange,
}: {
  interests: string[];
  areas: Area[];
  department: string;
  onChange: Patch;
}) {
  const t = useTranslations("fields");
  const total = interests.length + areas.length;
  const full = total >= MAX_INTERESTS;
  // Keep showing picked areas even if the department changes away from CS, so they can be removed.
  const showCS = isCSDepartment(department) || areas.length > 0;
  const toggle = (a: Area) =>
    onChange({ areas: areas.includes(a) ? areas.filter((v) => v !== a) : full ? areas : [...areas, a] });
  return (
    <div className="space-y-6">
      {showCS && (
        <div className="space-y-4">
          <p className="text-sm font-medium">{t("csSuggestions")}</p>
          {(Object.keys(AREA_GROUPS) as (keyof typeof AREA_GROUPS)[]).map((group) => (
            <fieldset key={group} className="space-y-2">
              <legend className="text-xs font-medium tracking-wide text-muted-foreground uppercase">{t(`areaGroups.${group}`)}</legend>
              <div className="flex flex-wrap gap-2">
                {AREA_GROUPS[group].map((a) => (
                  <Chip key={a} selected={areas.includes(a)} onClick={() => toggle(a)}>
                    {t(`areaNames.${a}`)}
                  </Chip>
                ))}
              </div>
            </fieldset>
          ))}
        </div>
      )}
      <div className="space-y-2">
        {showCS && <p className="text-sm font-medium">{t("ownInterests")}</p>}
        <ChipInput
          values={interests}
          onChange={(v) => onChange({ interests: v })}
          max={MAX_INTERESTS - areas.length}
          label={t("interests")}
          placeholder={t("interestsPlaceholder")}
          hint={`${t("interestsHint")} · ${t("interestsCount", { count: total })}`}
        />
      </div>
    </div>
  );
}

export function PapersField({ papers, links, onChange }: { papers: Draft["papers"]; links: string[]; onChange: Patch }) {
  const t = useTranslations("fields");
  return (
    <div className="space-y-4">
      <div role="radiogroup" aria-label={t("papers")} className="grid gap-2 sm:grid-cols-2">
        {(["none", "has"] as const).map((v) => (
          <m.button
            key={v}
            type="button"
            role="radio"
            aria-checked={papers === v}
            {...tap}
            onClick={() => onChange({ papers: v })}
            className={cn(
              "flex h-12 items-center gap-2 rounded-xl border bg-card/60 px-4 text-sm transition-colors focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none",
              papers === v ? "border-primary/60 text-foreground" : "text-muted-foreground hover:text-foreground",
            )}
          >
            {papers === v ? <Check className="size-4 text-primary" aria-hidden /> : <FileText className="size-4" aria-hidden />}
            {t(v === "has" ? "papersYes" : "papersNo")}
          </m.button>
        ))}
      </div>
      <AnimatePresence initial={false}>
        {papers === "has" && (
          <m.div key="links" variants={fadeUp} initial="hidden" animate="show" exit="hidden">
            <ChipInput
              values={links}
              onChange={(paper_links) => onChange({ paper_links })}
              max={10}
              label={t("papers")}
              placeholder={t("linkPlaceholder")}
              validate={isPaperLink}
              invalidMessage={t("invalidLink")}
              hint={t("invalidLink")}
            />
          </m.div>
        )}
      </AnimatePresence>
    </div>
  );
}

function NumberField({
  label,
  value,
  onChange,
  step,
  min,
  max,
}: {
  label: string;
  value: string;
  onChange: (v: string) => void;
  step: string;
  min: number;
  max: number;
}) {
  const id = useId();
  return (
    <div className="space-y-2">
      <Label htmlFor={id}>{label}</Label>
      <Input
        id={id}
        type="number"
        inputMode="decimal"
        step={step}
        min={min}
        max={max}
        value={value}
        onChange={(e) => onChange(e.target.value)}
        className="tabular h-11 rounded-xl"
      />
    </div>
  );
}

export function ScoresFields({ draft, onChange }: { draft: Draft; onChange: Patch }) {
  const t = useTranslations("fields");
  return (
    <div className="grid gap-4">
      <div className="grid grid-cols-[1fr_auto] items-end gap-3">
        <NumberField
          label={t("cgpa")}
          value={draft.cgpa}
          onChange={(cgpa) => onChange({ cgpa })}
          step="0.01"
          min={0}
          max={Number(draft.cgpa_scale)}
        />
        <div role="radiogroup" aria-label={t("scale")} className="flex h-11 rounded-xl border bg-card/60 p-1">
          {CGPA_SCALES.map((s) => {
            const active = draft.cgpa_scale === String(s);
            return (
              <button
                key={s}
                type="button"
                role="radio"
                aria-checked={active}
                onClick={() => onChange({ cgpa_scale: String(s) })}
                className="relative z-10 min-w-11 rounded-lg px-2 text-sm text-muted-foreground aria-checked:text-foreground"
              >
                {active && (
                  <m.span layoutId="scale-pill" transition={spring.layout} className="absolute inset-0 -z-10 rounded-lg bg-muted" />
                )}
                <span className="tabular">/{s}</span>
              </button>
            );
          })}
        </div>
      </div>
      <div className="grid grid-cols-3 gap-3">
        <NumberField label={t("ielts")} value={draft.ielts} onChange={(ielts) => onChange({ ielts })} step="0.5" min={0} max={9} />
        <NumberField label={t("toefl")} value={draft.toefl} onChange={(toefl) => onChange({ toefl })} step="1" min={0} max={120} />
        <NumberField label={t("gre")} value={draft.gre} onChange={(gre) => onChange({ gre })} step="1" min={260} max={340} />
      </div>
    </div>
  );
}

export function TextField({
  label,
  value,
  onChange,
  placeholder,
  hideLabel,
}: {
  label: string;
  value: string;
  onChange: (v: string) => void;
  placeholder?: string;
  hideLabel?: boolean;
}) {
  const id = useId();
  return (
    <div className="space-y-2">
      <Label htmlFor={id} className={cn(hideLabel && "sr-only")}>
        {label}
      </Label>
      <Input id={id} value={value} placeholder={placeholder} onChange={(e) => onChange(e.target.value)} className="h-11 rounded-xl" maxLength={120} />
    </div>
  );
}
