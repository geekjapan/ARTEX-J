import "@testing-library/jest-dom/vitest";
import { cleanup, fireEvent, render, screen, waitFor } from "@testing-library/react";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { api } from "@/lib/api";
import type { Activity } from "@/lib/types";
import { Transcript } from "./transcript";

const translate = vi.hoisted(() => (key: string) => key);
vi.mock("next-intl", () => ({ useTranslations: () => translate }));
vi.mock("@/components/markdown", () => ({ Markdown: () => null }));
vi.mock("@/components/approval-records", () => ({ ApprovalDetail: () => null }));
vi.mock("@/lib/api", () => ({ api: { interceptGetOne: vi.fn(), interceptDecide: vi.fn() } }));
const activity: Activity = {
  seq: 1,
  worker: "worker",
  ts: "2026-10-21T00:00:00Z",
  kind: "intercept_request",
  summary: "任意の表示文 (#999)",
};
const detail = JSON.stringify({ pending_id: 42, tool: "Bash", input: { command: "echo ok" } });
beforeEach(() => {
  vi.resetAllMocks();
  vi.mocked(api.interceptGetOne).mockResolvedValue({
    id: 42,
    agent_name: "worker",
    tool_name: "Bash",
    tool_input: {},
    status: "pending",
    reason: "",
    created_at: activity.ts,
  });
  vi.mocked(api.interceptDecide).mockResolvedValue({ ok: true });
});
afterEach(cleanup);
it("uses the structured approval ID instead of parsing displayed text", async () => {
  render(<Transcript activity={[activity]} fetchDetail={vi.fn().mockResolvedValue(detail)} />);
  await waitFor(() => expect(api.interceptGetOne).toHaveBeenCalledWith(42));
  fireEvent.click(screen.getByRole("button", { name: "approval.allow" }));
  await waitFor(() => expect(api.interceptDecide).toHaveBeenCalledWith(42, "allowed"));
});
it("can retry a failed detail load before an approval ID is available", async () => {
  const load = vi.fn().mockRejectedValueOnce(new Error("detail unavailable")).mockResolvedValue(detail);
  render(<Transcript activity={[activity]} fetchDetail={load} />);
  expect(await screen.findByRole("alert")).toHaveTextContent("detail unavailable");
  expect(api.interceptGetOne).not.toHaveBeenCalled();
  fireEvent.click(screen.getByRole("button", { name: "approval.retry" }));
  await waitFor(() => expect(api.interceptGetOne).toHaveBeenCalledWith(42));
});
