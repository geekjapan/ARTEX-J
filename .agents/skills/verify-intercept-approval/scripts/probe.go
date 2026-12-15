package main

import (
	"context"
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

func decide(i *intercept.Interceptor, id int64, allowed bool) error {
	return i.Decide(id, allowed, "probe", "127.0.0.1")
}

// turboTask creates a task with the given stored Turbo mode and returns a
// context that carries its scope. The scope reports Turbo as on, so every
// attempt reaches the store, which decides from the task row.
func turboTask(d *db.DB, stored bool, parent context.Context) context.Context {
	task, err := d.CreateTaskWithOptions("formal check", "formal check", db.TaskCreateOptions{Turbo: stored})
	must(err)
	taskID := fmt.Sprint(task.ID)
	ctx := intercept.WithTaskContext(parent, taskID, "probe", func(db.Activity) {})
	return intercept.WithTargetScope(ctx, intercept.TargetScope{TaskID: taskID, Turbo: func() bool { return true }})
}

func lastPending(d *db.DB) int64 {
	var id int64
	must(d.QueryRow(`SELECT max(id) FROM intercept_pending`).Scan(&id))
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
	// db.Open applies the product schema and migrations, so the probes run the
	// production SQL against the production tables.
	d, err := db.Open(os.Getenv("ARTEX_FORMAL_DSN"))
	must(err)
	defer d.Close()
	count := 0
	permutations(nil, []int{0, 1, 2, 3}, func(order []int) {
		id := create(d)
		for step, index := range order {
			v := decisions[index]
			won, err := d.ResolveIntercept(id, v.status, v.action, "probe", "system")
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
				won, err := d.ResolveIntercept(id, v.status, v.action, "concurrent probe", "system")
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
		must(decide(i, id, allow))
		if err := decide(i, id, !allow); err != intercept.ErrAlreadyDecided {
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
		intercept.FormalBeforeRegister = func(id int64) { must(decide(i, id, allow)) }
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
	intercept.FormalBeforeTimeout = func(id int64) { must(decide(i, id, false)) }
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

	// Turbo on: the ask is accepted with no operator, and a later click loses.
	{
		i := intercept.New(d)
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		if !i.HandleAsk(turboTask(d, true, ctx), 0, intercept.Decision{}, "Bash", []byte(`{}`)) || ctx.Err() != nil {
			panic("Turbo did not accept the ask of a task in Turbo mode")
		}
		cancel()
		id := lastPending(d)
		checkStored(d, id, decision{"allowed", "allow"})
		if err := decide(i, id, false); err != intercept.ErrAlreadyDecided {
			panic(fmt.Sprintf("FIRST_DECISION_CHANGED: a click after the Turbo acceptance returned %v", err))
		}
		checkStored(d, id, decision{"allowed", "allow"})
	}
	// Turbo off in the task row: the store refuses, and the operator's denial decides.
	{
		i := intercept.New(d)
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		seen := false
		intercept.FormalBeforeTurbo = func(id int64) {
			if !seen {
				seen = true
				go func() { time.Sleep(100 * time.Millisecond); must(decide(i, id, false)) }()
			}
		}
		got := i.HandleAsk(turboTask(d, false, ctx), 0, intercept.Decision{}, "Bash", []byte(`{}`))
		intercept.FormalBeforeTurbo = nil
		if ctx.Err() != nil || got || !seen {
			panic("NO_UNAPPROVED_RETURN: an ask of a task not in Turbo mode was accepted, or its denial was lost")
		}
		cancel()
		checkStored(d, lastPending(d), decision{"denied", "deny"})
	}
	// Turbo on, but an operator denies immediately before the Turbo attempt.
	{
		i := intercept.New(d)
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		seen := false
		intercept.FormalBeforeTurbo = func(id int64) {
			if !seen {
				seen = true
				must(decide(i, id, false))
			}
		}
		got := i.HandleAsk(turboTask(d, true, ctx), 0, intercept.Decision{}, "Bash", []byte(`{}`))
		intercept.FormalBeforeTurbo = nil
		if ctx.Err() != nil || got || !seen {
			panic("NO_UNAPPROVED_RETURN: Turbo overrode a manual denial that won before its attempt")
		}
		cancel()
		checkStored(d, lastPending(d), decision{"denied", "deny"})
	}
	fmt.Println("PASS: Turbo accepts only by winning; a stored mode that is off and a prior denial are respected")
}
