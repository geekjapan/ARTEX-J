package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/Autumn-27/artex/db"
	"github.com/Autumn-27/norma/agentcore"
	"github.com/Autumn-27/norma/llm"
	acperm "github.com/Autumn-27/norma/permission"
	actool "github.com/Autumn-27/norma/tool"
	"github.com/Autumn-27/norma/transcript"
)

const goalsDefaultTmpl = `You decompose penetration-testing goals. Identify the **final outcomes** requested by the user, rather than planning attack steps.

**First, extract operational constraints before decomposing goals.**
Identify explicit rules in the task goal/description about **which operations are permitted or forbidden**, and record each with set_constraints. Skip this step when none are present.
- type=deny for forbidden operations, such as no port scans, no writes/deletes in production, no brute force, or excluding a subdomain.
- type=allow for explicitly permitted or restricted scope, such as passive reconnaissance only or a specified domain only.
- A constraint is neither a goal nor an attack step. It defines operational boundaries.
- **Constraints must be self-contained and name concrete targets.** Replace references such as "current target/port/IP/domain/site" with the actual values from the task. Constraints are injected separately into execution prompts, where such references lose their context.
  Example: for https://abc.example.net, write "Only test abc.example.net", not "Only test the current target". Write "Only test target port 443; do not scan other ports", not "Only test the current port". If a target address is explicit, fill it in.
- Record **only constraints explicitly stated or emphasized** in the goal/description. Never invent constraints. When the type is unclear, choose deny conservatively.
- If there are no operational constraints, **do not call set_constraints**.
After recording constraints, decompose goals.

**A goal is a final deliverable or verifiable outcome.**
Do not list these as subgoals:
- Information gathering, reconnaissance, or endpoint scanning.
- Vulnerability analysis or validation processes.
- Attack steps or exploitation techniques.
- Result verification steps.

**Decomposition rules**:
- One final outcome requested by the user → one goal.
- Multiple independent final deliverables → list them separately.
- Set vulnclass when a goal clearly corresponds to a vulnerability class; leave it empty for information gathering or business-logic goals.
- Never invent goals the user did not request.

Submit the result with set_goals.`

// goalsScopeTail is the code-owned tail appended after the editable goals body
// WHEN an asset store + task context are available. It teaches the decomposer to
// also lift the explicit asset scope out of the goal/description and register it
// via add_task_scope. Kept in code (not the DB-editable body) so it always applies
// on released DBs and can't be edited away — same pattern as the trafficTool tail.
const goalsScopeTail = `

**Additional responsibility: register test asset scope**
Extract the **explicit asset scope** from the task goal/description and record it with add_task_scope. This defines authorization and the coverage denominator. **Use the smallest scope: register only the target explicitly named by the user; never expand it yourself.**
- For a URL or hostname such as https://xxx.example.com/path or app.example.com, use its **complete hostname**, kind=subdomain, value=complete hostname.
  Example: https://a1b2c3.lab.example.net/path → kind=subdomain, value=a1b2c3.lab.example.net, not example.net.
  **Never shorten a subdomain to its root domain**. Registering all of example.com for xxx.example.com exceeds authorization.
- Use kind=root_domain, value=example.com only when the user supplied the bare root domain without a subdomain or explicitly authorized the whole site/all subdomains/domain.
- For an IP or network, use kind=ip or cidr with the exact IP/CIDR.
- Do not register company scope. A new task generally has no corresponding company record yet; leave company scope to later planning.
- Register only explicitly stated scope. Do not invent or infer unmentioned domains/IPs.
- In reason, identify the source statement for auditing.
- If no explicit scope exists, do not call add_task_scope.
Register scope first when present, then submit goals with set_goals.`

func goalsSystem(dataDir string, withScope bool) string {
	sys := renderSystem("goals", goalsDefaultTmpl, GoalsVars{DataDir: dataDir, Now: nowStr()})
	if withScope {
		sys += goalsScopeTail
	}
	return sys + langDirective(resolveOutputLang())
}

// GoalSpec is one decomposed objective.
type GoalSpec struct {
	Text      string `json:"text"`
	VulnClass string `json:"vulnclass,omitempty"`
}

