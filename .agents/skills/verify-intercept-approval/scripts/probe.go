package main

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"sync"
	"sync/atomic"
	"time"

	"github.com/Autumn-27/artex/db"
	"github.com/Autumn-27/artex/intercept"
)

func must(err error) {
	if err != nil {
		panic(err)
	}
}

type decision struct{ status, action string }

var decisions = []decision{
	{"allowed", "allow"}, {"denied", "deny"},
	{"timeout", "allow"}, {"denied", "deny"},
}

func create(d *db.DB) int64 {
	id, err := d.CreateInterceptPending(0, 0, "", "", "Bash", []byte(`{}`), "formal check",
		&db.InterceptAudit{InitialAction: "ask", Correlation: "exact", RunID: "run", ToolUseID: "call"})
	must(err)
	return id
}

func checkStored(d *db.DB, id int64, want decision) {
	got, err := d.GetInterceptDetail(id)
	must(err)
	if got == nil || got.Status != want.status || got.Audit.EffectiveAction != want.action {
		panic(fmt.Sprintf("FIRST_DECISION_CHANGED: want %+v, got %+v", want, got))
	}
}

func permutations(prefix, rest []int, visit func([]int)) {
	if len(rest) == 0 {
		visit(prefix)
		return
	}
	for i, value := range rest {
		next := append([]int{}, rest[:i]...)
		next = append(next, rest[i+1:]...)
		permutations(append(append([]int{}, prefix...), value), next, visit)
	}
}

func main() {
	s, err := sql.Open("pgx", os.Getenv("ARTEX_FORMAL_DSN"))
	must(err)
	defer s.Close()
	d := &db.DB{DB: s}

	_, err = d.Exec(`CREATE TABLE conversations (id bigint PRIMARY KEY, title text, agent_key text);
CREATE TABLE intercept_rules (id bigint PRIMARY KEY, name text);
CREATE TABLE intercept_pending (
 id bigserial PRIMARY KEY, rule_id bigint, conversation_id bigint, task_id text,
 agent_name text, tool_name text, tool_input jsonb, reason text, decision_source text,
 audit jsonb, status text DEFAULT 'pending', decided_at timestamptz,
 created_at timestamptz DEFAULT now());`)
	must(err)
	count := 0
	permutations(nil, []int{0, 1, 2, 3}, func(order []int) {
		id := create(d)
		for step, index := range order {
			v := decisions[index]
			won, err := d.ResolveIntercept(id, v.status, v.action, "probe")
			must(err)
			if won != (step == 0) {
				panic(fmt.Sprintf("FIRST_DECISION_CHANGED: order %v step %d won=%v", order, step, won))
			}
			checkStored(d, id, decisions[order[0]])
		}
		count++
	})
	fmt.Printf("PASS: all %d database serialization orders preserve the first decision\n", count)

	for round := 0; round < 20; round++ {
		id := create(d)
		var wins atomic.Int32
		var winner atomic.Int32
		start := make(chan struct{})
		var wg sync.WaitGroup
		for index, v := range decisions {
			wg.Add(1)
			go func() {
				defer wg.Done()
				<-start
				won, err := d.ResolveIntercept(id, v.status, v.action, "concurrent probe")
				must(err)
				if won {
					wins.Add(1)
					winner.Store(int32(index))
				}
			}()
		}
		close(start)
		wg.Wait()
		if wins.Load() != 1 {
			panic(fmt.Sprintf("FIRST_DECISION_CHANGED: concurrent winners=%d", wins.Load()))
		}
		checkStored(d, id, decisions[winner.Load()])
	}
	fmt.Println("PASS: 20 concurrent four-writer races have exactly one winner")

	for _, allow := range []bool{false, true} {
		i := intercept.New(d)
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		ready := make(chan struct{}, 1)
		ctx = intercept.WithTaskContext(ctx, "", "", func(db.Activity) { ready <- struct{}{} })
		result := make(chan bool, 1)
		go func() { result <- i.HandleAsk(ctx, 0, intercept.Decision{}, "Bash", []byte(`{}`)) }()
		select {
		case <-ready:
		case <-ctx.Done():
			panic("HandleAsk did not reach its waiting phase")
		}
		var id int64
		must(d.QueryRow(`SELECT max(id) FROM intercept_pending`).Scan(&id))
		must(i.Decide(id, allow))
		if err := i.Decide(id, !allow); err != intercept.ErrAlreadyDecided {
			panic(fmt.Sprintf("duplicate Decide accepted: %v", err))
		}
		select {
		case got := <-result:
			if ctx.Err() != nil || got != allow {
				panic("NO_UNAPPROVED_RETURN: HandleAsk disagreed with winner or lost its notification")
			}
		case <-ctx.Done():
			panic("HandleAsk lost the decision notification")
		}
		cancel()
	}
	fmt.Println("PASS: real HandleAsk/Decide allow, deny, and duplicate-decision paths")

	for _, allow := range []bool{false, true} {
		i := intercept.New(d)
		intercept.FormalBeforeRegister = func(id int64) { must(i.Decide(id, allow)) }
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		got := i.HandleAsk(ctx, 0, intercept.Decision{}, "Bash", []byte(`{}`))
		intercept.FormalBeforeRegister = nil
		if ctx.Err() != nil || got != allow {
			panic("LOST_EARLY_DECISION: HandleAsk missed a decision before channel registration")
		}
		cancel()
	}
	fmt.Println("PASS: early allow and deny before pending-channel registration")

	i := intercept.New(d)
	intercept.FormalBeforeTimeout = func(id int64) { must(i.Decide(id, false)) }
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	got := i.HandleAsk(ctx, 0, intercept.Decision{
		TimeoutEnabled: true, TimeoutSeconds: 1, TimeoutAction: "allow",
	}, "Bash", []byte(`{}`))
	intercept.FormalBeforeTimeout = nil
	if ctx.Err() != nil || got {
		panic("NO_UNAPPROVED_RETURN: timeout-allow overrode a winning manual denial")
	}
	fmt.Println("PASS: timeout-allow respects a manual denial that wins immediately before its UPDATE")
}
