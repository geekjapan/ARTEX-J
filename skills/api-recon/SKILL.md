---
name: api-recon
description: Discover website API endpoints, parameters, frontend routes, and UI triggers within an authorized scope.
---

# API recon

Within an **authorized scope**, discover backend APIs (paths, methods, parameters, and response bodies), frontend routes, and UI triggers such as tabs, dialogs, and table actions.

## Boundaries

This skill covers **API and parameter reconnaissance only**. It does not authorize vulnerability discovery or exploitation.

| Area | Allowed | Prohibited |
|---|---|---|
| Goal | Enumerate paths, methods, parameters, routes, and UI triggers | SQL injection, XSS, access-control attacks, brute force, vulnerability fuzzing, malicious request modification, and destructive operations |
| Authentication | Use hooks and stubs to bypass client-side login gates | Request or guess credentials, or submit real login forms |
| Runtime | Hook APIs without credentials and mock responses so the SPA renders its authenticated shell | Workflows that require a real backend session |

### Dynamic analysis without credentials

Phase 3 uses this approach by default.

1. Use `preload.js` or `runtime_harvest.js` to intercept and stub login, permission, menu, and other bootstrap APIs.
2. Return mock business responses with the correct structure and a success code. Data may be empty.
3. Allow the frontend to render authenticated pages without a backend session, including when the backend returns 401, to trigger XHR, fetch, and WebSocket calls.
4. Treat empty data, blank tables, and placeholder UI as expected. Do not switch to real login or vulnerability testing to populate them.

Use mocks to mount routes and components, and record outbound requests. The goal is to discover which requests the frontend can send.

### Required workflow restrictions

| Prohibited action | Required alternative |
|---|---|
| Extract API paths from the main `index-*.js` entry with grep, curl, or Read before Phase 1 completes | Run `OUTDIR/harvest_static.py` |
| Write a replacement such as `extract_apis.py` | Adapt `OUTDIR/harvest_static.py` and rerun it |
| Repeat the same failing grep or command two or more times | Inspect tool logs, adapt the harvester, or consult the reference |
| Run original files from `scripts/` without gates A and B | Copy them into `OUTDIR` and adapt them to the target |
| Use real credentials, OTP, or OAuth | Use stubs and mocks |
| Skip stubs to obtain real data through access-control or injection testing | Record outbound requests within recon scope |
| Delete data, export sensitive data, or perform bulk writes | Avoid irreversible actions, including during coverage clicks |
| Claim complete page and API coverage without runtime analysis and dynamic enumeration | Meet the completion criteria or state the limitation |
| Claim complete parameter coverage without a trigger matrix and sample comparison | Complete the Phase 3b matrix and Phase 5 comparison |
| Infer required and optional fields from one runtime sample | Compare multiple samples or inspect validation rules and errors |

## Analysis layers and runtime modes

| Layer | Output | Limitations |
|---|---|---|
| Static JS bundles | Endpoint paths, draft routes, and candidate fields at payload construction sites | Does not establish HTTP methods; parameters need Phase 1b; misses dynamically assembled URLs |
| Runtime session | Methods, bodies, responses, dynamic URLs, WS, and SSE; multiple samples refine parameter coverage | Pages must render to send requests; one sample cannot establish required and optional fields |

| Mode | Engine | Use |
|---|---|---|
| `depth` | `runtime_harvest.js` with Puppeteer | API inventory, methods, parameters, response bodies, WS, SSE, and repeatable batch runs |
| `coverage` | Browser and `preload.js` | Deeper UI coverage through tabs, dialogs, and tables |
| `both` | Depth followed by coverage | Broadest coverage, with more execution time |

Discover paths with the harvester and regular expressions. Discover parameters by expanding context around known paths, tracing UI bindings, comparing samples, and inspecting errors. See section J of [reference.md](reference.md).

## Completion criteria

Do not claim recon is complete until all applicable items are satisfied.

