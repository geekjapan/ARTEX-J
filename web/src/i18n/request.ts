import { getRequestConfig } from "next-intl/server";

import { type Locale, resolveLocale } from "./config";

const loaders: Record<Locale, () => Promise<{ default: Record<string, unknown> }>> = {
  en: () => import("../../messages/en.json"),
  ja: () => import("../../messages/ja.json"),
};

export default getRequestConfig(async () => {
  const locale = resolveLocale();
  const messages = (await loaders[locale]()).default;
  return { locale, messages };
});
