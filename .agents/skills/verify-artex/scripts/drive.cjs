#!/usr/bin/env node
const assert = require("node:assert/strict");
const fs = require("node:fs/promises");
const path = require("node:path");
const [library, origin, feature, directory] = process.argv.slice(2);
const { chromium } = require(library);

async function run() {
  const browser = await chromium.launch({
    executablePath: process.env.CHROMIUM_BIN || "/usr/bin/chromium",
    args: ["--no-sandbox"],
  });
  const context = await browser.newContext({ locale: "ja-JP", serviceWorkers: "block" });
  const unexpected = [];
  const page = await context.newPage();
  page.setDefaultTimeout(15000);
  await context.route("**/*", async route => {
    const url = new URL(route.request().url());
    if (url.origin !== origin || url.pathname.startsWith("/api/")) {
      unexpected.push(url.origin + url.pathname);
      return route.abort();
    }
    return route.continue();
  });
  const snapshot = async name => {
    await page.screenshot({ path: path.join(directory, name + ".png") });
    await fs.writeFile(path.join(directory, name + ".aria.txt"), await page.locator("body").ariaSnapshot());
  };
  const toggle = page.getByRole("switch", { name: "モダン表示" });
  const dialog = page.getByRole("dialog", { name: "使い方のヒント" });
  const openTips = page.getByRole("button", { name: "使い方のヒント" });
  const pending = page.getByRole("link", { name: "承認待ちの1件を確認", exact: true });
  const at = pathname => page.waitForFunction(expected => window.location.pathname.replace(/\/$/, "") === expected, pathname);
  try {
    await context.tracing.start({ screenshots: true, snapshots: true, sources: false });
    await page.goto(origin, { waitUntil: "commit" });
    await at("/function/tasks");
    await page.getByRole("link", { name: "Perimeter recon", exact: true }).waitFor();
    assert.equal(await toggle.getAttribute("aria-checked"), "false");
    await snapshot("01-doctor-classic");
    if (feature === "mode") {
      await toggle.click();
      assert.equal(await page.locator("thead th").nth(1).innerText(), "名前");
      await page.getByRole("button", { name: "新規タスク", exact: true }).click();
      const sheet = page.getByRole("dialog");
      const field = sheet.locator("textarea").first();
      await field.fill("未保存の画面検証");
      await snapshot("02-sheet-before");
      await sheet.getByRole("switch", { name: "モダン表示" }).click();
      assert.equal(await field.inputValue(), "未保存の画面検証");
      await snapshot("03-sheet-after");
      await page.keyboard.press("Escape");
      await page.getByRole("link", { name: "Perimeter recon", exact: true }).click();
      await at("/function/tasks/detail");
      const detail = page.url();
      await toggle.click();
      assert.equal(page.url(), detail);
      await snapshot("04-detail");
      await page.goto(origin, { waitUntil: "commit" });
      await at("/dashboard");
      await openTips.waitFor();
      assert.equal(await dialog.count(), 0);
      assert.equal((await context.cookies()).find(c => c.name === "artex_interface")?.value, "modern");
    } else {
      await toggle.click();
      await page.goto(origin, { waitUntil: "commit" });
      await at("/dashboard");
      await pending.waitFor();
      assert.equal(await dialog.count(), 0);
      await snapshot("02-first-home");
      if (feature === "tips") {
        await pending.click();
        await at("/system/intercept/approvals");
        await page.goBack();
        await at("/dashboard");
        await openTips.click();
        await dialog.waitFor();
        await snapshot("03-tips");
        await page.keyboard.press("Escape");
        await dialog.waitFor({ state: "hidden" });
        await page.reload();
        await openTips.waitFor();
        assert.equal(await dialog.count(), 0);
        await openTips.click();
        await dialog.getByRole("link", { name: /脆弱性を確認/ }).click();
        await at("/function/findings");
        await page.getByRole("heading", { name: "脆弱性", exact: true }).waitFor();
      } else {
        for (const name of ["実行中の2件の進捗を確認", "実行中 2件"]) {
          await page.getByRole("link", { name, exact: true }).click();
          await at("/function/tasks");
          assert.equal(new URL(page.url()).searchParams.get("status"), "running");
          await page.getByText("目標 2/5 完了", { exact: true }).waitFor();
          assert.equal(await page.locator("tbody tr").count(), 2);
          await snapshot(name.startsWith("実行中の") ? "03-progress-primary" : "04-progress-count");
          await page.goBack();
          await at("/dashboard");
        }
      }
    }
    await snapshot("05-end");
    assert.deepEqual(unexpected, []);
    await fs.writeFile(path.join(directory, "result.json"), JSON.stringify({feature, result:"PASS", url:page.url(), unexpectedRequests:unexpected}, null, 2));
  } catch (error) {
    await snapshot("failure").catch(() => {});
    await fs.writeFile(path.join(directory, "failure.txt"), String(error) + "\n" + JSON.stringify(unexpected));
    throw error;
  } finally {
    try { await context.tracing.stop({path:path.join(directory,"trace.zip")}); }
    finally { await browser.close(); }
  }
}
run().catch(error => { console.error(error); process.exitCode = 1; });
