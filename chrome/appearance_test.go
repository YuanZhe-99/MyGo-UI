package chrome

import (
	"github.com/egoist/mygo/ui"
	"testing"
)

// TestAppearanceCycle checks that the current preference stays distinct from the OS color scheme.
func TestAppearanceCycle(t *testing.T) {
	var value *ui.Signal[string]
	tt := ui.NewTester(func() {
		value = ui.NewSignal("system")
		AppearanceButton("mode", Appearance{Current: value.Get, Apply: func(v string) { value.Set(v) }, Names: [3]string{"A", "B", "C"}})
	}, 400, 200)
	defer tt.Close()
	tt.SetDark(true)
	tt.Frame()
	for i, name := range []string{"A", "B", "C"} {
		if err := tt.Click(name); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		if value.Peek() != []string{"light", "dark", "system"}[i] {
			t.Fatal(value.Peek())
		}
	}
}
