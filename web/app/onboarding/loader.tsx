"use client";

import dynamic from "next/dynamic";

// Client-only: the wizard restores its draft from localStorage on first render.
export const OnboardingLoader = dynamic(() => import("./onboarding"), { ssr: false });
