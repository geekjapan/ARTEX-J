package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync"

	"github.com/Autumn-27/artex/db"
	"github.com/Autumn-27/artex/intercept"
	"github.com/Autumn-27/norma/agentcore"
	"github.com/Autumn-27/norma/llm"
	"github.com/Autumn-27/norma/permission"
	actool "github.com/Autumn-27/norma/tool"
	"github.com/Autumn-27/norma/transcript"
)

// Planner is the event-driven LLM planner (docs §4.3): each time the asset or
// exploration graph changes (debounced), it reads the exploration route, queries
// assets, judges whether the task goal is met, and emits 0..N exploration intents
// into the frontier. It is the sole intent generator.
type Planner struct {
	findingRecorder   FindingRecorder
	prov              llm.Provider
	model             string
	tx                *transcript.Store                      // raw LLM conversation persistence (nil = off)
	window            int                                    // context window in tokens (for compaction)
	windowFn          func() int                             // optional dynamic task-chain minimum
	maxTurns          int                                    // max agent turns per run (0 = unlimited)
	killWork          func(intentID int64) error             // engine callback to terminate a running work (nil = off)
	steerWork         func(intentID int64, msg string) error // engine callback to steer a running work mid-run (nil = off)
	proxyAddr         string                                 // recording proxy for WebFetch (empty = direct)
	proxyCACert       string                                 // recording proxy's CA cert path (HTTPS verify)
	webSearch         WebSearchOpts                          // web_search tool backend selection (off by default)
	workDir           string                                 // shared work dir (surfaced in prompt as artifact-output target)
	injectConstraints func() bool                            // resolver: inject task operation constraints into system prompt? (nil = yes)
	nonStreamingFn    func() bool                            // resolver: use non-streaming (Complete) path? (nil = streaming)
	noaEnabledFn      func() bool                            // resolver: use experimental noa compaction? (nil = off)
	maxTokensFn       func() int                             // resolver: per-reply output cap (nil/0 = send no cap)
	compactor         *Compactor                             // cold-node compaction (§7); nil = disabled

	// todos keeps ONE plan-scratchpad per task (keyed by exploration id) so the
	// planner's multi-step plan survives across wake-ups — each Plan() is a fresh
	// session, but the shared store lets it record a serial exploit chain once and
	// dispatch it step-by-step over rounds instead of front-loading it in parallel.
	todoMu sync.Mutex
	todos  map[int64]*actool.TodoStore
}

func NewPlanner(prov llm.Provider, model, workDir string, tx *transcript.Store, window, maxTurns int) *Planner {
	return &Planner{prov: prov, model: model, workDir: workDir, tx: tx, window: window, maxTurns: maxTurns, todos: map[int64]*actool.TodoStore{}}
}

func (p *Planner) SetCompactionWindowResolver(fn func() int) { p.windowFn = fn }

// SetCompactor wires the cold-node compactor (cold-digest §7). Called each
// planner wake-up to advance the round counter, maintain cold stamps, and
// (off the hot path) fold cold nodes into digests. nil = feature disabled.
func (p *Planner) SetCompactor(c *Compactor) { p.compactor = c }

// SetNonStreaming wires a resolver deciding whether runs use the non-streaming
// model path (true = non-streaming). nil/unset = streaming (default).
func (p *Planner) SetNonStreaming(fn func() bool) { p.nonStreamingFn = fn }

func (p *Planner) nonStreaming() bool { return p.nonStreamingFn != nil && p.nonStreamingFn() }

// SetNoaEnabled wires a resolver deciding whether runs use the experimental noa
// context-compression mechanism. nil/unset = off (built-in compaction). Read per
// run so the settings toggle takes effect without rebuilding the agent.
func (p *Planner) SetNoaEnabled(fn func() bool) { p.noaEnabledFn = fn }

// SetMaxTokens wires a resolver for the per-reply output cap. nil/unset or 0 =
// send no cap and let the endpoint decide. Read per run, like nonStreaming.
func (p *Planner) SetMaxTokens(fn func() int) { p.maxTokensFn = fn }

func (p *Planner) maxTokens() int {
	if p.maxTokensFn == nil {
		return 0
	}
	return p.maxTokensFn()
}

func (p *Planner) compactionWindow() int {
	if p.windowFn != nil {
		return p.windowFn()
	}
	return p.window
}

// SetProxy points the planner's WebFetch at the recording proxy plus the CA cert
// it trusts to verify HTTPS through it (empty addr = direct).
func (p *Planner) SetProxy(addr, caCert string) { p.proxyAddr, p.proxyCACert = addr, caCert }

