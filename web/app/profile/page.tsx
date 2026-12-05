import { getTranslations } from "next-intl/server";
import { AppShell } from "@/components/features/app-shell";
import { ProfileForm } from "./profile-form";

export const metadata = { title: "Profile · Agent Abroad" };

export default async function ProfilePage() {
  const t = await getTranslations("profilePage");
  return (
    <AppShell>
      <div className="mx-auto w-full max-w-5xl">
        <h1 className="text-2xl font-semibold tracking-tight lg:text-3xl">{t("title")}</h1>
        <p className="mt-1 text-sm text-muted-foreground">{t("body")}</p>
        <ProfileForm />
      </div>
    </AppShell>
  );
}
