"use client";

import { m, useReducedMotion } from "motion/react";
import { AlertTriangle, BriefcaseBusiness, ExternalLink, Globe, Mail, ThumbsDown, ThumbsUp, UserRound } from "lucide-react";
import { useLocale, useTranslations } from "next-intl";
import { BorderBeam } from "@/components/magicui/border-beam";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import type { ProfessorMatch, Vote } from "@/lib/api/schemas";
import { duration, ease, fadeUp, tap } from "@/lib/motion";
import { countryName } from "@/lib/profile";
import { cn } from "@/lib/utils";

/** Match % as a ring; the arc draws in once (transform/opacity-free SVG stroke, cheap). */
function MatchRing({ value }: { value: number }) {
  const t = useTranslations("professors");
  const r = 22;
  const c = 2 * Math.PI * r;
  const tone = value >= 75 ? "text-success" : value >= 55 ? "text-primary" : "text-muted-foreground";
  return (
    <div className="relative grid size-16 shrink-0 place-items-center" role="img" aria-label={`${value}% ${t("match")}`}>
      <svg viewBox="0 0 52 52" className="absolute inset-0 -rotate-90" aria-hidden>
        <circle cx="26" cy="26" r={r} fill="none" className="stroke-muted" strokeWidth="4" />
        <m.circle
          cx="26"
          cy="26"
          r={r}
          fill="none"
          strokeWidth="4"
          strokeLinecap="round"
          className={cn("stroke-current", tone)}
          strokeDasharray={c}
          initial={{ strokeDashoffset: c }}
          animate={{ strokeDashoffset: c * (1 - value / 100) }}
          transition={{ duration: duration.large, ease: ease.out }}
        />
      </svg>
      <span className={cn("tabular text-sm font-semibold", tone)}>{value}%</span>
    </div>
  );
}

/** Renders a t.rich "<link>" chunk as a source link (rule 3). */
function sourceLink(href: string) {
  return function SourceLink(chunks: React.ReactNode) {
    return (
      <a href={href} target="_blank" rel="noopener noreferrer" className="underline underline-offset-2">
        {chunks}
      </a>
    );
  };
}

/** A fact OpenAlex can't tell us: shown as "Unclear ⚠️", never guessed (AGENTS.md rule 4). */
function UnclearFact({ label, value }: { label: string; value?: string }) {
  const t = useTranslations("professors");
  return (
    <span title={t("unclearHint")} className="inline-flex items-center gap-1.5 text-xs text-muted-foreground">
      <AlertTriangle className="size-3.5 text-warning" aria-hidden />
      <span>
        {label}: <span className="text-foreground">{value ?? t("unclear")}</span>
      </span>
    </span>
  );
}