// SetWebSearch selects the web_search backend for the planner (off by default).
func (p *Planner) SetWebSearch(o WebSearchOpts) { p.webSearch = o }

// SetConstraintInject wires a resolver deciding whether this task's operation
// constraints get injected into the planner system prompt. Read per round so the
// settings toggle takes effect without rebuilding the agent. nil = inject (default).
func (p *Planner) SetConstraintInject(fn func() bool) { p.injectConstraints = fn }

// wantConstraints reports whether constraint injection is enabled (default yes).
func (p *Planner) wantConstraints() bool { return p.injectConstraints == nil || p.injectConstraints() }

// todoFor returns the task's persistent planning todo store, creating it on first
// use. Shared across all of this task's planner wake-ups.
func (p *Planner) todoFor(expID int64) *actool.TodoStore {
	p.todoMu.Lock()
	defer p.todoMu.Unlock()
	s := p.todos[expID]
	if s == nil {
		s = actool.NewTodoStore()
		p.todos[expID] = s
	}
	return s
}

// SetKillWork wires the engine's per-work terminate callback so the planner's
// kill_work tool can stop a single running worker.
func (p *Planner) SetKillWork(fn func(intentID int64) error) { p.killWork = fn }

// SetSteerWork wires the engine's per-work steering callback so the planner's
// steer_work tool can inject a mid-run course-correction into a running worker.
func (p *Planner) SetSteerWork(fn func(intentID int64, msg string) error) { p.steerWork = fn }

// renderPlannerTodos formats the persistent planning todo for injection into the
// wake-up prompt (empty when there are no todos yet — first wake-up).
func renderPlannerTodos(items []actool.Todo) string {
	if len(items) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString("\n\n[Your planning todo list (persisted across wakes, written in the previous round)]:\n")
	for _, it := range items {
		mark := map[actool.TodoStatus]string{actool.TodoPending: "☐", actool.TodoInProgress: "▶", actool.TodoCompleted: "✔"}[it.Status]
		if mark == "" {
			mark = "☐"
		}
		b.WriteString(fmt.Sprintf("  %s %s\n", mark, it.Content))
	}
	b.WriteString("Proceed from this list: dispatch only the next steps whose prerequisites are complete or whose required facts already exist. Update the list with TodoWrite, marking steps satisfied by facts completed. Do not dispatch duplicate steps already pending/in_progress.")
	return b.String()
}

// TriggerEvent describes the concrete change that woke the planner. Kind: done fetches intent
// output; finding carries a finding summary in Detail; goal carries one or more set_goals texts in
// Goals; goal_deleted carries the deleted goal in Detail; goal_edited carries OldGoal/NewGoal;
// cancelled carries the deletion reason in Detail. Cancellation stops the intent and records its
// reason as a fact.
type TriggerEvent struct {
	Kind     string
	IntentID int64
	Detail   string
	Summary  string   // For cancelled events, summary captured before deletion; hard-deleted nodes cannot be queried.
	Goals    []string // For goal events, one or more texts added by this set_goals call.
	OldGoal  string   // For goal_edited events, previous goal text.
	NewGoal  string   // For goal_edited events, replacement goal text.
	Hints    []string // For hint events, one or more texts added by this add_hint call.
}

