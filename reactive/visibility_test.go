package reactive

import (
	"context"
	"slices"
	"testing"
)

// TestDemandRepeatedHideAndRelease checks cancellation order and stale surface handles across resumes.
func TestDemandRepeatedHideAndRelease(t *testing.T) {
	var active, previous context.Context
	var events []bool
	d := Demand{OnChange: func(ctx context.Context, on bool) {
		events = append(events, on)
		if on {
			if active != nil || ctx == previous || ctx.Err() != nil {
				t.Fatal("expected one fresh live subscription")
			}
			active = ctx
			return
		}
		if ctx != active || ctx.Err() != context.Canceled {
			t.Fatal("stop must receive the cancelled active context")
		}
		previous, active = ctx, nil
	}}
	set, release := d.Attach(t.Context(), false)
	set(false)
	set(true)
	set(false)
	set(false)
	if !slices.Equal(events, []bool{true, false}) {
		t.Fatalf("after repeated hide: %v", events)
	}
	set(true)
	release()
	release()
	if !slices.Equal(events, []bool{true, false, true, false}) {
		t.Fatalf("after repeated release: %v", events)
	}
	_, closeNext := d.Attach(t.Context(), true)
	set(true)
	set(false)
	release()
	if active == nil || active.Err() != nil {
		t.Fatal("stale handle stopped a later subscription")
	}
	closeNext()
	if !slices.Equal(events, []bool{true, false, true, false, true, false}) {
		t.Fatalf("after final release: %v", events)
	}
}

// TestDemandLifetime verifies overlapping windows, duplicate events and late cleanup.
func TestDemandLifetime(t *testing.T) {
	var transitions []bool
	var demand Demand
	var first context.Context
	demand.OnChange = func(ctx context.Context, visible bool) {
		transitions = append(transitions, visible)
		if visible && first == nil {
			first = ctx
		}
	}
	main, release := demand.Attach(t.Context(), true)
	panel, releasePanel := demand.Attach(t.Context(), false)
	main(true)
	panel(true)
	main(false)
	release()
	release()
	main(true)
	if len(transitions) != 1 || first.Err() != nil {
		t.Fatal("a hidden sibling cancelled active demand")
	}
	panel(false)
	if len(transitions) != 2 || first.Err() == nil {
		t.Fatal("last hide failed to cancel")
	}
	panel(true)
	releasePanel()
	if len(transitions) != 4 || transitions[3] {
		t.Fatal("missed resume or disposal")
	}
}
