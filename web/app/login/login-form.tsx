"use client";

import { m, useReducedMotion } from "motion/react";
import { Loader2 } from "lucide-react";
import { useTranslations } from "next-intl";
import Link from "next/link";
import { useEffect, useState } from "react";
import { toast } from "sonner";
import { LanguageSwitch } from "@/components/features/language-switch";
import { Logo } from "@/components/features/logo";
import { BorderBeam } from "@/components/magicui/border-beam";
import { Button } from "@/components/ui/button";
import { container, fadeUp, tap } from "@/lib/motion";
import { createClient } from "@/lib/supabase/client";

export function LoginForm() {
  const t = useTranslations("login");
  const tApp = useTranslations("app");
  const tLegal = useTranslations("legal");
  const reduce = useReducedMotion();
  const [pending, setPending] = useState(false);

  // /auth/callback sends failed sign-ins here as ?error=link&message=<Supabase's error>.
  useEffect(() => {
    const params = new URLSearchParams(window.location.search);
    if (params.get("error") === "link") {
      const message = params.get("message");
      toast.error(t("errorLink"), message ? { description: message } : undefined);
      window.history.replaceState(null, "", "/login");
    }
  }, [t]);

  async function signIn() {
    setPending(true);
    // On success the browser leaves for Google, so `pending` only needs resetting on error.
    const { error } = await createClient().auth.signInWithOAuth({
      provider: "google",
      options: { redirectTo: `${window.location.origin}/auth/callback` },
    });
    if (error) {
      console.error("signInWithOAuth", error.status, error.code, error.message);
      setPending(false);
      toast.error(t("error"), { description: error.message });
    }
  }

  return (
    <m.div variants={container} initial="hidden" animate="show" className="w-full max-w-sm">
      {/* The desktop hero already shows the logo and pitch. */}
      <m.header variants={fadeUp} className="mb-8 flex flex-col items-center gap-3 text-center lg:hidden">
        <Logo className="text-2xl" />
        <p className="max-w-xs text-sm text-balance text-muted-foreground">{tApp("tagline")}</p>
      </m.header>

      <m.section
        variants={fadeUp}
        className="relative flex flex-col gap-5 overflow-hidden rounded-2xl border bg-card/80 p-6 shadow-xl shadow-black/5 backdrop-blur-xl dark:shadow-[0_0_60px_-20px_var(--primary)]"
      >
        <div className="space-y-1.5">
          <h1 className="text-lg font-semibold">{t("title")}</h1>
          <p className="text-sm text-muted-foreground">{t("subtitle")}</p>
        </div>
        <m.div {...tap}>
          <Button
            type="button"
            variant="outline"
            onClick={signIn}
            disabled={pending}
            className="h-11 w-full rounded-xl text-sm"
          >
            {pending ? <Loader2 className="animate-spin" aria-hidden /> : <GoogleIcon />}
            {pending ? t("redirecting") : t("google")}
          </Button>
        </m.div>
        {/* The screen's one Magic UI highlight (design.md §3); hidden for reduced motion. */}
        {!reduce && <BorderBeam size={140} duration={9} colorFrom="var(--primary)" colorTo="var(--highlight)" />}
      </m.section>

      <m.div variants={fadeUp} className="mt-6 flex flex-col items-center gap-4">
        <LanguageSwitch />
        <nav className="flex gap-4 text-xs text-muted-foreground">
          <Link href="/privacy" className="hover:text-foreground">{tLegal("privacyLink")}</Link>
          <Link href="/terms" className="hover:text-foreground">{tLegal("termsLink")}</Link>
        </nav>
      </m.div>
    </m.div>
  );
}

function GoogleIcon() {
  return (
    <svg viewBox="0 0 24 24" aria-hidden className="size-4">
      <path fill="#4285F4" d="M23.5 12.27c0-.79-.07-1.54-.2-2.27H12v4.3h6.45a5.52 5.52 0 0 1-2.4 3.62v3h3.88c2.27-2.09 3.57-5.17 3.57-8.65Z" />
      <path fill="#34A853" d="M12 24c3.24 0 5.96-1.07 7.94-2.9l-3.88-3c-1.08.72-2.45 1.15-4.06 1.15-3.12 0-5.77-2.11-6.71-4.95H1.28v3.1A12 12 0 0 0 12 24Z" />
      <path fill="#FBBC05" d="M5.29 14.3a7.2 7.2 0 0 1 0-4.6V6.6H1.28a12 12 0 0 0 0 10.8l4.01-3.1Z" />
      <path fill="#EA4335" d="M12 4.75c1.77 0 3.35.61 4.6 1.8l3.44-3.44A11.97 11.97 0 0 0 1.28 6.6l4.01 3.1C6.23 6.86 8.88 4.75 12 4.75Z" />
    </svg>
  );
}
