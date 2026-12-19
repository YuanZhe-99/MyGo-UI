package mobile

import (
	"slices"

	"github.com/egoist/mygo/ui"
)

// FollowStack mirrors a host's reactive screen hierarchy in a window-local predictive router.
// Inputs: paths returns absolute paths in order, starting at the root. prevent guards a modal.
// Side effects: only a committed user pop invokes Back. Forward cannot reopen discarded forms.
func (r BackRouter) FollowStack(paths func() []string, prevent func() bool, page func(*ui.Route)) *ui.Router {
	stack := ui.NewRouter("/")
	stack.HistoryMode = ui.HistoryMemory
	stack.Transition = ui.PageSlideFade
	var shown []string
	var syncing bool
	stack.BeforeNavigate = func(e ui.NavigationEvent) bool {
		if syncing {
			return true
		}
		if e.Kind != ui.NavigateBack || len(shown) < 2 || shown[len(shown)-2] != e.To {
			return false
		}
		if prevent != nil && prevent() {
			r.Back()
			return false
		}
		before := shown
		if !r.Back() {
			return false
		}
		// A synchronous host may already have mirrored the pop through WatchFunc.
		if slices.Equal(shown, before) {
			shown = before[:len(before)-1]
		}
		return true
	}
	ui.WatchFunc(paths, func(next, _ []string) {
		if len(next) == 0 {
			next = []string{"/"}
		}
		syncing = true
		defer func() { syncing = false }()
		common := 0
		for common < min(len(next), len(shown)) && next[common] == shown[common] {
			common++
		}
		switch {
		case common == 0:
			stack.Reset(next[0])
			common++
		case common < len(shown) && common < len(next):
			stack.Go(common + 1 - len(shown))
			stack.Replace(next[common])
			common++
		case common < len(shown):
			stack.Go(common - len(shown))
		}
		for _, path := range next[common:] {
			stack.Push(path)
		}
		shown = slices.Clone(next)
	}, slices.Equal[[]string])
	r.PredictiveStack(stack, prevent, page)
	return stack
}
