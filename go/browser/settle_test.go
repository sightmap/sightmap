package browser

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"
)

// TestDocumentGone checks which evaluation failures WaitSettled treats as the
// page navigating away (wait again on the new document) and which it reports.
// The Chrome test for the whole wait is opt-in, so this is what CI runs.
func TestDocumentGone(t *testing.T) {
	for _, tc := range []struct {
		name string
		err  error
		want bool
	}{
		{"navigated", fmt.Errorf("cdp: Runtime.evaluate error -32000: Inspected target navigated or closed"), true},
		{"context gone", fmt.Errorf("cdp: Runtime.evaluate error -32000: Cannot find context with specified id"), true},
		{"context destroyed", fmt.Errorf("cdp: Runtime.evaluate error -32000: Execution context was destroyed."), true},
		{"wrapped as WaitSettled returns it", fmt.Errorf("WaitSettled: track requests: %w", fmt.Errorf("cdp: Runtime.evaluate error -32000: Inspected target navigated or closed")), true},
		{"script threw", errors.New("EvalJSON: JS exception: TypeError: x is not a function"), false},
		{"connection closed", errors.New("cdp: connection closed while waiting for Runtime.evaluate"), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := documentGone(tc.err); got != tc.want {
				t.Errorf("documentGone(%q) = %v, want %v", tc.err, got, tc.want)
			}
		})
	}
}

var errGone = errors.New("cdp: Runtime.evaluate error -32000: Inspected target navigated or closed")

// fakeSettle is a clock the fakes advance: each watch costs its scripted
// duration (capped by the budget it was given, as the page script is) and each
// sleep costs what it is asked for.
type fakeSettle struct {
	t       time.Time
	watches []fakeWatch // scripted, one per call to once
	budgets []time.Duration
	sleeps  []time.Duration
}

type fakeWatch struct {
	cost time.Duration
	res  SettleResult
	err  error
}

func (f *fakeSettle) env() settleEnv {
	return settleEnv{
		now: func() time.Time { return f.t },
		sleep: func(ctx context.Context, d time.Duration) error {
			f.sleeps = append(f.sleeps, d)
			if err := ctx.Err(); err != nil {
				return err
			}
			f.t = f.t.Add(d)
			return nil
		},
		once: func(ctx context.Context, left time.Duration) (SettleResult, error) {
			f.budgets = append(f.budgets, left)
			if len(f.watches) == 0 {
				panic("settleLoop started a watch the test did not expect")
			}
			w := f.watches[0]
			f.watches = f.watches[1:]
			f.t = f.t.Add(w.cost)
			return w.res, w.err
		},
	}
}

func TestSettleLoop(t *testing.T) {
	const max = 5 * time.Second
	ms := time.Millisecond

	t.Run("navigation then quiet, within budget", func(t *testing.T) {
		f := &fakeSettle{watches: []fakeWatch{
			{cost: 100 * ms, err: errGone},
			{cost: 400 * ms, res: SettleResult{Quiet: true}},
		}}
		r, err := settleLoop(context.Background(), max, f.env())
		if err != nil || !r.Quiet || r.Elapsed != 550*ms {
			t.Fatalf("got %+v, %v; want quiet after 550ms", r, err)
		}
		if f.budgets[1] != max-150*ms {
			t.Errorf("second watch got budget %v, want %v", f.budgets[1], max-150*ms)
		}
	})

	t.Run("navigations use up the budget: not quiet, no error", func(t *testing.T) {
		f := &fakeSettle{watches: []fakeWatch{
			{cost: 2 * time.Second, err: errGone},
			{cost: 2930 * ms, err: errGone}, // after the 50ms pause, 20ms is left
		}}
		r, err := settleLoop(context.Background(), max, f.env())
		if err != nil || r.Quiet || r.Elapsed != max {
			t.Fatalf("got %+v, %v; want not quiet after %v", r, err, max)
		}
		if len(f.budgets) != 2 {
			t.Errorf("started %d watches, want 2", len(f.budgets))
		}
	})

	t.Run("pause is bounded by what is left", func(t *testing.T) {
		f := &fakeSettle{watches: []fakeWatch{
			{cost: max - 20*ms, err: errGone},
		}}
		r, err := settleLoop(context.Background(), max, f.env())
		if err != nil || r.Quiet || r.Elapsed != max {
			t.Fatalf("got %+v, %v; want not quiet after %v", r, err, max)
		}
		if len(f.sleeps) != 1 || f.sleeps[0] != 20*ms {
			t.Errorf("sleeps = %v, want [20ms]", f.sleeps)
		}
		if len(f.budgets) != 1 {
			t.Errorf("started %d watches, want 1: no CDP call once the budget is spent", len(f.budgets))
		}
	})

	t.Run("budget spent exactly by the watch: no sleep, no retry", func(t *testing.T) {
		f := &fakeSettle{watches: []fakeWatch{{cost: max, err: errGone}}}
		r, err := settleLoop(context.Background(), max, f.env())
		if err != nil || r.Quiet || r.Elapsed != max {
			t.Fatalf("got %+v, %v; want not quiet after %v", r, err, max)
		}
		if len(f.sleeps) != 0 || len(f.budgets) != 1 {
			t.Errorf("sleeps %v, watches %d; want none, 1", f.sleeps, len(f.budgets))
		}
	})

	t.Run("a page that never settles reports not quiet, as before", func(t *testing.T) {
		f := &fakeSettle{watches: []fakeWatch{{cost: max, res: SettleResult{Quiet: false}}}}
		r, err := settleLoop(context.Background(), max, f.env())
		if err != nil || r.Quiet || r.Elapsed != max {
			t.Fatalf("got %+v, %v", r, err)
		}
	})

	t.Run("unrelated error propagates", func(t *testing.T) {
		boom := errors.New("EvalJSON: JS exception: TypeError")
		f := &fakeSettle{watches: []fakeWatch{{cost: 10 * ms, err: boom}}}
		if _, err := settleLoop(context.Background(), max, f.env()); !errors.Is(err, boom) {
			t.Fatalf("err = %v, want %v", err, boom)
		}
	})

	t.Run("cancellation during the pause propagates", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		f := &fakeSettle{watches: []fakeWatch{{cost: 10 * ms, err: errGone}}}
		if _, err := settleLoop(ctx, max, f.env()); !errors.Is(err, context.Canceled) {
			t.Fatalf("err = %v, want context.Canceled", err)
		}
	})
}
