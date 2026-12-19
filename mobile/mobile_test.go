package mobile

import "testing"

// TestAdaptiveLayout checks the IME boundary, narrow hinge and tablet posture.
func TestAdaptiveLayout(t *testing.T) {
	if NavInset(false, 120) != 16 || NavInset(false, 30) != 92 || NavInset(true, 10) != 20 || CanSplit(600, 900, Posture{}) || !CanSplit(560, 740, Posture{true, true}) || !CanSplit(720, 600, Posture{}) {
		t.Fatal("bad adaptive geometry")
	}
}
