# API recon reference

Search recipes, `config.json` templates, and troubleshooting. Run searches against `js/`. For single-line bundles, use `js-beautify` or `sed 's/}/}\n/g'` if needed. Searches with surrounding context are usually sufficient.

## Script reference

All files in `scripts/` are reference templates. Adapt them to the target before running them. Typical changes follow.

| Script | Typical adaptations |
|---|---|
| `harvest_static.py` | Endpoint regex, webpack or Vite manifests, microfrontend publicPath, retries, and concurrency |
| `runtime_harvest.js` | Neutralization fields and success values, stub matching and bodies, route sources, WS recording, `waitUntil`, `routeTimeout`, and `proxy` |
| `preload.js` | `loginPathRe`, L1 stubs, `neutralize.fields`, `apiPattern`, L3 enablement, `recordDetail`, `observe.*`, and `neutralizeVueRouter` |
| `spider_mpa.py` | Destructive-link `--exclude`, cookies, depth and maximum count, same-origin filtering |
| `extract_route_map.py` | `routeMap` and `routeLink` regex, KEY naming patterns |
| `build_perm_tree.py` | `userRouteAuth` parsing, `ROOTS` and `PREFIX_PARENT` hierarchy heuristics, outer stub field names |
| `config.json` | Shared configuration for target-specific parameters |

Keep adapted copies in the task directory, such as `recon/`. Report their changes from the templates.

---

## A. Identify three authentication gates

### A1. Rendering gate

```bash
grep -rhoaE '.{0,40}(isLogin|isAuthenticated|loggedIn|hasLogin|requireAuth)\b.{0,80}' js | head
grep -rhoaE 'function (getUser|getToken|getAuth)[0-9]?\([^)]*\)\{.{0,200}' js | head
grep -rhoaE '(localStorage|sessionStorage)\.getItem\("[^"]+"\)' js | sort -u
grep -rhoaE '(Cookies?|cookie)\.(get|load)\("[^"]+"\)' js | sort -u
grep -rhoaE '\batob\(|JSON\.parse\(|jwt|decode' js | head
```

Trace `isLogin = f(getUser())` to `getUser = decode(storage.read(KEY))`. Identify the storage key, container (cookie or localStorage), and encoding.

| Encoding | Mock configuration |
|---|---|
| Plain string, `"1"`, or token | `"value": "anything-truthy"` |
| `JSON.parse(x)` | `"value": "json:{\"id\":1,\"username\":\"admin\"}"` |
| `JSON.parse(atob(x))` | `"value": "b64json:{\"id\":1,\"username\":\"admin\"}"` |
| JWT | Unsigned or `alg:none` JWT, or a signature using a key embedded in the bundle |
| Encryption such as SM2, AES, or RSA | Look for embedded keys. Mock a decodable blob only when sufficient for rendering; otherwise retain static coverage. |

Record the result in `cookies` or `localStorage`.

### A2. Interceptor gate

```bash
grep -rhoaE '.{0,60}(interceptors\.response|axios|request\.use).{0,120}' js | head
grep -rhoaE '.{0,40}(response_code|errcode|errno|\bcode\b|\bret\b|\bstatus\b)\s*[=!]==?\s*[\-0-9]{1,4}.{0,60}' js | head -20
grep -rhoaE $'.{0,40}(\u672a\u767b\u5f55|\u8bf7\u91cd\u65b0\u767b\u5f55|\u767b\u5f55\u5df2\u8fc7\u671f|unauthorized|\u767b\u5f55\u5931\u6548|\u6388\u6743|token.{0,10}invalid).{0,40}' js | head
grep -rhoaE '.{0,30}(location\.href|router\.(push|replace)|navigate)\([^)]*login[^)]*\)' js | head
```

Identify field names, success values (often `0` or `200`), and failure values that trigger redirects. Check with a junk session.

```bash
curl -sk -X POST -H 'Cookie: <fakekey>=junk' https://target/api/<protected> -d '{}' -H 'Content-Type: application/json'
```

Record `neutralize.fields` and `neutralize.success`.

### A3. Content gate

```bash
grep -rhoaE '"/api[^"]*(permission|perm|role|menu|acl|resource|nav)[^"]*"' js | sort -u
grep -rhoaE '.{0,30}(menus|permissions|menuList|routeList|authList|role_permissions)\b.{0,120}' js | head
grep -rhoaE 'userRouteAuth|getResultTree|routeMap|routeLink|hasPermission|checkAuth' js | head
grep -rhoaE '([A-Z_][A-Z0-9_]*):\{name:"[^"]*",link:"/[^"]+"\}' js | head
```