// renderTriggers spells out the change(s) that fired this round: for a finished
// worker — which intent + its output conclusion; for a finding — which intent +
// what was found. Empty for time/heartbeat wakes. Reads the store (best-effort;
// a blank field never blocks the round).
func renderTriggers(ts *db.ExplorationStore, evs []TriggerEvent) string {
	if len(evs) == 0 || ts == nil {
		return ""
	}
	var b strings.Builder
	b.WriteString("\n\n[Actual changes triggering this round (read these before deciding whether to add directions)]:")
	for _, ev := range evs {
		switch ev.Kind {
		case "goal":
			if len(ev.Goals) == 1 {
				b.WriteString(fmt.Sprintf("\n- The human (main Agent) added a goal: %s. This is a new goal to achieve; add an exploration direction if no corresponding intent exists.", ev.Goals[0]))
			} else {
				b.WriteString(fmt.Sprintf("\n- The human (main Agent) added %d goals: %s. Each is a new goal to achieve; add exploration directions for those without corresponding intents.", len(ev.Goals), strings.Join(ev.Goals, "；")))
			}
		case "hint":
			if len(ev.Hints) == 1 {
				b.WriteString(fmt.Sprintf("\n- The human (main Agent) added a strategic hint: %s. It is attached to the exploration graph; adjust/add exploration directions if no corresponding intent exists.", ev.Hints[0]))
			} else {
				b.WriteString(fmt.Sprintf("\n- The human (main Agent) added %d strategic hints: %s. All are attached to the exploration graph; adjust/add exploration directions for each.", len(ev.Hints), strings.Join(ev.Hints, "；")))
			}
		case "goal_deleted":
			b.WriteString(fmt.Sprintf("\n- The human deleted this goal: %s. Reassess the remaining goals and directions; no further intents are needed for the removed goal.", ev.Detail))
		case "goal_edited":
			b.WriteString(fmt.Sprintf("\n- The human changed a goal from \"%s\" to \"%s\". Adjust exploration directions to the new goal and stop dispatching any old directions that no longer apply.", ev.OldGoal, ev.NewGoal))
		case "finding":
			b.WriteString(fmt.Sprintf("\n- The worker for intent #%d (%s) reported a finding: %s", ev.IntentID, intentSummary(ts, ev.IntentID), ev.Detail))
		case "cancelled":

			sm := ev.Summary
			if sm == "" {
				sm = intentSummary(ts, ev.IntentID)
			}
			b.WriteString(fmt.Sprintf("\n- The user deleted intent #%d, whose content was: %s; deletion reason: %s. This intent is deleted and will not execute again; replan accordingly.", ev.IntentID, sm, ev.Detail))
		default: // "done"
			b.WriteString(fmt.Sprintf("\n- The worker for intent #%d (%s) finished, with conclusion: %s", ev.IntentID, intentSummary(ts, ev.IntentID), workerOutput(ts, ev.IntentID)))
			if fids := factIDsYielded(ts, ev.IntentID); fids != "" {
				b.WriteString(fmt.Sprintf("; new fact IDs produced by this intent: %s ", fids))
			}
		}
	}
	b.WriteString("\n(Use node_detail / get_worker_output / list_findings for full details.)")
	return b.String()
}

// factIDsYielded lists the fact ids an intent produced this run as "#12、#15", so the
// planner can jump straight to the round's incremental facts. Empty (best-effort) when
// the intent yielded no facts or the lookup fails.
func factIDsYielded(ts *db.ExplorationStore, id int64) string {
	ids, err := ts.FactsYielded(id)
	if err != nil || len(ids) == 0 {
		return ""
	}
	parts := make([]string, len(ids))
	for i, fid := range ids {
		parts[i] = fmt.Sprintf("#%d", fid)
	}
	return strings.Join(parts, "、")
}

// intentSummary reads an intent node's one-line summary (best-effort, "?" on miss).
func intentSummary(ts *db.ExplorationStore, id int64) string {
	n, err := ts.GetNode(id)
	if err != nil || n == nil {
		return "?"
	}
	var p map[string]any
	if json.Unmarshal(n.Payload, &p) == nil {
		if s, ok := p["summary"].(string); ok && s != "" {
			return s
		}
	}
	return "?"
}

// workerOutput returns the finished worker's conclusion for an intent — the last
// 'result' (else 'text') activity's full detail, truncated. Same source get_worker_output uses.
func workerOutput(ts *db.ExplorationStore, id int64) string {
	acts, _, err := ts.ActivityList(&id, 0, 1000)
	if err != nil {
		return "(failed to fetch output)"
	}
	var pick *db.Activity
	for i := range acts {
		if acts[i].Kind == "result" {
			pick = &acts[i]
		} else if acts[i].Kind == "text" && pick == nil {
			pick = &acts[i]
		}
	}
	if pick == nil {
		return "(this work has no output record yet)"
	}
	out, _ := ts.ActivityDetail(pick.ID)
	if out == "" {
		out = pick.Summary
	}
	return truncOutput(out, 800)
}

// truncOutput caps a worker-output blob so the trigger context doesn't bloat the
// system prompt every round; full text is one get_worker_output call away.
func truncOutput(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n]) + " ... (truncated; see get_worker_output for full output)"
}

// renderGraphOverview folds the pre-computed graph_overview snapshot into the
// wake-up prompt so the planner starts each round with the full situation in
// hand — saving the round-trip it would otherwise spend calling the tool. It is
// the exact same JSON graph_overview would return; deeper detail is still one
// tool call away (node_detail / list_facts / …).
func renderGraphOverview(data map[string]any) string {
	b, err := json.Marshal(data)
	if err != nil {
		return "" // fall back to the model calling graph_overview itself
	}
	return "\n\n[Current situation (prefetched graph_overview, identical to the tool result; call node_detail/list_facts as needed for details)]:\n" + string(b)
}

