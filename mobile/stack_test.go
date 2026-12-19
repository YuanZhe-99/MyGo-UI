package mobile

import (
	"slices"
	"testing"
	"time"

	"github.com/YuanZhe-99/MyGo-UI/uitest"
	"github.com/egoist/mygo/ui"
)

// TestFollowStack checks cancellation, replacing a branch, modal priority and stale forward history.
func TestFollowStack(t *testing.T) {
	paths := ui.NewSignalFunc([]string{"/", "/one", "/one/edit"}, slices.Equal[[]string])
	modal := ui.NewSignal(false)
	pops := 0
	back := BackRouter{func() bool {
		if !modal.Get() {
			return false
		}
		modal.Set(false)
		return true
	}, func() bool {
		p := paths.Get()
		if len(p) < 2 {
			return false
		}
		pops++
		paths.Set(p[:len(p)-1])
		return true
	}}
	var r *ui.Router
	tt := ui.NewTester(func() {
		r = back.FollowStack(paths.Get, modal.Get, func(route *ui.Route) { ui.Text(route.Path()) })
	}, 360, 640)
	defer tt.Close()
	settle := func(path string) {
		t.Helper()
		tt.Frame()
		tt.Advance(time.Second)
		tt.Frame()
		if r.Path() != path || !tt.HasText(path) {
			t.Fatalf("current path %q, expected %q", r.Path(), path)
		}
	}
	settle("/one/edit")
	g := r.BeginBack()
	if g == nil {
		t.Fatal("missing preview")
	}
	g.Update(.6)
	tt.Frame()
	g.Cancel()
	settle("/one/edit")
	paths.Set([]string{"/", "/two", "/two/edit"})
	settle("/two/edit")
	modal.Set(true)
	tt.Frame()
	tt.Key(0, ui.KeyBack)
	settle("/two/edit")
	if pops != 0 || modal.Get() {
		t.Fatal("back leaked through the modal")
	}
	r.BeginBack().Finish()
	settle("/two")
	r.Forward()
	settle("/two")
	if pops != 1 {
		t.Fatal("wrong number of committed pops")
	}
	paths.Set(nil)
	settle("/")
	if r.BeginBack() != nil || pops != 1 {
		t.Fatal("root consumed Back")
	}
	uitest.AssertReactive(t, tt)
}