Enterprise administration applications often use two data layers.

| API | Typical payload | Consumer |
|---|---|---|
| `.../role_permissions` | `{ permissions: string[], role_type }` | Route guards and button ACLs |
| `.../permissions/all` | `tree[{ code, position, children }]` | Sidebar rendering |
| Bundled `userRouteAuth` | `{ CODE: { url, name? } }` | Code to frontend path mapping |
| Bundled `routeMap` | `{ KEY: { name, link } }` | Alias resolution, such as webpack `o.DASHBOARD` |

Read consumers to determine how `getResultTree(tree, permissions)` filters entries and which fields `v-if` or `hasAuth(code)` checks.

For small sites, construct a permissive mock payload in `stubs`.

For large sites with blank sidebars or submodules, reconstruct the full permission tree using section I.

---

## B. Configuration template

```json
{
  "baseUrl": "https://target/",
  "runtimeMode": "both",
  "chromium": "/usr/bin/chromium",

  "cookies": [
    { "name": "auth", "value": "b64json:{\"id\":1,\"username\":\"admin\",\"role\":\"admin\",\"func\":{},\"permissions\":[\"*\"]}" }
  ],
  "localStorage": { "token": "faketoken", "isLogin": "1" },

  "neutralize": {
    "fields": ["response_code", "code", "errno", "ret", "status"],
    "success": 0,
    "flags": { "success": true, "message": "ok" }
  },
  "forward": true,
  "loginUrlPattern": "/login",
  "apiPattern": "/api/|/rest/|/graphql",

  "mockTier": "L1+L2",
  "recordDetail": true,
  "observe": {
    "storageReads": false,
    "cookieReads": false,
    "xhrHeaders": true
  },
  "neutralizeVueRouter": true,
  "stubs": [
    {
      "match": "permissions/all|/menu|role_permissions",
      "body": {
        "response_code": 0, "code": 0,
        "data": {
          "permissions": ["*"],
          "menus": [
            { "name": "dashboard", "path": "/dashboard", "show": true, "children": [] },
            { "name": "alert", "path": "/alert", "show": true, "children": [] }
          ]
        }
      }
    }
  ],

  "explore": {
    "clickTabs": true,
    "clickTables": true,
    "pushStateFallback": true,
    "maxMenuItems": 50
  },

  "routes": ["/dashboard", "/alert", "/asset", "/device", "/report", "/config", "/system"],
  "waitMs": 1500, "perRouteMs": 900, "headless": true,
  "waitUntil": "domcontentloaded",
  "routeTimeout": 12000,
  "proxy": "",

  "captureResponses": true, "recordWs": true, "respMax": 600
}
```

Field reference follows.
- `runtimeMode` selects `depth` (Puppeteer), `coverage` (browser MCP), or `both`.
- `cookies[].value` supports `b64json:` for base64-encoded JSON and `json:` for raw JSON. No prefix means a literal value.
- `forward: true` forwards requests and rewrites status fields. `false` uses offline stubs.
- `mockTier` selects preload layers for coverage, such as `L1+L2` or `L1+L2+L3`.
- `routes` comes from `routes.txt`. The harness adds `<a href>` targets after menus are mocked.
- `captureResponses` and `recordWs` apply only to depth mode.
- For large SPAs, set `waitUntil` to `domcontentloaded` to avoid waiting indefinitely for `networkidle2`.
- `routeTimeout` is the per-route `page.goto` timeout in milliseconds.
- `proxy` sets Puppeteer `--proxy-server`. `HTTP_PROXY` and `HTTPS_PROXY` are also available.

### B1. Paired permission stubs

```json
"stubs": [
  {
    "match": "role_permissions",
    "body": {
      "response_code": 0,
      "data": {
        "permissions": ["MONITOR", "MONITOR_ALERT", "THREAT", "ASSETS_RISK"],
        "role_type": "SUPER_ADMIN"
      }
    }
  },
  {
    "match": "permissions/all",
    "body": {
      "response_code": 0,
      "data": [
        {
          "code": "MONITOR",
          "position": 1,
          "children": [
            { "code": "MONITOR_ALERT", "position": 1, "children": [] }
          ]
        }
      ]
    }
  }
]
```

Outer fields (`response_code`, `code`, and `data`) must match the A2 interceptor gate. `permissions` must include all leaf codes in the tree.

