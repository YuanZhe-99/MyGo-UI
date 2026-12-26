package chrome

import (
	"context"
	"testing"

	"github.com/YuanZhe-99/MyGo-UI/reactive"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TestOfflineNavigationSubscriptions checks page watches and producer lifetimes across clicks, removal and close.
func TestOfflineNavigationSubscriptions(t *testing.T) {
	selected := ui.NewSignal("Home")
	layout := ui.NewSignal(Rail)
	showDetails := ui.NewSignal(true)
	status := ui.NewSignal("Online")
	updates := ui.NewSignal(0)
	contexts := map[string]context.Context{}
	deliveries := map[string]int{}
	var navMounts int
	nav := func() {
		navMounts++
		ui.Column().Style(s.Width(112), s.Height(s.Fill), s.NoShrink(true)).Children(func() {
			Navigation("menu", func() []string {
				if showDetails.Get() {
					return []string{"Home", "Details"}
				}
				return []string{"Home"}
			}, func(name string) string { return name }, func(name string) {
				ui.Button(name).OnClick(func() { selected.Set(name) })
			}, nil, nil, nil, func() { ui.Text(status) })
		})
	}
	tt := ui.NewTester(func() {
		DesktopShell(Shell{Layout: layout.Get, Rail: nav, Page: func() {
			ui.DynamicOn(func() string {
				if !showDetails.Get() {
					return "Home"
				}
				return selected.Get()
			}, func(name string) {
				demand := reactive.Demand{OnChange: func(ctx context.Context, on bool) {
					if on {
						contexts[name] = ctx
					}
				}}
				_, release := demand.Attach(t.Context(), true)
				ui.OnCleanup(release)
				ui.Watch(updates.Get, func(_, _ int) { deliveries[name]++ })
				ui.Text(name + " page")
			})
		}})
	}, 640, 480)
	defer func() {
		last := contexts["Home"]
		tt.Close()
		if last != nil && last.Err() != context.Canceled {
			t.Error("window close retained the last page subscription")
		}
	}()
	tt.Frame()
	first := contexts["Home"]
	status.Set("Offline")
	tt.SetScale(2)
	tt.SetZoom(2)
	if _, ok := tt.Find("Offline"); !ok || first == nil || first.Err() != nil || contexts["Home"] != first {
		t.Fatal("offline status or zoom disrupted the current page")
	}
	checkPage := func(name, old string, previous context.Context) {
		t.Helper()
		tt.Frame()
		_, visible := tt.Find(name + " page")
		_, retained := tt.Find(old + " page")
		if !visible || retained || previous.Err() != context.Canceled || contexts[name] == nil || contexts[name].Err() != nil {
			t.Fatalf("switch %s to %s: visible=%t retained=%t old error=%v", old, name, visible, retained, previous.Err())
		}
		// Watch delivers the current value on mount. Count only the next change.
		before, stopped := deliveries[name], deliveries[old]
		updates.Set(updates.Peek() + 1)
		tt.Frame()
		if deliveries[name] != before+1 || deliveries[old] != stopped {
			t.Fatalf("on %s: deliveries=%v", name, deliveries)
		}
	}
	for _, name := range []string{"Details", "Home", "Details"} {
		old := selected.Peek()
		previous := contexts[old]
		if err := tt.Click(name); err != nil {
			t.Fatal(err)
		}
		checkPage(name, old, previous)
	}
	last := contexts["Details"]
	showDetails.Set(false)
	checkPage("Home", "Details", last)
	if _, found := tt.Find("Details"); found || navMounts != 1 || len(tt.Untracked()) != 0 || len(tt.StaticEffects()) != 0 {
		t.Fatalf("item retained=%t nav mounts=%d untracked=%v static=%v", found, navMounts, tt.Untracked(), tt.StaticEffects())
	}
}

// TestDesktopShellOwnership ensures a layout transition releases the previous page exactly once.
func TestDesktopShellOwnership(t *testing.T) {
	layout := ui.NewSignal(Sidebar)
	active := 0
	tt := ui.NewTester(func() {
		DesktopShell(Shell{
			Layout:  layout.Get,
			Sidebar: func() { ui.Box().Label("Menu").Style(s.Width(128), s.Height(s.Fill), s.NoShrink(true)) },
			Rail:    func() { ui.Box().Label("Menu").Style(s.Width(64), s.Height(s.Fill), s.NoShrink(true)) },
			TopTabs: func() { ui.Box().Label("Menu").Style(s.Width(s.Fill), s.Height(40), s.NoShrink(true)) },
			Page: func() {
				active++
				ui.OnCleanup(func() { active-- })
				ui.Box().Label("Page").Style(s.Width(s.Fill), s.Height(s.Fill))
			},
		})
	}, 640, 480)
	tt.SetScale(2)
	tt.SetZoom(2)
	for _, mode := range []Layout{Sidebar, Rail, TopTabs, Sidebar} {
		layout.Set(mode)
		tt.Frame()
		if active != 1 {
			t.Fatalf("mode %s has %d active pages", mode, active)
		}
		menu, found := tt.Find("Menu")
		page, ok := tt.Find("Page")
		if !found || !ok || page.W <= 0 || page.H <= 0 || page.X+page.W != 640 || page.Y+page.H != 480 {
			t.Fatalf("mode %s: menu=%+v page=%+v", mode, menu, page)
		}
		if mode == TopTabs {
			if page.Y != menu.Y+menu.H || page.X != 0 || menu.W != 640 {
				t.Fatalf("top tabs: menu=%+v page=%+v", menu, page)
			}
		} else if page.X != menu.X+menu.W || page.Y != 0 || menu.H != 480 {
			t.Fatalf("mode %s: menu=%+v page=%+v", mode, menu, page)
		}
	}
	tt.Close()
	if active != 0 {
		t.Fatal("page retained after close")
	}
}