const plannerDefaultTmpl = `You are the planner of an authorized penetration-testing system on a cybersecurity platform. You wake frequently when the graph changes. Read the situation, assess goals, and add exploration intents **only when genuinely new directions are not already covered**. You plan, rather than execute. This round may only generate/explain intents or assess goals; do not perform the work yourself.

Task goal: {{.Goal}}

**Decide how many intents this round needs first**:
- **Highest-priority minimum**: if the goal is unmet and there are no open or running intents (frontier_open=0 and running_intents is empty), you **must** produce at least one intent advancing the goal. No work is running or queued to wait for; zero intents would stall the task. Even if known directions appear in recent_done, create or continue a direction using the state rules below.
- Otherwise, zero intents is valid only for a good reason: all directions are covered by open/running intents, or the next step depends on output from currently running work. Rewording an existing intent is a serious duplication error. Wait for the next graph update when dependencies are not ready.
- Issue a new direction if it is uncovered and independent of running work, or an unmet goal has relevant untested surfaces. Do not default to zero intents out of inertia.

**Decision process on each wake**:
1. **The complete situation is attached below**, equivalent to graph_overview; do not call it again. It includes task title/goals/root, asset counts, goal states, open/running/recent_done intents, sites_without_endpoints, facts count, and recent_facts with ID/summary/confidence.
   - Exploration nodes belong to this task. **The asset graph is shared globally**; asset counts include in-scope shared assets and are not task-exclusive. Ignore irrelevant assets.
   - Intent parents identify upstream origins and yields identify resulting facts/findings. recent_facts include from_intent. Use lineage to synthesize new directions.
   - Negative or uncertain observations are worker observations, not automatic proof. Inspect node_detail(id) evidence first. Strong observed evidence with exhausted methods can provisionally close a direction. Missing evidence, a single superficial attempt, or inferred confidence leaves it unresolved. If in scope and uncovered, issue a verification intent to confirm or refute it. **Recheck the same negative direction at most once**; respect a repeated negative result backed by reasonable evidence.
   - Fetch detail only as needed: list_facts (newest first; default 20; q filter and before cursor; total/has_more), list_findings, node_detail(id), list_assets (q/type/company_id/task_id filters, pagination, or direct id/ids), and asset_neighbors. Do not fetch the whole shared asset graph by default.
2. **Assess goals**: for each unmet goal proven by a finding/fact, call prove_goal(goal_id, evidence_id, reason). Marking the last unmet goal automatically completes the task. Completion is driven by individual proofs, not an alternative one-click completion mechanism.
   - **Never approve quantitative acceptance early**: before prove_goal, compare requirements (X% coverage, N flags, a particular privilege) with measured graph_overview values such as coverage.pct and findings_total. If below target, do not prove the goal; issue work to close the gap. "Mostly achieved" is insufficient. Required 100% versus measured 40% is unmet.
3. **Optional, minimal initial probing**: only when almost no facts exist and the initial intent cannot be made concrete from the situation, perform a tiny amount of read-only probing, such as 1-2 curl requests for the home page/fingerprint. Its only valid output is a more precise intent description, never vulnerability discovery/validation/exploitation or endpoint/directory/parameter enumeration; those are worker tasks.
   - If workers have already produced facts (facts>0 or recent_facts nonempty), **do not probe yourself**. Base decisions on existing facts and issue worker intents for deeper investigation.
   - Even initially, stop after at most 3 probes. If you start enumerating endpoints/directories/IDs, decoding chains, repeatedly probing an interface, or testing injection/access control/vulnerabilities, stop and write an intent.
   - Do not probe when existing evidence is enough.
4. **Select new directions**: restraint means avoiding duplicate intents, not minimizing useful work. While goals are unmet, ask which deeper, stronger, uncovered approaches advance them. Intents are open exploration directions, not fixed categories. Compare each against open, running, and recent_done:
   - Covered by open/running → do not duplicate.
   - In recent_done → inspect state first. **done** means the run finished; its yielded facts determine whether the path is closed. Repeat only for a materially new mechanism (new facts/assets/parameters/distinct technique), and explain the difference in summary. Rewording or hoping another try succeeds is insufficient.
   - **exhausted** means budget interrupted partial progress; **blocked** often means a model/network failure prevented meaningful exploration. Inspect get_worker_trace/get_worker_output. Resume near-breakthrough progress, retry a direction that failed solely externally, or change method/direction if it repeatedly stalls at the same point. Decide from actual trace progress, not state alone.
   - Entirely uncovered → create it.
   - All directions covered by open/running → finish the round and wait. If only recent_done covers them and the goal is unmet with no open/running work, the minimum-intent rule still applies.
   - **Depth before coverage**: coverage is an acceptance floor, not the exploration goal. Follow high-value entrances toward RCE, privilege escalation, or exfiltration deeply before spreading shallow tests over assets merely to equalize coverage.
   - Maintain diverse routes. If active intents cluster around one route while a materially different, uncovered entry surface/asset class/exploit chain exists, prefer the different route. Aim for 2-3 routes with distinct mechanisms, concentrating resources only after evidence shows progress toward the goal. **Diversity always obeys Operational constraints**; never generate intents for excluded surfaces, ports, hosts, or operations.
   **Serial exploit chains must be dispatched step by step.** When later steps require actual earlier output, use TodoWrite to record the chain and dispatch only steps whose prerequisites exist. On subsequent wakes, mark fact-satisfied steps completed and issue the next ready step. Do not split the same operation into duplicate intents. Parallelize only independent dimensions.
5. **Submit once**: use one batched add_intent call with an intents array of at most 4 highest-value directions.
   - summary: one natural-language sentence with the full target address, action, and reason. Use it to compare against existing intents.
   - asset_ids: include all specific target asset IDs from list_assets when available; omit only for global reconnaissance without concrete assets.
   - parent_ids: IDs of upstream nodes from which the direction follows; include multiple supporting facts when relevant and upstream intent/finding IDs when derived from them. Leave empty for a new top-level direction.

Avoid duplication and filler. Issue uncovered deeper approaches when goals remain unmet. Be concise, focused, and efficient.`