---

## C. Coverage preload configuration

Adapt the `CONFIG` object at the top of the copied `preload.js`, or replace it before CDP injection.

```javascript
const CONFIG = {
  loginPathRe: /\/(login|signin)(\/|$|\?)/i,
  mockTier: 'L1+L2',
  forward: true,
  recordDetail: true,
  extractUrlsFromResponse: true,
  neutralizeVueRouter: true,
  observe: { storageReads: false, cookieReads: false, xhrHeaders: true },
  neutralize: { fields: ['response_code', 'code'], success: 0 },
  stubs: [ /* Same stubs as config.json. */ ],
  apiPattern: /\/(api|apis|v\d+|dev|internal|graphql)\//i,
};
```

Verify `window.__API_RECON_PRELOAD__ === true` and a stable pathname.

Export recorded results.

```javascript
JSON.stringify({
  apis: [...window.__API_RECON_LOG__],
  detail: window.__API_RECON_DETAIL__,
  routes: [...(window.__API_RECON_ROUTES__ || [])],
  observe: window.__API_RECON_OBSERVE__,
}, null, 2)
```

---

## D. Preload and runtime hook coverage

Browser hooks in preload (coverage) and runtime_harvest (depth) have the following coverage.

| Hook | Discovery value | Coverage |
|---|---|---|
| fetch and XHR.open | Record request URLs and methods | `recordDetail` and `__API_RECON_LOG__` |
| XHR.setRequestHeader | Identify Authorization and other headers | `observe.xhrHeaders` |
| localStorage and cookie reads | Confirm session key names | Optional `observe.storageReads/cookieReads` |
| Vue route collection | Complete frontendRoutes | Loaded routes in `__API_RECON_ROUTES__` |
| Vue guard neutralization and login redirect blocking | Mount modules to trigger APIs | `neutralizeVueRouter` and native redirect neutralization |
| React route collection | Extend route coverage | Static analysis and clicks; no dedicated hook |
| Login navigation blocking | Keep the analysis page open | Blocks only login paths to preserve business navigation |
| Encryption libraries such as CryptoJS or SM | Recover plaintext API bodies | Manual input hooks required; record findings in config |
| Anti-debugging bypass | Enable runtime recording | Manual handling required; static analysis remains available |

---

## E. Broader endpoint extraction

Broaden `extract_endpoints` in the copied `harvest_static.py`, or inspect with these searches.

```bash
grep -rhoaE '"/[a-z][A-Za-z0-9_/\-]{3,}"' js | sort -u
grep -rhoaE '/api/[a-zA-Z0-9_./-]+' js | sort -u
```

---

## F. Troubleshooting

| Symptom | Cause and response |
|---|---|
| Few static APIs | Endpoint syntax mismatch; broaden the regex in section E |
| Far fewer chunks than manifest entries | Check CSS-only or undeployed chunks and confirm 404 retries |
| Runtime still shows login | Recheck A1 storage keys, containers, encoding, and domain |
| Shell renders but modules are blank | Mock menus using A3 and check route paths |
| Only bootstrap or locale requests per route | Reconstruct permissions using I and check both permission stubs |
| Sidebar entries exist but subpages are blank | Check intermediate tree nodes and codes against `userRouteAuth` |
| Every API redirects to login | Check `neutralize`; extend traversal for nested fields |
| No WS frames | Trigger subscriptions through interaction and increase `perRouteMs` |
| Empty response bodies | Real responses require `forward: true` |
| Chromium missing | Install Chromium or set `config.chromium` or `CHROMIUM` |
| Login redirects despite mocks | Inject preload at document start; inspect `location.href` handling |
| All lists empty | L3 empty arrays are expected; continue through tabs, settings, and details |
| Redux actions mistaken for routes | Filter internal paths containing get, set, change, clear, toggle, or upload |
| Vue still redirects | Inject at document start; when `neutralizeVueRouter` is false, clear guards manually |
| Response URLs missing from log | Enable `extractUrlsFromResponse` or extract from `__API_RECON_DETAIL__` |
| Unknown Authorization header name | Enable `observe.xhrHeaders` or inspect DevTools request headers |
| Slow runtime or timeouts | Use `waitUntil: domcontentloaded`, reduce `routeTimeout`, and avoid `networkidle2` |
| Proxy connection fails | Check config and environment; use matching proxy ports for Puppeteer and curl |

---

## G. Hardened targets

