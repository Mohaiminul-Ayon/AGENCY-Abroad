import { NextResponse, type NextRequest } from "next/server";
import { createClient } from "@/lib/supabase/server";

// Google sign-in (via Supabase) lands here with ?code=…; exchanging it sets the session cookie (PKCE).
export async function GET(request: NextRequest) {
  const params = request.nextUrl.searchParams;
  const code = params.get("code");
  // Supabase reports failures (e.g. "Signups not allowed") as ?error_description=… instead of a code.
  let message = params.get("error_description") ?? "";
  if (code) {
    const supabase = await createClient();
    const { error } = await supabase.auth.exchangeCodeForSession(code);
    if (!error) return NextResponse.redirect(new URL("/", request.url));
    message = error.message;
  }
  console.error("auth callback failed:", message || "no code");
  const url = new URL("/login", request.url);
  url.searchParams.set("error", "link");
  if (message) url.searchParams.set("message", message.slice(0, 200));
  return NextResponse.redirect(url);
}
