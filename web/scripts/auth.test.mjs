import ts from "typescript";

import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { test } from "node:test";
import vm from "node:vm";

const output = ts.transpileModule(readFileSync(new URL("../src/lib/auth.ts", import.meta.url), "utf8"), {
  compilerOptions: { module: ts.ModuleKind.CommonJS, target: ts.ScriptTarget.ES2022 },
}).outputText;

test("HTTPS marks the session cookie Secure while local HTTP remains usable", () => {
  for (const protocol of ["https:", "http:"]) {
    const storage = new Map();
    const document = { cookie: "" };
    const exports = {};
    vm.runInNewContext(output, {
      exports,
      document,
      window: { location: { protocol } },
      localStorage: { setItem: (k, v) => storage.set(k, v) },
    });
    exports.auth.setToken("synthetic-session");
    assert.equal(storage.get("artex_token"), "synthetic-session");
    assert.equal(document.cookie.includes("; Secure"), protocol === "https:");
    assert.ok(document.cookie.includes("SameSite=Lax"));
  }
});

test("the route-guard cookie is a marker and never carries the session token", () => {
  const storage = new Map();
  const document = { cookie: "" };
  const exports = {};
  vm.runInNewContext(output, {
    exports,
    document,
    window: { location: { protocol: "https:" } },
    localStorage: { setItem: (k, v) => storage.set(k, v) },
  });
  exports.auth.setToken("synthetic.session.token");
  assert.equal(storage.get("artex_token"), "synthetic.session.token");
  assert.ok(document.cookie.startsWith("artex_token=1;"), document.cookie);
  assert.ok(!document.cookie.includes("synthetic"), document.cookie);
});

// http() from api.ts against a backend that answers 401 to everything.
function apiAnswering401() {
  const storage = new Map([["artex_token", "synthetic-session"]]);
  const window = { location: { protocol: "http:", href: "/current" } };
  const exports = {};
  const apiOutput = ts.transpileModule(readFileSync(new URL("../src/lib/api.ts", import.meta.url), "utf8"), {
    compilerOptions: { module: ts.ModuleKind.CommonJS, target: ts.ScriptTarget.ES2022 },
  }).outputText;
  vm.runInNewContext(apiOutput, {
    exports,
    window,
    document: { cookie: "" },
    localStorage: { getItem: (k) => storage.get(k) ?? null, removeItem: (k) => storage.delete(k) },
    require(name) {
      if (name === "@/lib/mock/enabled") return { MOCK: false };
      if (name === "@/lib/mock/handler") return { mockHandle: () => assert.fail("unexpected mock request") };
      if (name === "@/lib/sse") return { SSEStream: class {} };
      if (name === "@/i18n") return { t: (key) => key };
      throw new Error("Unexpected import: " + name);
    },
    fetch: async () => ({ ok: false, status: 401, json: async () => ({ error: "server says no" }) }),
  });
  return { api: exports.api, storage, window };
}

test("a wrong password (401 from /auth/*) reaches the form and keeps the page and session", async () => {
  const { api, storage, window } = apiAnswering401();
  for (const call of [() => api.login("ARTEX", "wrong"), () => api.changePassword("wrong", "new-password-123")]) {
    await assert.rejects(
      call,
      (err) => err.name === "ApiError" && err.status === 401 && err.message === "server says no",
    );
    assert.equal(window.location.href, "/current");
    assert.equal(storage.get("artex_token"), "synthetic-session");
  }
});

test("a 401 from any other route clears the session and goes to /login", async () => {
  const { api, storage, window } = apiAnswering401();
  await assert.rejects(() => api.tasks(), /Unauthorized/);
  assert.equal(window.location.href, "/login");
  assert.equal(storage.has("artex_token"), false);
});