- [ ] Phase 1 produces `api_static.txt`, `routes.txt`, and `js/`.
- [ ] Runtime analysis uses at least depth or coverage. Coverage and both require working hooks and a dynamic enumeration loop.
- [ ] Business routes render without returning to `/login`, including hash routes.
- [ ] Coverage and both complete the parameter trigger matrix and `param_samples.json`. Phase 5 produces `params_merged.json`.
- [ ] If module pages are blank, Phase 4 reconstructs permissions and Phase 3 repeats until module APIs appear, beyond locale and bootstrap requests.
- [ ] Phase 5 produces the deliverables below. `insert_assets` records all discovered services and endpoints.

## Script gates

Files in `scripts/` are reference templates. Do not run the originals and treat their output as final.

Read each script, adapt it to the target, save it in `OUTDIR` such as `recon/`, and record changes in `CHANGES.md`. If a template does not fit, rewrite the target copy using the documented method.

| Gate | When | Files copied to OUTDIR | Typical changes |
|---|---|---|---|
| A, static | After Phase 0, before the first harvest or spider run | `harvest_static.py`, `spider_mpa.py` | Default regex works for many sites; adapt endpoint syntax, manifests, webpack or Vite `publicPath`, MPA exclusions, and cookies when needed |
| B, runtime | After Phase 2, before depth or coverage | `runtime_harvest.js`, `preload.js`, `config.json` | Cookie and localStorage keys, neutralization success values, stubs, login patterns, API prefixes, and hash or history routing |

For an SPA, preserve this order.

| Step | Required | Prohibited |
|---|---|---|
| After Phase 0 | The next Bash invocation runs `python3 OUTDIR/harvest_static.py <URL> OUTDIR`, after gate A preparation | Read, curl, or grep the main `index-*.js` entry, typically over 500 KB |
| Gate A | Copy, make necessary edits, and run immediately | Extract APIs manually before deciding whether to harvest |
| Before Phase 1 completes | Check outputs with `wc -l`; adapt and retry the harvester for 404s | Write a separate extractor or repeatedly grep URLs that were not downloaded |
| From Phase 1b | Search only downloaded `OUTDIR/js/*.js` | Substitute manual main-bundle inspection for harvesting |

For an MPA, the next Bash invocation after Phase 0 and gate A runs `python3 OUTDIR/spider_mpa.py ...`.

## Tool and output limits

| Item | Requirement |
|---|---|
| Large files | Do not bring `index-*.js` files over 100 KB into context with Read or grep. Process them with OUTDIR scripts. |
| Grep output | Limit with `head -20` or `-m 5`. Retain path summaries in the conversation, not bundle fragments. |
| Output checks | Use `wc -l` and `ls \| wc -l`; do not read entire directories into context. |
| Initial regex probe | Optional, at most once, on HTML or a chunk no larger than 50 KB. The harvester remains authoritative. |
| Recipes and troubleshooting | Use [reference.md](reference.md); do not duplicate it inline. |

## Execution sequence

Complete each phase before advancing.

