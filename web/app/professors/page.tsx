import { getTranslations } from "next-intl/server";
import { AppShell } from "@/components/features/app-shell";
import { ProfessorsView } from "./professors-view";

export const metadata = { title: "Professors · Agent Abroad" };

export default async function ProfessorsPage() {
  const t = await getTranslations("professors");
  return (
    <AppShell>
      <div className="mx-auto w-full max-w-6xl">
        <h1 className="text-2xl font-semibold tracking-tight lg:text-3xl">{t("title")}</h1>
        <p className="mt-1 max-w-2xl text-sm text-muted-foreground">{t("body")}</p>
        <ProfessorsView />
      </div>
    </AppShell>
  );
}
