import { CalendarClock, Sparkles, Wallet, type LucideIcon } from "lucide-react";
import { getTranslations } from "next-intl/server";
import { Backdrop } from "@/components/features/backdrop";
import { Logo } from "@/components/features/logo";
import { LoginForm } from "./login-form";

const POINTS: { key: "match" | "funding" | "deadlines"; icon: LucideIcon }[] = [
  { key: "match", icon: Sparkles },
  { key: "funding", icon: Wallet },
  { key: "deadlines", icon: CalendarClock },
];

// Desktop: product pitch on the left, sign-in on the right. Phones get the card alone.
export default async function LoginPage() {
  const t = await getTranslations("login.hero");
  return (
    <main className="relative isolate grid min-h-dvh lg:grid-cols-[1.1fr_1fr]">
      <Backdrop />
      <section className="hidden flex-col justify-between border-e bg-card/30 p-12 lg:flex xl:p-16">
        <Logo className="text-xl" />
        <div className="max-w-lg">
          <h2 className="text-4xl font-semibold tracking-tight text-balance xl:text-5xl">{t("title")}</h2>
          <ul className="mt-10 space-y-6">
            {POINTS.map(({ key, icon: Icon }) => (
              <li key={key} className="flex gap-4">
                <span className="grid size-11 shrink-0 place-items-center rounded-xl bg-primary/15 text-primary">
                  <Icon className="size-5" aria-hidden />
                </span>
                <div>
                  <p className="font-medium">{t(`points.${key}.h`)}</p>
                  <p className="mt-1 text-sm text-muted-foreground">{t(`points.${key}.p`)}</p>
                </div>
              </li>
            ))}
          </ul>
        </div>
        <p className="tabular text-xs text-muted-foreground">© 2026 Agent Abroad</p>
      </section>
      <div className="grid place-items-center px-4 py-12">
        <LoginForm />
      </div>
    </main>
  );
}