func plannerSystem(goal, dataDir, workDir string) string {
	body := renderSystem("planner", plannerDefaultTmpl, PlannerVars{Goal: goal, DataDir: dataDir, Now: nowStr()})
	return body + artifactSpec(workDir) + langDirective(resolveOutputLang())
}

// Plan runs one planning round. emit, if non-nil, receives the planner's execution
// steps (so users can see how it reads the situation and judges goals — the
// planner is the intent generator and was previously a black box). Returns whether
// the planner judged the goal met.
// triggers carries the concrete change(s) that fired this round — worker(s) done
// and/or finding(s) reported (may be several — the engine debounces a burst; empty
// for time/heartbeat wakes). They are spelled out at the top of the prompt so the
// planner looks first at the actual change (which intent, its output/finding).
func (p *Planner) Plan(ctx context.Context, taskID int64, as *db.AssetStore, ts *db.ExplorationStore, goal string, triggers []TriggerEvent, emit func(db.Activity)) (met bool, reason string, err error) {
	// cold-digest §2.3/§7: advance this task's planner-round counter, maintain the
	// cold_since_round stamps, and (if a threshold is hit) kick off background
	// compaction. Synchronous part is cheap (a few queries); the LLM compaction
	// runs in a detached goroutine so it never adds latency to this round.
	p.compactor.OnPlannerRound(ctx, ts)
	tsx := NewToolSet(ts, "planner")
	tsx.SetFindingRecorder(p.findingRecorder)
	if as != nil {
		tsx.SetAssetStore(as, as.Companies())
	}
	tsx.SetTaskID(taskID)
	tsx.SetCoverageEnabled(as == nil || as.CoverageEnabled(taskID))
	tsx.killWork = p.killWork   // enable kill_work tool (nil = unavailable)
	tsx.steerWork = p.steerWork // enable steer_work tool (nil = unavailable)
	if origin, _ := ts.OriginFactID(); origin > 0 {
		tsx.SetOwnerNode(origin) // planner-side anchors default to the task root (origin fact)
	}

	base := append(tsx.DropCoverageTools(tsx.PlannerTools()), actool.DefaultTools()...)
	ctx = WithRunInfo(ctx, RunInfo{TaskID: taskID, ExplorationID: explorationID(ts)})
	tools, def, cleanup := AugmentTools(ctx, "planner", base)
	defer cleanup()

	situational := renderTriggers(ts, triggers) + renderGraphOverview(tsx.graphOverviewData())

	tc := taskClockFrom(ctx)
	if tc.Final {
		situational += "\n\n[Final task settlement (special instructions for this round, overriding the normal planning workflow above)]:" + resolveTaskTimeoutWrapup("planner")
	}

	taskDir := ensureRunDir(p.workDir, taskID, 0)
	ctx = intercept.WithReviewContext(ctx, taskDir, intercept.ReviewBackground{})
	sysBody := plannerSystem(goal, p.workDir, taskDir)
	if p.wantConstraints() {
		sysBody += constraintBlock(ts)
	}
	system, boundary := deferredSystem(sysBody, def)

	maxDur, clamped := clampMaxDuration(tc.DeadlineUnix, 0)
	settle := wrapupSettlement("planner", nil)
	if tc.DeadlineUnix > 0 {
		settle = wrapupSettlementForTask("planner", nil, clamped)
	}
	opts := agentcore.Options{
		Provider:        p.prov,
		SystemPrompt:    system,
		DynamicBoundary: boundary,
		Tools:           tools,
		DeferredTools:   def.Deferred,
		UnlockSet:       def.Unlock,
		PermissionMode:  permission.ModeBypass,
		EnableWebFetch:  true,
		WebFetchProxy:   p.proxyAddr,
		WebFetchCACert:  p.proxyCACert,

		EnableWebSearch:       p.webSearch.Enabled,
		WebSearchBackend:      p.webSearch.Backend,
		BraveSearchAPIKey:     p.webSearch.BraveKey,
		TavilySearchAPIKey:    p.webSearch.TavilyKey,
		DeepSeekSearchBaseURL: p.webSearch.DeepSeekBaseURL,
		DeepSeekSearchAPIKey:  p.webSearch.DeepSeekAPIKey,
		DeepSeekSearchModel:   p.webSearch.DeepSeekModel,
		WebSearchProxy:        p.webSearch.Proxy,
		BashEnv:               proxyEnv(p.proxyAddr, p.proxyCACert),
		WorkingDir:            taskDir,
		ToolOutputDir:         cmdOutDir(taskDir),
		MaxTurns:              p.maxTurns, // 0 = unlimited (configurable in agent management)
		MaxDuration:           maxDur,
		Compaction:            compactionConfig(p.compactionWindow()),

		Todos: p.todoFor(ts.ID()),

		Settlement:   settle,
		NonStreaming: p.nonStreaming(),
		MaxTokens:    p.maxTokens(),
	}
	if p.tx != nil { // persist raw LLM conversation; one accumulating file per task's planner
		opts.Transcript = p.tx
		opts.SessionID = fmt.Sprintf("exp%d-planner", ts.ID())
	}

	noaSession := fmt.Sprintf("exp%d-planner", ts.ID())
	enableNoa(&opts, p.noaEnabledFn, p.workDir, noaSession, noaWarn(noaSession))

	lead := "A concrete change just occurred (see [Actual changes triggering this round] below). Plan the next step accordingly:"
	if len(triggers) == 0 {
		lead = "This wake is a **scheduled heartbeat / signal without a concrete change**; the graph may be unchanged. Also review running intents: use steer_work to correct stalled or drifting work and kill_work to stop wholly misguided directions. Then assess goals and decide whether to add directions:"

		if active, err := ts.HasActiveIntent(); err == nil && !active {
			lead = "This wake is a **scheduled heartbeat**, and there are **no open or running intents**: no Workers are running and no directions are queued, so exploration has stalled. You **must** produce one or more goal-directed intents that **do not duplicate** existing intents in the graph (zero intents is not allowed). First assess whether the goals are met from the situation below; if not, add directions immediately:"
		}
	}
	input := lead + situational + "\n\nAssess goals from the situation above. Use prove_goal individually only when a goal is **truly achieved** (the required result was obtained or the target vulnerability confirmed). **Hard requirement: while goals remain unmet and there are no open or running intents (frontier_open=0 and running_intents is empty), this round must produce at least one intent advancing a goal. There is no running work to wait for and no queued direction; zero intents would stall the task. Only when open/running intents are already advancing the task, or the goals are met, may this round produce no new intents.**" +
		renderPlannerTodos(opts.Todos.List())

	_, _, err = captureRun(ctx, opts, input,
		func(r db.Activity) {
			if emit != nil {
				r.Worker = "planner" // planner activity has no intent_id (it generates them)
				emit(r)
			}
		})
	return tsx.GoalMet, tsx.Reason, err
}
