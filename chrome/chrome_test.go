package chrome

import (
	"github.com/egoist/mygo/ui"
	"testing"
)

// TestCaptionAlignment checks the oversized toolbar and full-screen cases.
func TestCaptionAlignment(t *testing.T) {
	h, a, b := TitleBarMetrics(ui.TitleBar{Height: 67, Bottom: 31}, 44, 30)
	if a+15 != 24 || a+b+30 != h || h != 44 || PaneCorner("darwin", true) != 0 || PaneCorner("windows", false) != 4 {
		t.Fatal(h, a, b)
	}
}
