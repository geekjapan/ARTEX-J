---

## name: scopesentry-mcp
description: Manage the security scanning platform through ScopeSentry MCP (projects, tasks, templates, assets, and nodes). Use when the user mentions ScopeSentry, MCP, API keys, scan tasks, or asset queries.

# ScopeSentry MCP guide

For users with a **deployed ScopeSentry instance**. Connect through Cursor or another MCP client. Local source code is not required.

## 1. Prerequisites

### 1.1 Check service access

- Default web interface: `http://<host>`
- MCP endpoint: `http://<host>/mcp`. If a reverse proxy or frontend proxy is present, use the actual `/mcp` address.

### 1.2 Create an API key

1. Sign in to the ScopeSentry web interface in a browser.
2. Open **API Key** management and create a key, or use the endpoint provided by your administrator.
3. Save the returned `ssk_...` string. **It is shown only once.**

### 1.3 Configure Cursor MCP

Open Cursor → Settings → MCP → Add server:

```json
{
  "mcpServers": {
    "scopesentry": {
      "url": "http://<your-host>:8082/mcp",
      "headers": {
        "X-API-Key": "ssk_your-key"
      }
    }
  }
}
```

Alternatively, use `Authorization: Bearer ssk_your-key`.

Restart MCP or reload Cursor after configuration. Check that tools such as `list_projects` and `list_assets` appear.

---

## 2. Tools

| Tool | Purpose |
| --- | --- |
| `list_projects` | Project tree grouped by tags, including project IDs |
| `list_projects_data` | Paginated project list with name search |
| `get_project` | Project details |
| `create_project` | Create a project |
| `list_tasks` | List scan tasks |
| `get_task` | Task details |
| `list_scan_templates` | List scan templates |
| `get_scan_template` | Template details |
| `list_plugin_modules` | Scan pipeline module names |
| `list_plugins` | Available plugins, including hashes and default parameters |
| `create_scan_template` | Create a scan template |
| `create_scan_task` | Create a scan task |
| `list_assets` | Query asset types with pagination |
| `count_assets` | Count assets (`/api/assets/common/total`) |
| `get_asset_detail` | Asset or vulnerability details |
| `add_asset_tag` | Add an asset tag |
| `list_nodes` | List scan nodes |

Use each MCP tool's schema as the authority for its parameters. `list_assets` and `count_assets` share the same search and filter syntax. Read the `list_assets` description before querying assets.

Use `count_assets` for a total count. It corresponds to the web pagination total endpoint and avoids paging through `list_assets` just to count results.

---

## 3. Common workflows

### 3.1 Query assets by project

If the user or context already identifies a project, prefer `filter.project` to narrow the query. Large cross-project results can slow responses. A project filter is optional when no project is specified.

1. Call `list_projects` or `list_projects_data` to get the project's **ObjectID** (`id` or `children[].value`).
2. Pass that ID to `list_assets` in `filter.project`. **Use the ID, not the project's display name.**

```json
{
  "asset_type": "asset",
  "pageIndex": 1,
  "pageSize": 20,
  "search": "domain=^example.com",
  "filter": {
    "project": ["<project-ObjectID>"]
  }
}
```

### 3.2 Create a scan task

1. Call `list_nodes` to get online node names.
2. Call `list_scan_templates` or `create_scan_template` to get a template **ObjectID**.
3. Call `create_scan_task`. `name` and `node` are required. Set `template` to the template ID, not its name.

**Target sources (`targetSource`) match the web interface:**

| targetSource | Meaning | Required parameters |
| --- | --- | --- |
| `general` | Enter targets directly | `target` |
| `project` | Read targets from projects | `project` (array of project ObjectIDs) |
| `asset` | Search the web asset inventory | `search`; optional `project`, `filter`, `targetNumber` |
| `RootDomain` | Search the root domain inventory | `search`; optional `project`, `filter`, `targetNumber` |
| `subdomain` | Search the subdomain inventory | `search`; optional `project`, `filter`, `targetNumber` |
| `UrlScan` | Search URL scan results | `search`; optional `project`, `filter`, `targetNumber` |
| `*Source` (such as `subdomainSource`) | Create from selected or searched assets | Use `search` when `targetTp=search`; use `targetIds` when `targetTp=select` |

**Example of scanning root domains directly:**

```json
{
  "name": "example-subdomain-collection",
  "node": ["node-1"],
  "template": "<template-ObjectID>",
  "targetSource": "general",
  "target": "example.com\nfoo.com",
  "project": ["<project-ObjectID>"]
}
```

**Example of continuing from the subdomain inventory, filtered by the previous task name:**

