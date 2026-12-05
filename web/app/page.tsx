import { getTranslations } from "next-intl/server";
import { AppHeader } from "@/components/features/app-header";
import { createClient } from "@/lib/supabase/server";
import { Dashboard } from "./dashboard";

export default async function HomePage() {
  const t = await getTranslations("home");
  const { data } = await (await createClient()).auth.getClaims();
  const email = typeof data?.claims?.email === "string" ? data.claims.email : "";

  return (
    <>
      <AppHeader />
      <main className="mx-auto w-full max-w-3xl flex-1 px-4 py-8">
        <h1 className="text-2xl font-semibold tracking-tight">{t("welcome")}</h1>
        {email && <p className="mt-1 text-sm text-muted-foreground">{email}</p>}
        <Dashboard />
      </main>
    </>
  );
}
