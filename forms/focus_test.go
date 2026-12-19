package forms

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// TestFocusAtMount covers arriving from search while a settings page is being built.
func TestFocusAtMount(t *testing.T) {
	tt := ui.NewTester(func() {
		selected := ui.NewSignal("row")
		ui.Show(ui.NewSignal(true), func() {
			BindFocus(ui.Text("row"), selected, func(key string) bool { return key == "row" }, true)
		})
	}, 400, 160)
	defer tt.Close()
	tt.Frame()
	if writes := tt.OwnedWrites(); len(writes) > 0 {
		t.Fatalf("mutation during mount: %v", writes)
	}
}
