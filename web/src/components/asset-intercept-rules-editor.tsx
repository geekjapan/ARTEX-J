"use client";

import * as React from "react";

import { PlusIcon, Trash2Icon } from "lucide-react";

import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { NativeSelect, NativeSelectOption } from "@/components/ui/native-select";
import { t } from "@/i18n";
import type { AssetInterceptKind, AssetInterceptRuleInput } from "@/lib/types";

// Uses NativeSelect (a native <select>) instead of shadcn Select: this editor is used inside a Sheet drawer,
// the shadcn Select dropdown portals to body and an outside click would trigger the drawer's "close on outside click" and close it by mistake; a native dropdown has no such issue.
export const ASSET_INTERCEPT_KIND_OPTIONS: {
  value: AssetInterceptKind;
  label: string;
  placeholder: string;
}[] = [
  { value: "exact_domain", label: t("Domain (exact)"), placeholder: "example.gov.cn" },
  { value: "exact_ip", label: t("IP (exact)"), placeholder: "203.0.113.10" },
  { value: "exact_url", label: t("URL (exact)"), placeholder: "https://example.com/login" },
  { value: "domain_suffix", label: t("Domain (suffix)"), placeholder: "example.com" },
  { value: "fuzzy_domain", label: t("Domain (fuzzy)"), placeholder: ".gov.cn" },
  { value: "fuzzy_ip", label: t("IP (fuzzy)"), placeholder: "203.0.113." },
  { value: "fuzzy_url", label: t("URL (fuzzy)"), placeholder: "/admin" },
  { value: "cidr", label: t("CIDR range"), placeholder: "192.168.0.0/16" },
];

// AssetInterceptRulesEditor is a controlled multi-row editor for block/allow rules (block/allow +
// type + match content + note), with no built-in persistence — the parent decides when to submit.
export function AssetInterceptRulesEditor({
  value,
  onChange,
}: {
  value: AssetInterceptRuleInput[];
  onChange: (v: AssetInterceptRuleInput[]) => void;
}) {
  // Rows get stable keys so removing a preceding row keeps the surviving inputs (and
  // their focus) attached to the right rule; a new value from the parent rekeys.
  const [state, setState] = React.useState(() => ({
    source: value,
    rows: value.map((rule, key) => ({ key, rule })),
    nextKey: value.length,
  }));
  if (state.source !== value) {
    setState({
      source: value,
      rows: value.map((rule, index) => ({ key: state.nextKey + index, rule })),
      nextKey: state.nextKey + value.length,
    });
  }
  function commit(rows: typeof state.rows, nextKey = state.nextKey) {
    const source = rows.map(({ rule }) => rule);
    setState({ source, rows, nextKey });
    onChange(source);
  }
  function update(key: number, patch: Partial<AssetInterceptRuleInput>) {
    commit(state.rows.map((row) => (row.key === key ? { ...row, rule: { ...row.rule, ...patch } } : row)));
  }
  function remove(key: number) {
    commit(state.rows.filter((row) => row.key !== key));
  }
  function add() {
    commit(
      [
        ...state.rows,
        { key: state.nextKey, rule: { action: "block", kind: "fuzzy_domain", pattern: "", note: "", enabled: true } },
      ],
      state.nextKey + 1,
    );
  }
  return (
    <div className="grid gap-2">
      {state.rows.map(({ rule: r, key }) => {
        const ph = ASSET_INTERCEPT_KIND_OPTIONS.find((o) => o.value === r.kind)?.placeholder ?? "";
        return (
          <div key={key} className="flex items-center gap-2">
            <NativeSelect
              size="sm"
              className="w-[84px] shrink-0"
              value={r.action}
              onChange={(e) => update(key, { action: e.target.value as "block" | "allow" })}
            >
              <NativeSelectOption value="block">{t("Block")}</NativeSelectOption>
              <NativeSelectOption value="allow">{t("Allow")}</NativeSelectOption>
            </NativeSelect>
            <NativeSelect
              size="sm"
              className="w-[120px] shrink-0"
              value={r.kind}
              onChange={(e) => update(key, { kind: e.target.value as AssetInterceptKind })}
            >
              {ASSET_INTERCEPT_KIND_OPTIONS.map((o) => (
                <NativeSelectOption key={o.value} value={o.value}>
                  {o.label}
                </NativeSelectOption>
              ))}
            </NativeSelect>
            <Input
              className="flex-1"
              placeholder={ph}
              value={r.pattern}
              onChange={(e) => update(key, { pattern: e.target.value })}
            />
            <Input
              className="w-[120px] shrink-0"
              placeholder={t("Note (optional)")}
              value={r.note}
              onChange={(e) => update(key, { note: e.target.value })}
            />
            <Button
              type="button"
              size="icon"
              variant="ghost"
              className="text-destructive hover:text-destructive size-8 shrink-0"
              onClick={() => remove(key)}
            >
              <Trash2Icon className="size-4" />
            </Button>
          </div>
        );
      })}
      <Button type="button" size="sm" variant="outline" className="w-fit" onClick={add}>
        <PlusIcon className="size-4" /> {t("Add row")}
      </Button>
    </div>
  );
}
