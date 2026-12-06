"use client";

import { useLocale, useTranslations } from "next-intl";
import { Badge } from "@/components/ui/badge";
import type { ProfileInput } from "@/lib/api/schemas";
import { countryName, isArea, parseIntake } from "@/lib/profile";
import { cn } from "@/lib/utils";

const MODE_TONE = { phd: "bg-phd/15 text-phd", ms: "bg-ms/15 text-ms", both: "bg-primary/15 text-primary" } as const;

/** Read-only summary of a profile, used on the onboarding review step and the home card. */
// Accepts a stored profile too, whose areas are plain strings.
export function ProfileFacts({ input, className }: { input: Omit<ProfileInput, "areas"> & { areas?: string[] }; className?: string }) {
  const t = useTranslations("fields");
  const locale = useLocale();
  const none = "—";
  const intake = parseIntake(input.intake);
  const scores = [
    input.cgpa != null && `${t("cgpa")} ${input.cgpa}/${input.cgpa_scale}`,
    input.ielts != null && `${t("ielts")} ${input.ielts}`,
    input.toefl != null && `${t("toefl")} ${input.toefl}`,
    input.gre != null && `${t("gre")} ${input.gre}`,
  ].filter(Boolean);
  const papers =
    input.papers === "has" ? `${input.paper_links?.length ?? 0} ✓` : input.papers === "none" ? t("papersNo") : t("papersUnknown");

  const rows: [string, React.ReactNode][] = [
    [t("degree"), <Badge key="m" className={cn("rounded-full", MODE_TONE[input.degree_mode])}>{t(input.degree_mode)}</Badge>],
    [t("intake"), intake ? <span className="tabular">{`${t(`seasons.${intake.season}`)} ${intake.year}`}</span> : none],
    [t("countries"), input.countries.map((c) => countryName(c, locale)).join(", ") || none],
    [t("department"), input.department || none],
    [t("nationality"), input.nationality],
    [t("scores"), <span key="s" className="tabular">{scores.join(" · ") || none}</span>],
    // Picked CS areas are interests too (PRD F2 step 8).
    [t("interests"), [...(input.areas?.filter(isArea).map((a) => t(`areaNames.${a}`)) ?? []), ...(input.interests ?? [])].join(", ") || none],
    [t("papers"), papers],
  ];

  return (
    <dl className={cn("grid grid-cols-1 gap-x-6 gap-y-3 text-sm sm:grid-cols-2", className)}>
      {rows.map(([label, value]) => (
        <div key={label} className="min-w-0">
          <dt className="text-muted-foreground">{label}</dt>
          <dd className="mt-0.5 font-medium break-words">{value}</dd>
        </div>
      ))}
    </dl>
  );
}