Server-side session validation, unforgeable signed cookies, and server-rendered menus that cannot be stubbed may prevent progress beyond the shell.

- Static analysis can still enumerate endpoint paths embedded in code.
- Where separately authorized, the same harness can use a real session with `forward: true` and no neutralization to record methods, parameters, and responses.

---

## H. Task checklist

1. Confirm the authorized scope.
2. Read and adapt `scripts/harvest_static.py`, run the copy, and inspect `api_static.txt` and `routes.txt`.
3. Complete Phase 1b using path context and UI bindings. Write `param_candidates.json` using section J.
4. Analyze A1, A2, and A3. Write target-specific `config.json`.
5. Read and adapt `runtime_harvest.js` and `preload.js` before execution.
6. For depth, run `npm install`, then the adapted runtime harvester.
7. For coverage or both, inject the adapted preload at document start. Enumerate with browser MCP and record the parameter trigger matrix.
8. If modules do not render, reconstruct permissions using I, patch stubs, and rerun.
9. Compare parameter samples and inspect errors to produce `params_merged.json`.
10. Merge into `site_map.json` and `api_merged.txt`. Report coverage, gaps, and script adaptations accurately.

---

## I. Permission tree reconstruction for Phase 4

Use this when a simple mocked `menus: [{ path, show: true }]` does not mount submodules.

### I1. Locate the auth module

```bash
grep -l 'userRouteAuth' js/*.js
grep -l 'routeMap\|routeLink' js/*.js
grep -rhoaE 'getResultTree|role_permissions|permissions/all' js | head
```

Record permission API paths, response field names, and consuming chunk filenames.

### I2. Extract routeMap

```bash
python3 scripts/extract_route_map.py recon/js recon/
# Produces recon/route_map.json.
```

If `[!] no routeMap pattern found` appears, broaden the regex in `extract_route_map.py` or search manually.

```bash
grep -rhoaE '([A-Z_][A-Z0-9_]*):\{name:"[^"]*",link:"/[^"]+"\}' js | head -20
```

### I3. Build the permission tree and stubs

```bash
python3 scripts/build_perm_tree.py recon/js recon/ --config recon/config.json
```

The script follows this sequence.
1. Parse `userRouteAuth={MONITOR:{url:...},...}`, including webpack aliases such as `He=o.DASHBOARD`.
2. Resolve aliases to paths using `route_map.json`.
3. Infer parents from code prefixes, such as `MONITOR_ALERT` to `MONITOR`.
4. Write `permissions_tree.json`, `permissions_all_stub.json`, and `role_permissions_stub.json`.
5. With `--config`, update `stubs` and extend `routes` in `config.json`.

Adapt these settings at the top of the copied script.
- `DEFAULT_ROOTS` lists top-level module codes.
- `DEFAULT_PREFIX_PARENT` maps `PREFIX_` to a parent.
- `DEFAULT_EXTRA_PARENT` assigns orphan nodes without a prefix relationship.

### I4. Check stub consistency

```bash
# Permission counts should approximately match userRouteAuth entries.
wc -l recon/perm_codes_all.txt
# Routes should cover every route_map link.
python3 -c "import json; m=json.load(open('recon/route_map.json')); r=set(json.load(open('recon/config.json'))['routes']); print('missing', [v['link'] for v in m.values() if v['link'] not in r])"
```

### I5. Rerun runtime analysis and compare

```bash
node recon/runtime_harvest.js recon/config.json
# Compare runtime_api.json counts and check for module APIs under /attack, /asset, and other routes.
```

| Before mocking permissions | After successful mocking |
|---|---|
| The same 3 to 5 bootstrap calls on every route | Different routes trigger different module APIs |
| Only `/api/locale/language` | Module endpoints such as `/api/web/...` appear |
| Single-digit route count in `routes.txt` | In the example, 80 to 110 or more routes from route_map |

### I6. If rendering still fails

- In coverage mode, click sidebar entries and tabs. Permission checks may request data only after interaction.
- If a real session is separately authorized, compare API response nesting with the stub.
- Search for button checks such as `hasPermission|checkRole|func.` and extend `role_permissions.permissions`.
- Retain static paths in `api_static.txt`, candidate parameters, and recorded samples. Runtime adds methods and bodies where available.

---

## J. Parameter discovery for Phases 1b, 5b, and 5c

This is a method, not a universal script. Find paths with regex. Find parameters using path context, UI bindings, multiple samples, and errors.

### J1. Find payload construction around known paths

