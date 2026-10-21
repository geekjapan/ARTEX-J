import "@testing-library/jest-dom/vitest";
import * as React from "react";
import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import type { AssetInterceptRuleInput } from "@/lib/types";
import { AssetInterceptRulesEditor } from "./asset-intercept-rules-editor";

vi.mock("next-intl", () => ({ useTranslations: () => (key: string) => key }));
afterEach(cleanup);
const rule = (pattern: string): AssetInterceptRuleInput => ({
  action: "block",
  kind: "exact_domain",
  pattern,
  note: "",
  enabled: true,
});

describe("AssetInterceptRulesEditor", () => {
  it("preserves the surviving input when a preceding row is removed", () => {
    function Editor() {
      const [value, setValue] = React.useState([rule("first.example"), rule("second.example")]);
      return <AssetInterceptRulesEditor value={value} onChange={setValue} />;
    }
    const { container } = render(<Editor />);
    const second = screen.getByDisplayValue("second.example");
    fireEvent.click(container.querySelector("button")!);
    expect(screen.queryByDisplayValue("first.example")).not.toBeInTheDocument();
    expect(screen.getByDisplayValue("second.example")).toBe(second);
    fireEvent.change(second, { target: { value: "edited.example" } });
    expect(screen.getByDisplayValue("edited.example")).toBe(second);
  });

  it("shows replacement rules from the parent and emits only API fields", () => {
    const onChange = vi.fn();
    const { rerender } = render(<AssetInterceptRulesEditor value={[rule("old.example")]} onChange={onChange} />);
    rerender(<AssetInterceptRulesEditor value={[rule("new.example")]} onChange={onChange} />);
    fireEvent.change(screen.getByDisplayValue("new.example"), { target: { value: "updated.example" } });
    expect(onChange).toHaveBeenLastCalledWith([rule("updated.example")]);
    expect(screen.queryByDisplayValue("old.example")).not.toBeInTheDocument();
  });
});
