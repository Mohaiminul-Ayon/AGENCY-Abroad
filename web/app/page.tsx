import { getTranslations } from "next-intl/server";
import { AppShell } from "@/components/features/app-shell";
import { createClient } from "@/lib/supabase/server";
import { Dashboard } from "./dashboard";

export default async function HomePage() {
  const t = await getTranslations("home");
  const { data } = await (await createClient()).auth.getClaims();
  const email = typeof data?.claims?.email === "string" ? data.claims.email : "";

  return (
    <AppShell>
      <div className="mx-auto w-full max-w-5xl">
        <h1 className="text-2xl font-semibold tracking-tight lg:text-3xl">{t("welcome")}</h1>
        {email && <p className="mt-1 text-sm text-muted-foreground">{email}</p>}
        <Dashboard />
      </div>
    </AppShell>
  );
}
