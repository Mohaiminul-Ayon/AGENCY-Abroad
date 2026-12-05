import type en from "./messages/en.json";
import type { Locale } from "./i18n/request";

declare module "next-intl" {
  interface AppConfig {
    Locale: Locale;
    Messages: typeof en;
  }
}
