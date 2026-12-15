#!/usr/bin/env node
// Drives one phase of a journey against the server that scripts/verify launched.
// Usage: drive.cjs <playwright-core dir> <origin> <setup|login|traffic|language> <evidence dir>
// The wrapper passes the run's secrets and endpoints in ARTEX_VERIFY_* and PGPASSWORD.
const assert = require("node:assert/strict");
const { execFileSync } = require("node:child_process");
const fsSync = require("node:fs");
const fs = require("node:fs/promises");
const path = require("node:path");
const [library, origin, phase, directory] = process.argv.slice(2);

const env = name => {
  const value = process.env["ARTEX_VERIFY_" + name];
  assert.ok(value, `ARTEX_VERIFY_${name} is required`);
  return value;
};
const chromiumPath = () => {
  const found = [process.env.CHROMIUM_BIN, "/usr/bin/chromium", "/usr/bin/chromium-browser", "/opt/pw-browsers/chromium"]
    .find(candidate => candidate && fsSync.existsSync(candidate));
  assert.ok(found, "Chromium not found. Set CHROMIUM_BIN.");
  return found;
};
// Reads the server's own PostgreSQL database: the persistence boundary behind the UI.
const sql = query =>
  execFileSync(env("PSQL_BIN"), [env("PSQL"), "-X", "-At", "-v", "ON_ERROR_STOP=1", "-c", query], { encoding: "utf8" }).trim();