```json
{
  "name": "example-ports-and-vulnerabilities",
  "node": ["node-1"],
  "template": "<follow-up-template-ObjectID>",
  "targetSource": "subdomain",
  "search": "task==\"example-subdomain-collection\"",
  "project": ["<project-ObjectID>"]
}
```

### 3.3 Collect complete root domain information in two stages

For complete information collection from **root domains**, use two scans instead of running the entire pipeline at once.

Distributed tasks are assigned by **individual target**. When a node receives a root domain, that node also runs later modules for the subdomains it discovers. This can cause uneven load, slow scans, and errors.

1. **Stage 1. Collect subdomains only.**
   - Set `targetSource` to `general`.
   - Set `target` to all root domains, one per line.
   - Enable only `SubdomainScan` and `SubdomainSecurity` in the template (subdomain scanning and takeover checks).
   - Use `get_task` to wait for completion.

2. **Stage 2. Run follow-up modules.**
   - Set `targetSource` to `subdomain`.
   - Set `search` to `task=="<stage-1-task-name>"` for an exact task-name match.
   - Optionally narrow the scope with `project`.
   - Use a template for port scanning, asset mapping, vulnerability scanning, and other follow-up modules. `SubdomainScan` can be omitted.
   - Each subdomain is distributed as a separate target, improving parallel execution.

The web interface provides the same workflow. Filter the **Subdomains** asset page by task name, then choose **Create task from subdomains**.

```mermaid
flowchart LR
  A[Root domain list] --> B[Stage 1: general + SubdomainScan]
  B --> C[Store subdomains]
  C --> D[Stage 2: subdomain + task==stage-1-task-name]
  D --> E[Port, asset, and vulnerability modules]
```

### 3.4 Create a scan template

1. Call `list_plugin_modules` for module names.
2. Call `list_plugins`, optionally filtered by `module`, for each plugin's `hash` and default `parameter`.
3. Call `create_scan_template` with `modules` mapping module names to arrays of plugin hashes.

---

## 4. Asset queries (`list_assets` and `count_assets`)

`count_assets` accepts the same `asset_type`, `search`, and `filter` as `list_assets`. It returns `{ "total": N }` and corresponds to `/api/assets/common/total` in the web interface.

```json
{
  "asset_type": "subdomain",
  "search": "task==\"task-name\"",
  "filter": {"project": ["<project-ObjectID>"]}
}
```

