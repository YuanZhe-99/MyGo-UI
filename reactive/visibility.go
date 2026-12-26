package reactive

import "context"

// Demand aggregates visible surfaces for a single background producer.
// Call Attach and both returned functions on the UI thread. OnChange receives
// the active context on the first show and its cancelled context on the last hide.
type Demand struct {
	OnChange func(context.Context, bool)
	count    int
	active   context.Context
	cancel   context.CancelFunc
}

// Attach registers one surface. All surfaces use the same application lifetime.
// Pass visible=false while minimized or hidden, and release on unmount.
func (d *Demand) Attach(app context.Context, visible bool) (set func(bool), release func()) {
	var shown, closed bool
	hide := func() {
		d.count--
		if d.count != 0 {
			return
		}
		previous := d.active
		d.cancel()
		d.active, d.cancel = nil, nil
		if d.OnChange != nil {
			d.OnChange(previous, false)
		}
	}
	set = func(on bool) {
		if closed || shown == on {
			return
		}
		shown = on
		if on {
			d.count++
			if d.count != 1 {
				return
			}
			d.active, d.cancel = context.WithCancel(app)
			if d.OnChange != nil {
				d.OnChange(d.active, true)
			}
			return
		}
		hide()
	}
	release = func() {
		if closed {
			return
		}
		closed = true
		if shown {
			shown = false
			hide()
		}
	}
	set(visible)
	return set, release
}
