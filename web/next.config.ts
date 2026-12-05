import type { NextConfig } from "next";
import createNextIntlPlugin from "next-intl/plugin";

const withNextIntl = createNextIntlPlugin();

const nextConfig: NextConfig = {
  // shortcut: cacheComponents is off because the locale cookie is read in the root layout and every
  // screen is per-user data fetched client-side. Turn it on (with [locale] routing + Suspense) if
  // static shells become worth it.
  turbopack: {
    rules: {
      "*.css": {
        loaders: ["@tailwindcss/turbopack"],
        as: "*.css",
      },
    },
  },
};

export default withNextIntl(nextConfig);
