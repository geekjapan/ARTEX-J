"use client";

import { t } from "@/i18n";
import { setModernInterface, useModernInterface } from "@/lib/preferences/interface-mode";
import { cn } from "@/lib/utils";

export function InterfaceModeToggle() {
  const modern = useModernInterface();
  return (
    <button
      type="button"
      role="switch"
      aria-checked={modern}
      aria-label={t("Modern interface")}
      onClick={() => setModernInterface(!modern)}
      className="inline-flex h-8 shrink-0 items-center gap-1.5 rounded-md border px-2 text-xs focus-visible:ring-2"
    >
      <span
        aria-hidden="true"
        className={cn(
          "flex h-3.5 w-6 items-center rounded-full p-0.5",
          modern ? "justify-end bg-primary" : "bg-muted-foreground",
        )}
      >
        <span className="size-2.5 rounded-full bg-background" />
      </span>
      {modern ? t("Modern") : t("Classic")}
    </button>
  );
}