```bash
# Search around a path found in Phase 1.
grep -n '"/api/user/list"' js/*.js
grep -rhoaE '.{0,120}("/api[^"]+").{0,200}' js | head
grep -rhoaE '(params|data|body|payload)\s*:\s*\{' js | head
grep -rhoaE '(get|post|put|delete|patch)\([^,]+,\s*\{' js | head
```

### J2. Wrappers and transport

```bash
# Axios and shared request helpers.
grep -rhoaE '(axios|request)\.(get|post|put|delete|patch)\(' js | head
grep -rhoaE 'interceptors\.(request|response)' js | head

# GraphQL
grep -rhoaE '(query|mutation)\s+\w+|gql`|graphql\(' js | head
grep -rhoaE '\$[a-zA-Z_]+\s*:\s*(Int|String|Boolean|\[)' js | head

# FormData / multipart
grep -rhoaE 'FormData|\.append\(' js | head

# Path parameters.
grep -rhoaE 'path:\s*"/[^"]*:[^"]+"' js | head
grep -rhoaE 'useParams|route\.params|\$route\.params' js | head
```

### J3. Required fields, formats, and enums

```bash
grep -rhoaE '(required|message|pattern|enum|validator)\s*:' js | head
grep -rhoaE 'yup\.|zod\.|async-validator|Form\.Item|a-form-item|el-form-item' js | head
grep -rhoaE 'rules\s*:\s*\[|name:\s*["\'][a-zA-Z_]+["\']' js | head
grep -rhoaE 'label.*value|options\s*:\s*\[' js | head
```

### J4. Trace form bindings to APIs

```bash
grep -rhoaE 'onFinish|handleSubmit|getFieldsValue|validateFields' js | head
grep -rhoaE '(pick|omit|transform|dayjs|moment)\(' js | head
```

At runtime, open the request initiator stack in DevTools Network and trace from `fetch` or `send` to payload construction.

### J5. Encrypted parameters

```bash
grep -rhoaE 'encrypt|decrypt|sign|CryptoJS|sm2|sm3|sm4|RSA|AES' js | head
```

Do not infer fields from ciphertext. Hook encryption inputs and record plaintext payloads before encryption. Save findings in `config.json` or `param_candidates.json`.

### J6. Required Phase 3 parameter trigger matrix

Record each applicable action per module and compare request bodies and queries.

| Action | Inspect |
|---|---|
| Initial list | Default pagination |
| Search | Keywords and filters |
| Advanced filtering | Optional fields |
| Create or edit | Complete entity |
| Bulk or export | `ids[]` and `exportType` |
| Sort or paginate | `sortField` and `order` |

Write `param_samples.json` records with `path`, `method`, `action` (such as `search`), `body`, `query`, and `headers`.

### J7. Confidence rules

| Confidence | Evidence |
|---|---|
| High | Static callsite agrees with at least two runtime samples |
| Medium | Static evidence only, or one runtime sample |
| Low | Inferred from responses or errors without a second check |
| Pending | Known static field whose UI or permission path has not been reached |

### J8. Scenario sequences

| Scenario | Sequence |
|---|---|
| REST list | J1 payload construction, J6 four sample comparisons, J3 rules |
| Create or edit form | J3 field names, J4 submit chain, runtime submission and omitted fields to inspect 400 responses |
| GraphQL | J2 variable declarations, then runtime variables for each operation |
| Encrypted body | J5 encryption inputs reveal plaintext parameters |

### J9. Phase mapping

| API recon phase | Parameter work |
|---|---|
| Phase 1 static | J1 path context |
| Phase 2 A2 interceptor | Globally injected fields such as tenantId and sign |
| Phase 3 runtime | J6 trigger matrix and `param_samples.json` |
| Phase 4 permissions | Sufficient permissions expose fields across different module forms |
| Phase 5 merge | `params_merged.json` and confidence; one sample cannot establish required fields |

### J10. Troubleshooting

| Symptom | Response |
|---|---|
| Static field never appears at runtime | Mark pending; complete permissions, open advanced filters, and exercise dependent select options |
| Different body shapes for the same path | Record separately by `action`; do not force a shared schema |
| Stub response is synthetic | Inspect outbound bodies and headers; do not infer parameters from stub responses |
| A 400 response names a nested field | Inspect `data`, `bizData`, or `variables` wrappers |
| Only GraphQL operation names visible | Expand `variables` JSON and search static `$var: Type` declarations |

---
