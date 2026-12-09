"use client";

import { useEffect, useReducer, useRef, useState } from "react";

import { useRouter } from "next/navigation";

import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { t } from "@/i18n";
import { api } from "@/lib/api";
import { auth } from "@/lib/auth";
import { isModernInterface } from "@/lib/preferences/interface-mode";

import { initialSetupPageState, setupPageReducer } from "./_state/setup-page.reducer";
import ClassicSetup from "./classic-setup";

export default function SetupPage() {
  const [modern, setModern] = useState<boolean | null>(null);
  useEffect(() => setModern(isModernInterface()), []);
  if (modern === null) return null;
  return modern ? <ModernSetup /> : <ClassicSetup />;
}

function RequiredLabel({ htmlFor, children }: { htmlFor: string; children: React.ReactNode }) {
  return (
    <Label htmlFor={htmlFor}>
      {children}
      <span className="rounded bg-muted px-1.5 py-0.5 text-xs font-normal text-muted-foreground">{t("Required")}</span>
    </Label>
  );
}

function ModernSetup() {
  const router = useRouter();
  const [state, dispatch] = useReducer(setupPageReducer, initialSetupPageState);
  const { password, confirm, setupToken } = state.form;
  const [complete, setComplete] = useState(false);
  // when the initialization state cannot be fetched, do not default to "not initialized" — that would show the setup form to an
  // instance that already has a password, and following it would overwrite the original. Close the entrance instead.
  const { checking, unavailable, submitting: loading, error } = state.status;

  useEffect(() => {
    api
      .authStatus()
      .then(({ initialized }) => {
        if (initialized) router.replace("/login");
      })
      .catch((err) => {
        dispatch({
          type: "statusCheckFailed",
          error: err instanceof Error ? err.message : t("Unable to connect to the backend service"),
        });
      })
      .finally(() => dispatch({ type: "statusChecked" }));
  }, [router]);

  const [failedAttempts, setFailedAttempts] = useState(0);
  const summaryRef = useRef<HTMLElement>(null);
  useEffect(() => {
    if (failedAttempts) summaryRef.current?.focus();
  }, [failedAttempts]);

  const passwordTooShort = [...password].length < 12;
  const passwordTooLong = new TextEncoder().encode(password).length > 72;
  let nextAction = t("Set password and sign in");
  if (!setupToken.trim()) nextAction = t("Setup token");
  else if (!password || passwordTooShort || passwordTooLong) nextAction = t("New password");
  else if (password !== confirm) nextAction = t("Confirm password");

  const tokenError = setupToken.trim() ? "" : t("Enter your setup token.");
  const passwordError = passwordTooShort
    ? t("Password must be at least 12 characters")
    : passwordTooLong
      ? t("Use a password of 72 UTF-8 bytes or fewer.")
      : "";
  const confirmError = !confirm
    ? t("Enter the password again")
    : password !== confirm
      ? t("The two passwords do not match")
      : "";
  const issues = [
    { id: "setup-token", label: t("Setup token"), message: tokenError },
    { id: "password", label: t("New password"), message: passwordError },
    { id: "confirm", label: t("Confirm password"), message: confirmError },
  ].filter((issue) => issue.message);

  async function handleSubmit(e: React.FormEvent) {
    e.preventDefault();
    if (issues.length) {
      dispatch({ type: "validationFailed", error: "" });
      setFailedAttempts((attempt) => attempt + 1);
      return;
    }
    dispatch({ type: "submitStarted" });
    try {
      const { token } = await api.initPassword(password, setupToken.trim());
      auth.setToken(token);
      dispatch({ type: "formFieldChanged", patch: { password: "", confirm: "", setupToken: "" } });
      setComplete(true);
    } catch (err) {
      dispatch({ type: "submitFailed", error: err instanceof Error ? err.message : t("Initialization failed") });
    } finally {
      dispatch({ type: "submitFinished" });
    }
  }

  if (checking)
    return (
      <p role="status" className="p-8">
        {t("Checking login state…")}
      </p>
    );

  if (complete)
    return (
      <main className="mx-auto flex min-h-dvh max-w-md flex-col justify-center gap-4 p-6">
        <h1 className="text-2xl font-semibold">{t("Administrator setup complete")}</h1>
        <p role="status">{t("You are signed in as ARTEX. Use your new password next time you sign in.")}</p>
        <Button autoFocus onClick={() => router.replace("/dashboard")}>
          {t("Open the dashboard")}
        </Button>
      </main>
    );

  return (
    <div className="flex min-h-dvh">
      {/* Left panel */}
      <div className="hidden flex-col items-center justify-center bg-primary p-12 text-center lg:flex lg:w-1/3">
        <div className="relative flex items-center justify-center">
          <div className="absolute size-80 rounded-full border border-primary-foreground/10" />
          <div className="absolute size-60 rounded-full border border-primary-foreground/15" />
          <div className="absolute size-40 rounded-full border border-primary-foreground/20" />
          {/* eslint-disable-next-line @next/next/no-img-element */}
          <picture className="contents">
            <source srcSet="/logo.webp" type="image/webp" />
            <img src="/logo.png" alt="ARTEX" width={160} height={160} className="relative brightness-0 invert" />
          </picture>
        </div>
      </div>

      {/* Right panel */}
      <div className="flex w-full items-center justify-center bg-background p-8 lg:w-2/3">
        <div className="w-full max-w-md space-y-6 py-6">
          <div className="space-y-4 text-center">
            <h1 className="text-2xl font-medium tracking-tight">
              {unavailable ? t("Cannot confirm initialization state") : t("Set initial password")}
            </h1>
            <p className="mx-auto max-w-xl text-muted-foreground">
              {unavailable
                ? t(
                    "The backend or database is temporarily unavailable. To avoid overwriting a password already set on this instance, setup is temporarily closed — restore the service and try again.",
                  )
                : t("Set up the ARTEX administrator account using the startup token and a new password.")}
            </p>
          </div>
          {unavailable ? (
            <div className="flex flex-col gap-4">
              {error && <p className="text-center text-sm text-destructive">{error}</p>}
              <Button type="button" className="w-full" onClick={() => window.location.reload()}>
                {t("Retry")}
              </Button>
            </div>
          ) : (
            <form noValidate onSubmit={handleSubmit} className="flex flex-col gap-4">
              {failedAttempts > 0 && issues.length > 0 && (
                <section
                  ref={summaryRef}
                  tabIndex={-1}
                  aria-labelledby="validation-heading"
                  className="rounded-md border border-destructive p-3 text-sm"
                >
                  <h2 id="validation-heading" className="font-semibold">
                    {t("Check the following fields")}
                  </h2>
                  <ul className="mt-1 list-inside list-disc">
                    {issues.map((issue) => (
                      <li key={issue.id}>
                        <a href={`#${issue.id}`} className="underline">
                          {issue.label}
                        </a>
                      </li>
                    ))}
                  </ul>
                </section>
              )}
              <p role="status" className="rounded-md border-s-4 border-primary bg-muted px-3 py-2 text-sm font-medium">
                {t("Next step: {action}", { action: nextAction })}
              </p>
              <div className="space-y-1.5">
                <h2 className="font-semibold">{t("1. Find your setup token")}</h2>
                <p id="token-help" className="text-sm text-muted-foreground">
                  {t(
                    "Copy the token from the [auth] line in the server startup console. If ARTEX_SETUP_TOKEN is set, use its value.",
                  )}
                </p>
                <details className="text-sm">
                  <summary className="cursor-pointer">{t("Using Docker Compose?")}</summary>
                  <code className="block py-2">docker compose logs artex</code>
                </details>
                <RequiredLabel htmlFor="setup-token">{t("Setup token")}</RequiredLabel>
                <Input
                  id="setup-token"
                  type="password"
                  pattern={String.raw`.*\S.*`}
                  className="min-h-11"
                  aria-invalid={Boolean(failedAttempts && tokenError)}
                  aria-describedby={failedAttempts && tokenError ? "token-help setup-token-error" : "token-help"}
                  required
                  value={setupToken}
                  onChange={(e) => dispatch({ type: "formFieldChanged", patch: { setupToken: e.target.value } })}
                  placeholder={t("Printed in the server log at startup")}
                  autoComplete="off"
                />
                {failedAttempts > 0 && tokenError && (
                  <p id="setup-token-error" className="text-sm text-destructive">
                    {tokenError}
                  </p>
                )}
              </div>
              <div className="space-y-1.5">
                <h2 className="font-semibold">{t("2. Create your sign-in password")}</h2>
                <p id="password-help" className="text-sm text-muted-foreground">
                  {t("At least 12 characters")} · {t("Use a password of 72 UTF-8 bytes or fewer.")}
                </p>
                <RequiredLabel htmlFor="password">{t("New password")}</RequiredLabel>
                <Input
                  id="password"
                  className="min-h-11"
                  aria-invalid={Boolean(failedAttempts && passwordError)}
                  aria-describedby={failedAttempts && passwordError ? "password-help password-error" : "password-help"}
                  required
                  type="password"
                  value={password}
                  onChange={(e) => dispatch({ type: "formFieldChanged", patch: { password: e.target.value } })}
                  placeholder={t("At least 12 characters")}
                  autoComplete="new-password"
                />
                {failedAttempts > 0 && passwordError && (
                  <p id="password-error" className="text-sm text-destructive">
                    {passwordError}
                  </p>
                )}
              </div>
              <div className="space-y-1.5">
                <RequiredLabel htmlFor="confirm">{t("Confirm password")}</RequiredLabel>
                <Input
                  id="confirm"
                  className="min-h-11"
                  aria-invalid={Boolean(failedAttempts && confirmError)}
                  aria-describedby={failedAttempts && confirmError ? "confirm-error" : undefined}
                  required
                  type="password"
                  value={confirm}
                  onChange={(e) => dispatch({ type: "formFieldChanged", patch: { confirm: e.target.value } })}
                  placeholder={t("Enter the password again")}
                  autoComplete="new-password"
                />
                {failedAttempts > 0 && confirmError && (
                  <p id="confirm-error" className="text-sm text-destructive">
                    {confirmError}
                  </p>
                )}
              </div>
              {error && (
                <p role="alert" className="text-sm text-destructive">
                  {error}
                </p>
              )}
              <Button type="submit" className="min-h-11 w-full" disabled={loading}>
                {loading ? t("Saving...") : t("Set password and sign in")}
              </Button>
              <p className="rounded-md border bg-muted/40 px-3 py-2 text-xs text-muted-foreground">
                {t(
                  "Traffic capture is off by default. Enable it in System settings after setup if you need provable HTTP findings — captured traffic is required for findings to prove goals.",
                )}
              </p>
            </form>
          )}
        </div>
      </div>
    </div>
  );
}