1. [ ] [Phase 0](#phase-0-classify-the-site). Classify the SPA or MPA and create `OUTDIR`.
2. [ ] [Gate A and Phase 1](#phase-1-harvest-static-assets). Copy and adapt scripts, harvest immediately, and check counts.
3. [ ] [Phase 1b](#phase-1b-discover-parameters). Trace payload construction and UI bindings into `param_candidates.json`.
4. [ ] [Phase 2](#phase-2-identify-authentication-gates). Identify three authentication gates and write `config.json`.
5. [ ] Gate B. Adapt runtime scripts.
6. [ ] [Phase 3](#phase-3-record-runtime-requests). Run depth, coverage, or both, verify the shell, and record the parameter matrix in `param_samples.json`.
7. [ ] [Phase 4](#phase-4-reconstruct-the-permission-tree), when needed. Reconstruct permissions, patch stubs, and repeat Phase 3.
8. [ ] [Phase 5](#phase-5-merge-and-report). Merge outputs, report coverage, and use `insert_assets` to record every discovered service and endpoint.

## Phase 0: Classify the site

Fetch the entry HTML and create `OUTDIR`. Do not modify this skill's `scripts/`.

- SPA indicators are an empty shell, `<div id=app>`, and chunks. Follow Phases 1 through 5.
- MPA indicators are server-rendered pages and forms without endpoint bundles. After gate A, run the spider.

```bash
python3 recon/spider_mpa.py <BASE_URL> <OUTDIR> [--cookie "session=..."] [--max 300] [--depth 5] [--exclude "logout|delete|destroy"]
```

The spider produces `forms.txt`, `links.txt`, and `api_inline.txt`. If forms are near zero and the site is an SPA, switch to Phase 1.

## Phase 1: Harvest static assets

Follow the script gates and tool limits above.

```bash
python3 recon/harvest_static.py <BASE_URL> <OUTDIR>
wc -l OUTDIR/api_static.txt OUTDIR/routes.txt
ls OUTDIR/js | wc -l
```

The harvester reads HTML scripts and webpack or Vite manifests, downloads lazy chunks, and produces `js/`, `api_static.txt`, `routes.txt`, and `chunkmap.txt`.

Compare chunk counts with the manifest. For 404s, adapt and rerun the harvester instead of fetching chunks individually. If API counts are too low, broaden the endpoint regex in the OUTDIR copy and rerun it.

### Phase 1b: Discover parameters

Phase 1 supplies paths. Discover fields separately. For each important API, identify field names, transport locations, inferred types, required status, sample values, and confidence.

#### 1b.0: Identify transport

| Transport | Parameter location | Static evidence |
|---|---|---|
| REST JSON | Body and query | `(params\|data\|body)\s*:\s*\{` near the path |
| GraphQL | `variables` | GraphQL templates and declarations such as `$page: Int` |
| Traditional form | URL-encoded body | `<form>` and `FormData` |
| File upload | Multipart body | `FormData.append` |
| Path parameter | `/user/:id` | Route tables, `useParams`, and `$route.params` |
| Encrypted or signed | Nested `sign` or `data` | Hook encryption inputs; see reference section D |

Record `transport: query|json|form|graphql|encrypted` for each API.

#### 1b.1: Expand context around paths

Use a known path to find payload construction.

```bash
grep -n '"/api/user/list"' OUTDIR/js/*.js | head -20
grep -rhoaE '.{0,120}("/api[^"]+").{0,200}' OUTDIR/js/*.js | head -20
grep -rhoaE '(params|data|body|payload)\s*:\s*\{' OUTDIR/js/*.js | head -20
```

| Wrapper | Parameter evidence |
|---|---|
| Axios instance | `data` and `params` |
| Shared request helper | Global fields injected by interceptors |
| OpenAPI client | Generated method signatures |
| React Query or SWR | Second hook argument |
| Vue composable | Composable arguments |

Inspect type evidence in `yup`, `zod`, validation rules, `Form.Item name=`, and embedded Swagger. Write `param_candidates.json` records with `{ path, fields[], source: "static-callsite", confidence }`.

#### 1b.2: Trace UI bindings

Trace `Form field → onFinish/handleSubmit → transform → API payload`.

| Source | Trace |
|---|---|
| Form submission | Submit handler, transform, and API call |
| Table search | `getFieldsValue()` into `params` |
| Route | `:id` and `?tab=` |
| Interceptor | Global `tenantId`, pagination, and signatures |
| Select options | `options` into API enum values |

In DevTools, trace up from `fetch` or `XHR.send` to payload construction.

#### 1b.3: Answer three payload questions

These questions are separate from Phase 2's authentication gates.

| Question | Evidence |
|---|---|
| Assembly | Where the payload is built and transformed |
| Validation | Required fields, patterns, and enums |
| Transport | Path, query, body, multipart, or headers |

While inspecting the interceptor gate, record globally injected fields such as Authorization, `X-Tenant-Id`, and signatures.

#### 1b.4: Connect to runtime analysis

Static code and UI bindings provide candidates. Required, optional, and conditional status needs Phase 3's parameter matrix and sample comparison, plus Phase 5 error analysis.

## Phase 2: Identify authentication gates

Search `OUTDIR/js/` with bounded output and record findings in `config.json`. Recipes are in the reference.

| Gate | Question | Search terms |
|---|---|---|
| Rendering | How does the UI decide a user is logged in? | `isLogin`, `getToken`, cookies, localStorage |
| Interceptor | What triggers a redirect to `/login`? | `response_code`, `errno`, Axios interceptors |
| Content | Where do menus and permissions come from? | `menu`, `permission`, `role`, `acl`, `routes` |

A localStorage key name is not a credential. Confirm the data flow from chunks and requests. Gate B requires the resulting `config.json` and adapted runtime scripts.

### Phase 2b: Observe APIs when needed

Use the OUTDIR copy of `preload.js` to identify session keys, Authorization headers, and nested API URLs.

| Setting | Output |
|---|---|
| `recordDetail: true` | `__API_RECON_DETAIL__` |
| `observe.xhrHeaders: true` | Header observations |
| `extractUrlsFromResponse: true` | API URLs within responses |
| `observe.storageReads/cookieReads: true` | Evidence for configuration |
| `neutralizeVueRouter: true` | `__API_RECON_ROUTES__` |

After each coverage round, export `__API_RECON_LOG__`, `__API_RECON_DETAIL__`, `__API_RECON_ROUTES__`, and `__API_RECON_OBSERVE__`.

## Phase 3: Record runtime requests

Complete gate B first and follow the credential-free mock strategy. Set `runtimeMode` in `config.json` to `depth`, `coverage`, or `both`.

### Shared hooks and stubs

| Layer | Scope | Purpose |
|---|---|---|
| L1, exact | Auth, permission, and bootstrap stubs | Pass initial UI authentication |
| L2, response correction | JSON responses | Replace unauthenticated codes with success |
| L3, fallback | API requests not matched by L1 | Return empty success bodies so the UI renders |

Depth uses fake auth, `forward` response-code rewriting, and `stubs`. It visits hash or history routes and produces `runtime_api.json`. Coverage injects `preload.js` at document start using CDP `addScriptToEvaluateOnNewDocument` or a userscript.

Verify `window.__API_RECON_PRELOAD__` exists and business paths do not return to `/login`.

```bash
cd recon && npm install
node runtime_harvest.js config.json
```

### 3b: Enumerate coverage dynamically

1. Click each main-navigation and sidebar item. Wait 1 to 3 seconds for network activity.
2. Visit tabs, including `role=tab` and `.ant-tabs-tab`.
3. Open first-row view, edit, and detail actions in tables.
4. Exercise export, filter, and create controls within scope. Avoid irreversible deletion and sensitive exports.
5. Merge APIs and routes after each module.
6. For SPAs, use controlled `pushState` for unvisited paths in `routes.txt`. Do not use it for MPAs.

Record each applicable action per module and compare multiple samples.

| Action | Typical additional fields |
|---|---|
| Initial list | Pagination and default filters |
| Search | Keywords and filters |
| Advanced filtering | Additional optional fields |
| Create or edit | Complete entity |
| Bulk, export, or sort | `ids[]`, `exportType`, and `sortField` |

Outbound bodies and headers remain real under stubs. Use requests as evidence. Save `scan_raw.json`, `param_samples.json`, and `api_detail.json`.

For Vue, use `neutralizeVueRouter: true` and document-start injection. For React, combine `routes.txt`, sidebar clicks, and `pushState`. In both mode, run depth before coverage.

## Phase 4: Reconstruct the permission tree

Use this phase when module pages are blank or every route sends only bootstrap requests, such as locale loading. The content gate is still closed.

| Observation | Interpretation |
|---|---|
| Authenticated shell renders | Rendering and interceptor gates passed |
| Sidebar entries are missing or blank | Stub shape or permission codes are incomplete |
| Every route sends the same few APIs | A permission condition such as `v-if` is unsatisfied |
| `routes.txt` has far fewer routes than the bundle | Recover routes from the auth module |

```bash
grep -rhoaE '"/api[^"]*(permission|perm|role|menu|acl)[^"]*"' OUTDIR/js/*.js | sort -u | head -30
grep -rhoaE 'userRouteAuth|getResultTree|routeMap|routeLink|menuList|authList' OUTDIR/js/*.js | head -20
```

A common chain is flat `role_permissions` codes plus a `permissions/all` tree, filtered by `getResultTree`, then mapped through `userRouteAuth[CODE].url`.

```bash
python3 recon/extract_route_map.py recon/js recon/
python3 recon/build_perm_tree.py recon/js recon/ --config recon/config.json
```

Intermediate files include `route_map.json`, `userRouteAuth.json`, `permissions_tree.json`, `*_stub.json`, and `perm_codes_all.txt`.

Match the outer `response_code` to the interceptor gate. Align flat codes with the tree and include every `route_map` link in `routes`. Update `config.json` and rerun Phase 3. For large SPAs, adjust `waitUntil`, `routeTimeout`, and `perRouteMs` using reference sections A3 and I.

## Phase 5: Merge and report

### Deliverables

| File | Phase | Contents |
|---|---|---|
| `js/`, `api_static.txt`, `routes.txt`, `chunkmap.txt` | 1 | Static bundles and paths |
| `param_candidates.json` | 1b | Candidate parameter fields |
| `config.json` | 2 | Three gates and runtime settings |
| `runtime_api.json` | 3a | Detailed depth recording, including WS and SSE |
| `param_samples.json`, `scan_raw.json`, `api_detail.json` | 3b | Samples, click log, and details |
| `route_map.json` and related files | 4 | Permission reconstruction, when needed |
| `params_merged.json` | 5 | Merged parameter fields and confidence |
| `api_merged.txt` | 5 | `METHOD /path [params] [static\|runtime\|both]` |
| `site_map.json` | 5 | Routes, APIs, parameters, features, and limitations |
| `insert_assets` | 5 | Every discovered service and endpoint saved to the asset store |

### 5b: Merge parameters

Compare `param_samples.json` records. There is no universal merge script. Apply the high, medium, low, and pending confidence rules in reference section J7.

### 5c: Infer fields from errors

Within authorization, incomplete requests can reveal required fields and enums through 400 responses. This is parameter reconnaissance, not vulnerability testing. Account for `data`, `variables`, and pre-encryption `bizData` wrappers.

Report the runtime mode, static and runtime API counts, parameter confidence, uncovered modules, and the `CHANGES.md` summary of template adaptations.

Suggested `site_map.json` structure follows.

```json
{
  "site": "https://example.com",
  "runtimeMode": "both",
  "appType": "vue-spa",
  "routeGuardStrategy": ["nav-neutralize", "L1-auth", "L2-patch", "forward"],
  "apisFromStatic": [],
  "apisFromRuntime": [],
  "apis": [],
  "params": [{ "method": "POST", "path": "/api/user/list", "transport": "json", "fields": [] }],
  "frontendRoutes": [],
  "routesVerifiedByClick": [],
  "featuresTriggered": [],
  "limitations": ""
}
```

## Coverage limitations

- Lazy loading follows the same approach across webpack, Vite, and Angular.
- Supported transports include REST, JSON, GraphQL, WebSocket, and SSE. gRPC-web is outside scope.
- Client fetches in server-rendered applications can be recorded. RSC and Server Actions cannot always be enumerated fully.
- For JSVMP, WASM, and strong HMAC or mTLS checks, retain static coverage and document runtime limitations.
- Mark conditional fields, hidden parameters, and WASM-assembled payloads as pending or unreachable when they cannot be triggered.
- Static enumeration remains useful when runtime access is blocked.

See [reference.md](reference.md) for recipes, configuration templates, troubleshooting, hooks, parameter discovery, and site-map details.