export function ProfessorRow({
  prof,
  highlight,
  onVote,
  voting,
}: {
  prof: ProfessorMatch;
  highlight?: boolean;
  onVote: (kind: Vote) => void;
  voting?: boolean;
}) {
  const t = useTranslations("professors");
  const locale = useLocale();
  const reduce = useReducedMotion();
  const latest = prof.papers[0];
  const profileUrl = prof.orcid ? `https://orcid.org/${prof.orcid}` : prof.source_url;
  const vote = (kind: "up" | "down") => onVote(prof.my_vote === kind ? "none" : kind);

  return (
    <m.article
      variants={fadeUp}
      layout
      className={cn("relative overflow-hidden rounded-2xl border bg-card p-4 sm:p-5", prof.my_vote === "down" && "opacity-60")}
    >
      <div className="flex gap-4">
        <MatchRing value={prof.match} />
        <div className="min-w-0 flex-1">
          <h3 className="truncate text-base font-semibold">
            <a href={prof.source_url} target="_blank" rel="noopener noreferrer" className="hover:underline">
              {prof.name}
            </a>
          </h3>
          <p className="truncate text-sm text-muted-foreground">
            {prof.institution} · {countryName(prof.country, locale)}
          </p>
          <p className="tabular mt-1 text-xs text-muted-foreground">
            {t("hIndex")} {prof.h_index} · {prof.works_count} {t("papers")}
            {prof.last_active_year && <> · {t("activeIn", { year: prof.last_active_year })}</>}
            {prof.stats_incomplete && (
              <span title={t("statsIncompleteHint")} className="ms-1.5 inline-flex items-center gap-1 text-warning">
                <AlertTriangle className="size-3.5" aria-hidden />
                {t("statsIncomplete")}
                <span className="sr-only">: {t("statsIncompleteHint")}</span>
              </span>
            )}
          </p>
        </div>
      </div>

      {prof.topics.length > 0 && (
        <ul className="mt-3 flex flex-wrap gap-1.5">
          {prof.topics.slice(0, 4).map((topic) => (
            <li key={topic.id}>
              <Badge variant="secondary" className="rounded-full font-normal">
                {topic.name}
              </Badge>
            </li>
          ))}
        </ul>
      )}

      <div className="mt-4 rounded-xl bg-muted/50 p-3 text-sm">
        <p className="text-xs text-muted-foreground">{t("latestPaper")}</p>
        {latest ? (
          <a href={latest.url} target="_blank" rel="noopener noreferrer" className="mt-0.5 line-clamp-2 font-medium hover:underline">
            {latest.title} <span className="tabular font-normal text-muted-foreground">({latest.year})</span>
            <ExternalLink className="ms-1 inline size-3.5 align-[-2px] text-muted-foreground" aria-hidden />
          </a>
        ) : (
          <p className="mt-0.5 text-muted-foreground">{t("noPapers")}</p>
        )}
      </div>

      <div className="mt-3 flex flex-wrap gap-x-4 gap-y-1.5">
        <UnclearFact label={t("grant")} />
        <UnclearFact label={t("position")} />
        {prof.email && prof.email_source_url ? (
          <span className="inline-flex min-w-0 items-center gap-1.5 text-xs text-muted-foreground">
            <Mail className="size-3.5 shrink-0 text-success" aria-hidden />
            <span className="min-w-0 truncate">
              {t("email")}:{" "}
              <a href={`mailto:${prof.email}`} className="font-medium text-foreground hover:underline">
                {prof.email}
              </a>{" "}
              {t.rich("emailFrom", { link: sourceLink(prof.email_source_url) })}
            </span>
          </span>
        ) : (
          <UnclearFact label={t("email")} value={t("emailNotFound")} />
        )}
      </div>

      <div className="mt-4 flex flex-wrap items-center gap-2">
        <Button variant="outline" size="sm" asChild className="h-11 rounded-xl sm:h-9">
          <a href={profileUrl} target="_blank" rel="noopener noreferrer">
            <UserRound aria-hidden /> {t("profile")}
          </a>
        </Button>
        {prof.homepage && (
          <Button variant="outline" size="sm" asChild className="h-11 rounded-xl sm:h-9">
            <a href={prof.homepage} target="_blank" rel="noopener noreferrer">
              <Globe aria-hidden /> {t("homepage")}
            </a>
          </Button>
        )}
        {prof.links.map((link) => {
          const Icon = link.kind === "linkedin" ? BriefcaseBusiness : Globe;
          return (
            <Button key={link.url} variant="outline" size="sm" asChild className="h-11 rounded-xl sm:h-9">
              <a href={link.url} target="_blank" rel="noopener noreferrer">
                <Icon aria-hidden /> {t(link.kind)}
              </a>
            </Button>
          );
        })}
        <Button variant="outline" size="sm" disabled title={t("soon")} className="h-11 rounded-xl sm:h-9">
          <Mail aria-hidden /> {t("writeEmail")}
        </Button>
        <div className="ms-auto flex gap-1">
          {(["up", "down"] as const).map((kind) => {
            const Icon = kind === "up" ? ThumbsUp : ThumbsDown;
            const active = prof.my_vote === kind;
            return (
              <m.button
                key={kind}
                type="button"
                {...tap}
                disabled={voting}
                aria-pressed={active}
                aria-label={t(kind === "up" ? "voteUp" : "voteDown")}
                onClick={() => vote(kind)}
                className={cn(
                  "grid size-11 place-items-center rounded-full border text-muted-foreground transition-colors hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none sm:size-9",
                  active && (kind === "up" ? "border-success/50 bg-success/15 text-success" : "border-destructive/50 bg-destructive/15 text-destructive"),
                )}
              >
                <Icon className="size-4" aria-hidden />
              </m.button>
            );
          })}
        </div>
      </div>

      {/* Rule 3: every fact carries its source and when it was checked. */}
      <p className="tabular mt-3 text-[11px] text-muted-foreground">
        {prof.csrankings
          ? t.rich("sourceCsr", {
              date: prof.last_verified.slice(0, 10),
              // CC BY: credit CSRankings wherever its data shows.
              link: (chunks) => (
                <a href="https://csrankings.org" target="_blank" rel="noopener noreferrer" className="underline-offset-2 hover:underline">
                  {chunks}
                </a>
              ),
            })
          : t("source", { date: prof.last_verified.slice(0, 10) })}
        {prof.links.length > 0 && <> · {t.rich("linksSource", { link: sourceLink(prof.links[0].source_url) })}</>}
      </p>

      {/* The screen's one Magic UI highlight: the top match (design.md §3). */}
      {highlight && !reduce && <BorderBeam size={120} duration={10} colorFrom="var(--primary)" colorTo="var(--highlight)" />}
    </m.article>
  );
}
