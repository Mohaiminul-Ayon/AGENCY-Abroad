import { ArrowLeft } from "lucide-react";
import Link from "next/link";
import { getMessages, getTranslations } from "next-intl/server";
import { Fragment } from "react";
import { LanguageSwitch } from "./language-switch";
import { Logo } from "./logo";

/** Public privacy / terms page (linked from Google's OAuth consent screen, so no login required). */
export async function LegalPage({ doc }: { doc: "privacy" | "terms" }) {
  const t = await getTranslations("legal");
  // Raw strings for the active locale: the {email} placeholder is swapped for a mailto link below.
  const sections = (await getMessages()).legal[doc].sections;
  const email = process.env.CONTACT_EMAIL ?? "";

  const withEmail = (text: string) =>
    text.split("{email}").map((part, i) => (
      <Fragment key={i}>
        {i > 0 && (
          <a href={`mailto:${email}`} className="font-medium text-primary underline-offset-4 hover:underline">
            {email}
          </a>
        )}
        {part}
      </Fragment>
    ));

  return (
    <main className="mx-auto w-full max-w-2xl flex-1 px-4 py-8">
      <header className="mb-10 flex items-center justify-between gap-3">
        <Link href="/" aria-label={t("back")} className="inline-flex items-center gap-2 text-sm text-muted-foreground hover:text-foreground">
          <ArrowLeft className="size-4" aria-hidden />
          <Logo />
        </Link>
        <LanguageSwitch />
      </header>
      <article>
        <h1 className="text-3xl font-semibold tracking-tight">{t(`${doc}.title`)}</h1>
        <p className="mt-2 text-sm text-muted-foreground">{t("updated")}</p>
        <p className="mt-6 leading-relaxed">{t(`${doc}.intro`)}</p>
        {Object.entries(sections).map(([key, s]) => (
          <section key={key} className="mt-8">
            <h2 className="text-lg font-semibold">{s.h}</h2>
            <p className="mt-2 leading-relaxed text-muted-foreground">{withEmail(s.p)}</p>
          </section>
        ))}
      </article>
    </main>
  );
}