For both tools, prefer `filter.project` when a project is known. For indexed search fields, use exact equality (`==`) or prefix matching (`^`) where possible, as described in [4.3](#43-search-expressions). Broad fuzzy queries with `=` can slow responses. A project filter is optional without project context.

See [4.4](#44-exact-filters) for asset types that support `filter.project`.

### 4.1 Asset types (`asset_type`)

`asset`, `RootDomain`, `subdomain`, `app`, `mp`, `UrlScan`, `SensitiveResult`, `DirScanResult`, `crawler`, `vulnerability`, `PageMonitoring`, `IPAsset`, `SubdomainTakerResult`

Example aliases: `web`→asset, `vuln`→vulnerability, `ip`→IPAsset, `url`→UrlScan.

### 4.2 Parameters

| Parameter | Meaning |
| --- | --- |
| `pageIndex` / `pageSize` | Pagination; defaults are 1 / 20 |
| `search` | Search expression (next section) |
| `filter` | Exact filter JSON (below) |
| `sort` | Sorting by `length`; supported only for UrlScan and DirScanResult |
| `sid` | Sensitive rule name; SensitiveResult only |

`search` and `filter` **can be combined**.

### 4.3 Search expressions

The search language is a custom DSL, **not SQL**.

| Operator | Meaning | Index use | Example |
| --- | --- | --- | --- |
| `=` | Fuzzy match (regex) | No | `domain=example` |
| `==` | Exact equality | **Yes** | `port==443` |
| `!=` | Exclusion | — | `port!="80"` |
| `&&` | AND | — | `domain==example.com && port==443` |
| `||` | OR | — | `title=admin || body=login` |

Fields such as `domain`, `ip`, `port`, and `title` are indexed. Only **exact equality with `==`** or **prefix matching with a value starting with `^`**, such as `domain=^example.com`, can use those indexes. Ordinary `=` becomes a fuzzy regex match that cannot use an index and can be slow on large datasets.

Search fields shared by all types are `tag`, `task` (task name), and `rootDomain`.

**Do not put `project` in `search`.** It is ineffective or causes an error when combined with `&&`. Use `filter.project`.

Common search fields by type:

| asset_type | Fields |
| --- | --- |
| asset | domain, ip, port, service, app, title, statuscode, icon, banner, type, body, header |
| RootDomain | domain, icp, company |
| subdomain | domain, ip, type, value |
| app | name, icp, company, category, description, url, apk |
| mp | name, icp, company, category, description, url |
| UrlScan | url, input, source, resultId, type |
| SensitiveResult | url, sname, body, info, md5 |
| DirScanResult | url, statuscode, redirect, length |
| vulnerability | url, vulname, matched, request, response, level |
| crawler | url, method, body, resultId |
| PageMonitoring | url, hash, diff, response |
| IPAsset | ip, domain, port, service, webServer, app |
| SubdomainTakerResult | domain, value, type, response |

Search examples:

- `domain==www.example.com && port==443` (exact match, uses indexes)
- `domain=^example.com` (prefix match, uses an index)
- `ip==192.168.1.1`
- `task=="task-name"`
- `level==high` (vulnerability)
- `statuscode==200` (DirScanResult)

Use `=` only when fuzzy containment is needed, such as `title=admin`. This does not use an index, so narrow the scope with a project or other conditions.

### 4.4 Exact filters

`filter` is a JSON object. Multiple values for one key are combined with **OR**. Different keys are combined with **AND**.

When the user or context identifies a project and the asset type supports it, prefer `project` to narrow the query. It is optional when no project is known.

| Filter key | Meaning | Values |
| --- | --- | --- |
| `project` | Owning project | **ObjectID** from `list_projects` or `list_projects_data` |
| `task` | Source task | **Task name**, from `list_tasks` field `name` |
| `port` | Port | For example, `"443"` |
| `service` | Service or protocol | For example, `"https"` |
| `app` | Application fingerprint | For example, `"Nginx"` |
| `icon` | Icon hash | |
| `statuscode` | HTTP status code | Primarily for asset |
| `status` | Status | HTTP code for UrlScan/DirScan; handling status for vulnerabilities or sensitive information |
| `level` | Vulnerability severity | critical / high / medium / low / info |
| `type` | Type | For example, subdomain record types A and CNAME |
| `color` | Sensitive rule color | SensitiveResult |
| `sname` | Sensitive rule name | SensitiveResult |
| `tags` | Tags | |

Available filter keys by asset type:

| asset_type | Filter keys |
| --- | --- |
| asset | project, port, service, app, icon, statuscode, type, task, tags |
| RootDomain | project, tags |
| subdomain | project, type, task, tags |
| app / mp | project, tags |
| UrlScan | status, tags |
| DirScanResult | status, tags |
| SensitiveResult | status, color, sname, tags |
| crawler | project, task, tags |
| vulnerability | project, level, status, task, tags |
| PageMonitoring / SubdomainTakerResult | tags |
| IPAsset | project, port, service, app |

Filter example:

```json
{"project": ["<project-ObjectID>"], "port": ["443"]}
```

Combined query example:

```json
{
  "asset_type": "asset",
  "search": "domain=^baidu && port==443",
  "filter": {"project": ["<project-ObjectID>"]},
  "pageIndex": 1,
  "pageSize": 10
}
```

Notes:

- Prefer `filter.project` when supported and a project is known. It is optional without project context.
- Do not put the project display name in `filter.project`.
- Use `==` for known values and `^` for prefixes. Avoid broad fuzzy `=` queries on large tables.
- For UrlScan HTTP status, use `filter.status`. For DirScanResult, `search` supports `statuscode==200`.
- For a SensitiveResult rule name, use `sname=rule-name` in `search`, or use `filter.sname`.

### 4.5 Sorting (`sort`)

Only **UrlScan** and **DirScanResult** support:

```json
{"length": "ascending"}
```

Other types ignore `sort` and use their default time order.

---

## 5. Scan template module names

`TargetHandler`, `SubdomainScan`, `SubdomainSecurity`, `PortScanPreparation`, `PortScan`, `PortFingerprint`, `AssetMapping`, `AssetHandle`, `URLScan`, `WebCrawler`, `URLSecurity`, `DirScan`, `VulnerabilityScan`, `PassiveScan`

---

## 6. Troubleshooting

| Symptom | Action |
| --- | --- |
| No MCP tools | Check the URL, API key, and whether ScopeSentry is running |
| 401 / 403 | Recreate or replace the API key |
| Assets not found | Check that `filter.project` is an ObjectID. Do not put project in search |
| Template or task creation fails | `template` must be a template ObjectID. Set `node` to online node names |
| Query is slow or stalls | Add `filter.project` when a project is known. Use `==` or a `^` prefix for indexed fields, reduce fuzzy `=` queries, and reduce `pageSize` |

---