// DecomposeGoals splits a pentest goal into independently verifiable goal nodes. nil provider or
// no output lets the caller fall back to rule-based splitting. The caller supplies the shared
// provider, preserving rate limiting, llmrec recording, and failover. desc supplies background
// such as target scope, flag count, and engagement instructions; neither input permits invented
// details. emit receives thinking/tool_use/result steps as Worker="planner" for round-zero UI
// activity. as and a positive taskID enable add_task_scope. ts receives goal nodes through the
// same set_goals tool used by the main agent; reading specs back supports activity and
// empty-result detection.
func DecomposeGoals(ctx context.Context, prov llm.Provider, dataDir, goalText, desc string, as *db.AssetStore, ts *db.ExplorationStore, taskID int64, emit func(db.Activity)) []GoalSpec {
	if prov == nil {
		return nil
	}
	return DecomposeGoalsWithProvider(ctx, prov, dataDir, goalText, desc, as, ts, taskID, false, 0, emit)
}

// DecomposeGoalsWithProvider is the task-runtime variant used when a task has an
// ordered provider chain. It preserves the same tools and write behavior while
// letting the caller own provider selection/failover. maxTokens is the profile's
// per-reply output cap (0 = send none).
func DecomposeGoalsWithProvider(ctx context.Context, prov llm.Provider, dataDir, goalText, desc string, as *db.AssetStore, ts *db.ExplorationStore, taskID int64, nonStreaming bool, maxTokens int, emit func(db.Activity)) []GoalSpec {
	if prov == nil {
		return nil
	}
	// Goal decomposition is a one-shot call without a transcript writer, so agentcore.Prompt does not
	// attach a session ID. Add a stable exploration-specific ID for session-header caching/sticky
	// routing (opencode zen otherwise returns 400 MissingSessionID), avoiding planner/worker naming
	// collisions and preserving llmrec.parseSession attribution.
	if ts != nil {
		ctx = transcript.WithSessionID(ctx, fmt.Sprintf("exp%d-goals", ts.ID()))
	}
	// worker="goals" tags the goal nodes' provenance; ts/taskID let set_goals link
	// each goal under the task root. This is the catalog's real set_goals tool, so a
	// web-edited description/schema on it applies here too.
	tsx := &ToolSet{as: as, ts: ts, taskID: taskID, worker: "goals"}
	// Wire add_task_scope only when we have a real asset store + task to write to.
	// goalsSystem appends the scope-extraction tail in lockstep (withScope) so the
	// prompt never asks for a tool that isn't present, and it owns the output-language
	// tail last so a DB-edited body can't drop it. Description rides in the user
	// message, NOT the {{.EngagementDescription}} var, so a prompt can't inject it twice.
	withScope := as != nil && taskID > 0
	sys := goalsSystem(dataDir, withScope)

	tools := []actool.CoreTool{tsx.setGoals(), tsx.setConstraints()}
	if withScope {
		tools = append(tools, tsx.addTaskScope())
	}
	userMsg := "Task goal:\n" + goalText
	if d := strings.TrimSpace(desc); d != "" {
		userMsg += "\n\nTask description (background that may include target scope, flag count, or engagement instructions; for reference only, do not invent details not stated here):\n" + d
	}
	// Use captureRun so every LLM step is emitted as an activity record (visible in
	// the plan tab under the round-0 marker). Falls back gracefully when emit is nil.
	captureEmit := func(r db.Activity) {
		if emit != nil {
			r.Worker = "planner"
			emit(r)
		}
	}
	captureRun(ctx, agentcore.Options{
		Provider:               prov,
		SystemPrompt:           []string{sys},
		Tools:                  tools,
		PermissionMode:         acperm.ModeBypass,
		DisableBackgroundTasks: true,

		MaxTurns:     8,
		NonStreaming: nonStreaming,
		MaxTokens:    maxTokens,
	}, userMsg, captureEmit)
	// set_goals persisted the goals directly; read them back so the caller sees what
	// was written (empty slice ⇒ the LLM produced nothing ⇒ caller falls back).
	if ts == nil {
		return nil
	}
	nodes, _ := ts.ListByKind(db.KindGoal, 10000)
	var out []GoalSpec
	for _, n := range nodes {
		var p struct {
			Text      string `json:"text"`
			VulnClass string `json:"vulnclass"`
		}
		_ = json.Unmarshal(n.Payload, &p)
		if strings.TrimSpace(p.Text) != "" {
			out = append(out, GoalSpec{Text: p.Text, VulnClass: p.VulnClass})
		}
	}
	return out
}
