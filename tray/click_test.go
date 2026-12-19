package tray

import (
	"testing"
	"time"
)

// TestTrayClickRouter covers single, double, right and stale clicks.
func TestTrayClickRouter(t *testing.T) {
	type step struct {
		name      string
		run       func(r *ClickRouter, advance func(time.Duration), fireAll func(), setOpen func(bool))
		wantOpen  int
		wantClose int
		wantFocus int
	}

	cases := []step{
		{
			name: "delayed timer cannot turn a late second click into a double click",
			run: func(r *ClickRouter, advance func(time.Duration), fireAll func(), _ func(bool)) {
				r.Click()
				advance(DoubleClickWindow + time.Millisecond)
				r.Click()
				fireAll()
			}, wantOpen: 1, wantClose: 1,
		},
		{
			name: "closed single click opens after 250ms delay",
			run: func(r *ClickRouter, advance func(time.Duration), fireAll func(), _ func(bool)) {
				r.Click()
				advance(DoubleClickWindow)
				fireAll()
			},
			wantOpen: 1,
		},
		{
			name: "open single click closes immediately",
			run: func(r *ClickRouter, _ func(time.Duration), fireAll func(), setOpen func(bool)) {
				setOpen(true)
				r.Click()
				fireAll()
			},
			wantClose: 1,
		},
		{
			name: "closed double click focuses window with zero panel flash",
			run: func(r *ClickRouter, advance func(time.Duration), fireAll func(), _ func(bool)) {
				r.Click()
				advance(80 * time.Millisecond)
				r.Click()
				// Even if the stale timer callback already sat in the main-thread queue,
				// timerGen must reject it so the panel never opens.
				fireAll()
			},
			wantOpen:  0,
			wantFocus: 1,
		},
		{
			name: "open double click closes panel then focuses window",
			run: func(r *ClickRouter, advance func(time.Duration), fireAll func(), setOpen func(bool)) {
				setOpen(true)
				r.Click()
				setOpen(false)
				advance(100 * time.Millisecond)
				r.Click()
				fireAll()
			},
			wantClose: 1,
			wantFocus: 1,
		},
		{
			name: "macOS NSPopover PanelClosed before OnClick focuses window on quick second click",
			run: func(r *ClickRouter, advance func(time.Duration), fireAll func(), _ func(bool)) {
				// System closed popover before delivering OnClick.
				r.PanelClosed()
				advance(20 * time.Millisecond)
				r.Click()
				fireAll()
			},
			wantOpen:  0,
			wantFocus: 1,
		},
		{
			name: "right click cancels pending single click and closes open panel",
			run: func(r *ClickRouter, advance func(time.Duration), fireAll func(), setOpen func(bool)) {
				r.Click()
				advance(50 * time.Millisecond)
				r.RightClick()
				fireAll()
				setOpen(true)
				r.RightClick()
			},
			wantOpen:  0,
			wantClose: 1,
			wantFocus: 0,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			now := time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)
			open := false
			var opens, closes, focuses int
			var timers []func()
			r := &ClickRouter{
				now: func() time.Time { return now },
				after: func(_ time.Duration, fn func()) {
					timers = append(timers, fn)
				},
				openPanel:   func() { opens++; open = true },
				closePanel:  func() { closes++; open = false },
				focusWindow: func() { focuses++ },
				panelOpen:   func() bool { return open },
			}
			advance := func(d time.Duration) { now = now.Add(d) }
			fireAll := func() {
				q := timers
				timers = nil
				for _, fn := range q {
					fn()
				}
			}
			setOpen := func(v bool) { open = v }
			tc.run(r, advance, fireAll, setOpen)
			if opens != tc.wantOpen || closes != tc.wantClose || focuses != tc.wantFocus {
				t.Fatalf("got open=%d close=%d focus=%d, want open=%d close=%d focus=%d",
					opens, closes, focuses, tc.wantOpen, tc.wantClose, tc.wantFocus)
			}
		})
	}
}