async function run() {
  const version = env("VERSION");
  const password = env("PASSWORD");
  const statePath = env("STATE");
  const { chromium } = require(library);
  const browser = await chromium.launch({ executablePath: chromiumPath(), args: ["--no-sandbox"] });
  // The traffic and language phases continue in the browser profile that finished setup; the others start clean.
  const context = await browser.newContext({
    locale: "ja-JP",
    serviceWorkers: "block",
    storageState: phase === "traffic" || phase === "language" ? statePath : undefined,
  });
  const unexpected = new Set();
  const checks = [];
  // The browser may talk only to the instance. route() blocks what it can intercept. The
  // request event also sees the later hops of a redirect, which route() never does, and
  // routeWebSocket() covers sockets. A hit from any of the three fails the run.
  const here = new URL(origin).host;
  await context.route("**/*", route => {
    const url = new URL(route.request().url());
    if (url.origin !== origin) {
      unexpected.add(url.origin + url.pathname);
      return route.abort();
    }
    return route.continue();
  });
  context.on("request", request => {
    const url = new URL(request.url());
    if (/^https?:$/.test(url.protocol) && url.origin !== origin) unexpected.add(url.origin + url.pathname);
  });
  await context.routeWebSocket(/.*/, socket => {
    const url = new URL(socket.url());
    if (url.host === here) return socket.connectToServer();
    unexpected.add(url.origin + url.pathname);
    return socket.close();
  });
  const page = await context.newPage();
  page.setDefaultTimeout(15000);
  let step = 0;
  const snapshot = async name => {
    step += 1;
    const base = path.join(directory, `${phase}-${String(step).padStart(2, "0")}-${name}`);
    await page.screenshot({ path: base + ".png" });
    await fs.writeFile(base + ".aria.txt", await page.locator("body").ariaSnapshot());
  };
  const proved = message => checks.push(message);
  // Evidence of a failure must never replace the failure: the page may already be gone.
  const capture = async base => {
    await page.screenshot({ path: base + ".png" }).catch(() => {});
    const aria = await page.locator("body").ariaSnapshot({ timeout: 5000 }).catch(() => null);
    if (aria !== null) await fs.writeFile(base + ".aria.txt", aria).catch(() => {});
  };
  // A sub-feature the rest of the journey can recover from: record its failure and carry on.
  // The phase still fails at the end.
  const failures = [];
  const sub = async (id, body) => {
    try {
      await body();
    } catch (error) {
      failures.push(`${id}: ${String(error.message).split("\n")[0]}`);
      await page.waitForLoadState("load").catch(() => {});
      await capture(path.join(directory, `${phase}-failure-${id}`));
    }
  };
  const at = pathname =>
    page.waitForFunction(expected => window.location.pathname.replace(/\/$/, "") === expected, pathname);
  const answer = (method, pathname) =>
    page.waitForResponse(r => r.request().method() === method && new URL(r.url()).pathname === pathname);
  // The session is the bearer token in local storage. The cookie of the same name is only
  // a marker for the route guard, so both are read.
  const session = async () => ({
    token: await page.evaluate(() => window.localStorage.getItem("artex_token")),
    marker: (await context.cookies()).some(cookie => cookie.name === "artex_token"),
  });
  const noSession = async () => {
    const { token, marker } = await session();
    return !token && !marker;
  };
  const initialized = async () => (await (await context.request.get(origin + "/api/auth/status")).json()).initialized;
  // Signed in means the task list of the build this run made, not any page that answers.
  const signedIn = async () => {
    await at("/function/tasks");
    await page.getByRole("button", { name: "新規タスク", exact: true }).waitFor();
    const { token, marker } = await session();
    assert.ok(token && token.split(".").length === 3, "no bearer token in local storage after sign-in");
    assert.ok(marker, "no artex_token marker cookie after sign-in");
  };
  // The version string lives in the Preferences popover of the account menu.
  const account = () => page.getByRole("button", { name: "ARTEX", exact: true });
  const sameBuild = async () => {
    await account().click();
    await page.getByRole("menuitem", { name: "環境設定" }).click();
    await page.getByText(`バージョン · ${version}`).waitFor();
    await page.keyboard.press("Escape");
    await page.getByText(`バージョン · ${version}`).waitFor({ state: "hidden" });
  };
  // The password hash is on the row of the built-in administrator, not in settings.
  const storedHash = () => sql("SELECT coalesce(password_hash, '') FROM users WHERE lower(username) = 'artex'");
  let failed = null;
  let lastUrl = "";
  try {
    await context.tracing.start({ screenshots: true, snapshots: true, sources: false });

    if (phase === "setup") {
      await page.goto(origin, { waitUntil: "commit" });
      await at("/setup");
      await page.getByRole("heading", { name: "初期パスワードを設定" }).waitFor();
      const token = page.getByLabel("セットアップトークン");
      const submit = page.getByRole("button", { name: "パスワードを設定してログイン" });
      assert.equal(await initialized(), false);
      assert.equal(storedHash(), "");
      await snapshot("doctor-first-run");
      proved("a fresh database sends the root URL to /setup with no password stored");

      await token.fill("not-the-setup-token");
      await page.getByLabel("新しいパスワード").fill(password);
      await page.getByLabel("パスワード（確認）").fill(password);
      let [response] = await Promise.all([answer("POST", "/api/auth/init"), submit.click()]);
      assert.equal(response.status(), 403);
      await at("/setup");
      await token.waitFor();
      assert.equal(await initialized(), false);
      assert.equal(storedHash(), "");
      assert.ok(await noSession(), "a session was left behind");
      await snapshot("wrong-token-rejected");
      proved("a wrong setup token is refused (403) and stores nothing");

      await token.fill(env("SETUP_TOKEN"));
      [response] = await Promise.all([answer("POST", "/api/auth/init"), submit.click()]);
      assert.equal(response.status(), 200);
      await signedIn();
      await sameBuild();
      const hash = storedHash();
      assert.match(hash, /^\$2[aby]\$\d\d\$.{53}$/);
      assert.ok(!hash.includes(password));
      assert.equal(await initialized(), true);
      await snapshot("signed-in");
      proved("the right token stores a bcrypt hash in PostgreSQL and signs the administrator in");

      await page.goto(origin + "/setup/", { waitUntil: "commit" });
      await signedIn();
      await snapshot("setup-closed");
      proved("/setup no longer offers the form once a password exists");
      await context.storageState({ path: statePath });
    }

    if (phase === "login") {
      await page.goto(origin, { waitUntil: "commit" });
      await at("/login");
      await page.getByRole("heading", { name: "ログイン" }).waitFor();
      const field = page.getByLabel("パスワード", { exact: true });
      const signIn = page.getByRole("button", { name: "ログイン", exact: true });
      assert.equal(await initialized(), true);
      assert.ok(await signIn.isDisabled());
      await snapshot("doctor-signed-out");
      proved("after a server restart a clean browser lands on /login: the password came back from PostgreSQL");

      await page.getByRole("button", { name: "利用規約", exact: true }).click();
      const terms = page.getByRole("dialog");
      const agree = terms.getByRole("button", { name: "すべての条項を読み、同意します" });
      await agree.waitFor();
      assert.ok(await agree.isDisabled());
      await terms.getByRole("heading", { name: /第1条/ }).hover();
      await page.mouse.wheel(0, 200);
      await page.waitForTimeout(300);
      assert.ok(await agree.isDisabled(), "a partial scroll unlocked the terms");
      for (let i = 0; i < 40 && (await agree.isDisabled()); i += 1) {
        await page.mouse.wheel(0, 4000);
        await page.waitForTimeout(100);
      }
      await snapshot("terms-read");
      await agree.click();
      await terms.waitFor({ state: "hidden" });
      assert.ok(await page.getByRole("checkbox").isChecked());
      proved("the terms dialog unlocks its agree button only once the text is scrolled to the end, and agreeing ticks the checkbox");

      await sub("login-wrong-password", async () => {
        await field.fill(password + "-wrong");
        const [response] = await Promise.all([answer("POST", "/api/auth/login"), signIn.click()]);
        assert.equal(response.status(), 401);
        const message = "ユーザー名またはパスワードが正しくありません";
        await page.getByText(message).waitFor({ timeout: 5000 }).catch(() => {
          throw new Error(`"${message}" was not on the page 5s after the 401 (now at ${page.url()})`);
        });
        await at("/login");
        assert.ok(await noSession(), "a session was left behind");
        await snapshot("wrong-password-rejected");
        proved("a wrong password is refused (401) with a visible message and leaves no session");
      });

      // If the form was reset on the way here, accept the terms again through the checkbox,
      // which is the other entry point to the same state.
      await page.getByRole("heading", { name: "ログイン" }).waitFor();
      const accepted = page.getByRole("checkbox");
      if (!(await accepted.isChecked())) await accepted.check();
      await field.fill(password);
      const [response] = await Promise.all([answer("POST", "/api/auth/login"), signIn.click()]);
      assert.equal(response.status(), 200);
      await signedIn();
      await sameBuild();
      await page.reload({ waitUntil: "commit" });
      await signedIn();
      await snapshot("signed-in");
      proved("the right password signs in and the session survives a reload");

      await account().click();
      await page.getByRole("menuitem", { name: "ログアウト" }).click();
      await at("/login");
      await page.getByRole("heading", { name: "ログイン" }).waitFor();
      assert.ok(await noSession(), "a session was left behind");
      await page.goto(origin + "/function/tasks/", { waitUntil: "commit" });
      await at("/login");
      await snapshot("signed-out");
      proved("signing out clears the session and the task list sends the browser back to /login");
    }

    if (phase === "traffic") {
      const target = env("TARGET");
      const proxy = env("PROXY");
      const file = path.basename(new URL(target).pathname);
      const content = file.replace(/\.txt$/, "");
      await page.goto(origin + "/system/settings/", { waitUntil: "commit" });
      await at("/system/settings");
      const off = page.getByRole("switch", { name: /記録なし、プロキシ注入なし/ });
      await off.waitFor();
      assert.equal(sql("SELECT count(*) FROM settings WHERE key = 'traffic_capture' AND value = 'true'"), "0");
      await snapshot("doctor-capture-off");
      const [response] = await Promise.all([answer("PUT", "/api/settings"), off.click()]);
      assert.equal(response.status(), 200);
      const on = page.getByRole("switch", { name: /トラフィックを記録しプロキシを注入中/ });
      await on.waitFor();
      assert.equal(await on.getAttribute("aria-checked"), "true");
      assert.equal(sql("SELECT value FROM settings WHERE key = 'traffic_capture'"), "true");
      await page.reload({ waitUntil: "commit" });
      await on.waitFor();
      await snapshot("capture-on");
      proved("the capture switch in system settings is stored in PostgreSQL and survives a reload");

      await page.goto(origin + "/function/traffic/", { waitUntil: "commit" });
      await at("/function/traffic");
      const main = page.locator("main");
      await main.getByText("記録中").waitFor();
      await main.getByText(proxy).waitFor();
      await main.getByRole("table").waitFor();
      const cell = page.getByRole("cell", { name: target, exact: true });
      assert.equal(await cell.count(), 0);
      await snapshot("traffic-before");

      // The product's own instruction for a tool: send it through the recording proxy.
      // Bounded twice: a proxy that accepts and never answers must fail the run, not hang it.
      const body = execFileSync("curl", ["-fsS", "--max-time", "20", "--noproxy", "", "-x", proxy, target], {
        encoding: "utf8",
        timeout: 30000,
      });
      assert.equal(body.trim(), content);
      const served = await fs.readFile(env("TARGET_LOG"), "utf8");
      assert.ok(served.includes(`"GET /${file} HTTP/1.1" 200`), "the loopback origin never served the request");
      proved("a request sent through the recording proxy reaches the loopback origin and returns its body");

      await page.reload({ waitUntil: "commit" });
      await cell.waitFor();
      const row = page.getByRole("row").filter({ has: cell });
      await row.getByRole("cell", { name: "GET", exact: true }).waitFor();
      await row.getByRole("cell", { name: "200", exact: true }).waitFor();
      await snapshot("traffic-row");
      await cell.click();
      const detail = page.getByRole("dialog");
      await detail.getByText(`GET /${file} HTTP/1.1`).waitFor();
      const responseTab = detail.getByRole("tab", { name: /レスポンス/ });
      await responseTab.click();
      await detail.locator('[role="tab"][aria-selected="true"]').filter({ hasText: "レスポンス" }).waitFor();
      await detail.getByRole("tabpanel").getByText(content, { exact: true }).waitFor();
      await snapshot("traffic-detail");
      proved("the Traffic page lists the exchange and shows its recorded request line and response body");
    }

    if (phase === "language") {
      const stored = () => sql("SELECT value FROM settings WHERE key = 'output_language'");
      await page.goto(origin + "/system/settings/", { waitUntil: "commit" });
      await at("/system/settings");
      await page.getByText("出力言語", { exact: true }).waitFor();
      const select = page.getByRole("combobox", { name: "言語", exact: true });
      await select.filter({ hasText: "English" }).waitFor();
      assert.equal(stored(), "");
      await snapshot("doctor-default-english");
      proved("with nothing stored the output language control shows the server default, English");

      const choose = async name => {
        await select.click();
        const [response] = await Promise.all([
          answer("PUT", "/api/settings"),
          page.getByRole("option", { name, exact: true }).click(),
        ]);
        return response;
      };
      let response = await choose("日本語");
      assert.equal(response.status(), 200);
      assert.equal((await response.json()).output_language, "ja");
      await select.filter({ hasText: "日本語" }).waitFor();
      assert.equal(stored(), "ja");
      await page.reload({ waitUntil: "commit" });
      await select.filter({ hasText: "日本語" }).waitFor();
      await snapshot("japanese-stored");
      proved("choosing Japanese is stored in PostgreSQL as ja and survives a reload");

      response = await choose("English");
      assert.equal(response.status(), 200);
      await select.filter({ hasText: "English" }).waitFor();
      assert.equal(stored(), "en");
      await snapshot("english-stored");
      proved("choosing English again is stored as en");
    }

    assert.deepEqual([...unexpected], [], "the browser asked for something outside the instance");
    assert.deepEqual(failures, [], "sub-features failed");
  } catch (error) {
    failed = error;
    await capture(path.join(directory, `${phase}-failure`));
  } finally {
    lastUrl = page.url();
    await context.tracing.stop({ path: path.join(directory, `trace-${phase}.zip`) }).catch(() => {});
    await browser.close().catch(() => {});
  }
  const result = { phase, passed: !failed, origin, version, checks, failures, unexpected: [...unexpected], url: lastUrl };
  if (failed) result.error = String(failed.stack || failed);
  await fs.writeFile(path.join(directory, `result-${phase}.json`), JSON.stringify(result, null, 2) + "\n");
  if (failed) throw failed;
}

run().catch(error => {
  console.error(error);
  // A failure before the journey began (no Chromium, a missing variable) still leaves a result.
  const file = path.join(directory || ".", `result-${phase}.json`);
  if (directory && !fsSync.existsSync(file)) {
    const result = { phase, passed: false, origin, checks: [], failures: [], unexpected: [], error: String(error.stack || error) };
    try {
      fsSync.writeFileSync(file, JSON.stringify(result, null, 2) + "\n");
    } catch {}
  }
  process.exit(1);
});
