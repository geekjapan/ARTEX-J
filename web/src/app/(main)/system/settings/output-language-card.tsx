"use client";

import * as React from "react";

import { LanguagesIcon } from "lucide-react";
import { toast } from "sonner";

import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { Label } from "@/components/ui/label";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";
import { LOCALES, t } from "@/i18n";
import { api } from "@/lib/api";

// Mirrors config.SupportedLanguages in config/config.go. Labels are the
// languages' own names, shared with the interface language control.
const languages = ["en", "ja"].map((code) => ({
  code,
  label: LOCALES.find((l) => l.code === code)?.label ?? code,
}));

// OutputLanguageCard sets the server-wide output_language setting. It is
// separate from the interface language, which is a per-browser preference.
export function OutputLanguageCard() {
  const [language, setLanguage] = React.useState("");
  const [state, setState] = React.useState<"loading" | "ready" | "error">("loading");
  const [saving, setSaving] = React.useState(false);

  React.useEffect(() => {
    api
      .settings()
      .then((s) => {
        setLanguage(s.output_language ?? "");
        setState("ready");
      })
      .catch(() => setState("error"));
  }, []);

  const save = (value: string) => {
    setSaving(true);
    api
      .setSettings({ output_language: value })
      .then((s) => {
        const saved = s.output_language ?? value;
        setLanguage(saved);
        toast.success(
          t("Output language set to {language}", {
            language: languages.find((l) => l.code === saved)?.label ?? saved,
          }),
        );
      })
      .catch((e) => toast.error(t("Save failed: {error}", { error: (e as Error).message })))
      .finally(() => setSaving(false));
  };

  return (
    <Card className="mb-4 break-inside-avoid md:mb-6">
      <CardHeader>
        <CardTitle className="flex items-center gap-2 text-base">
          <LanguagesIcon className="size-4" />
          {t("Output language")}
        </CardTitle>
        <CardDescription>
          {t(
            "Language of agent-generated reports, summaries and chat replies, and of server messages and status labels. It applies to the whole server, takes precedence over ARTEX_LANG and the config file, and takes effect from the next agent turn. The interface language is a separate per-browser choice under Preferences.",
          )}
        </CardDescription>
      </CardHeader>
      <CardContent className="flex items-center justify-between gap-4">
        <Label htmlFor="output-language" className="text-sm font-normal text-muted-foreground">
          {t("Language")}
        </Label>
        <Select value={language} disabled={state !== "ready" || saving} onValueChange={save}>
          <SelectTrigger id="output-language" className="w-48 shrink-0">
            <SelectValue placeholder={state === "loading" ? t("Loading…") : t("Output language unavailable")} />
          </SelectTrigger>
          <SelectContent>
            {languages.map((l) => (
              <SelectItem key={l.code} value={l.code}>
                {l.label}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>
      </CardContent>
    </Card>
  );
}
