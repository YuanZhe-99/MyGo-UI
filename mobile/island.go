package mobile

import (
	"fmt"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/mobile"
	"time"
)

// The island dimensions are in density-independent pixels.
const (
	IslandHeight = 64
	IslandBottom = 12
)

var islandShadow = style.LightDark(style.RGBA(0, 0, 0, 0.18), style.RGBA(0, 0, 0, 0.5))

// Placement selects the position of mobile navigation.
type Placement string

const (
	Bottom     Placement = ""
	SideOnWide Placement = "side_on_wide"
	Side       Placement = "side"
)

// Rail returns whether to render a rail and which edge to use.
func (p Placement) Rail(wide, right bool) (bool, bool) {
	show := p == Side || p == SideOnWide && wide
	return show, show && right
}

// Destination pairs an accessible localized name with a host-supplied glyph.
type Destination struct {
	Label string
	Icon  *ui.SVG
	Badge func() // optional content mounted in the owning tab
}

// IslandColors supplies the tab colors and an optional outline for the island.
type IslandColors struct{ SurfaceContainer, SecondaryContainer, OnSecondaryContainer, OnSurfaceVariant, Outline style.Color }

// FloatingIsland draws an animated navigation bar and reports selection to its owner.
// Inputs: safeBottomFn returns only the inset not already applied by the parent.
func FloatingIsland(key string, mc IslandColors, pad float32, items []Destination, selected func() int, choose func(int), safeBottomFn func() float32) {
	animOpts := ui.Animation{Duration: 250 * time.Millisecond, Ease: ui.EaseInOut}
	ui.Row().Key(key+"-island-wrap").Style(
		style.Position(style.Absolute), style.Left(pad), style.Right(pad),
		style.Bottom(func() float32 { return IslandBottom + safeBottomFn() }),
		style.Justify(style.Center),
	).Children(func() {
		bar := ui.Row().Key(key+"-island").Style(
			style.Height(IslandHeight), style.Padding(8), style.Gap(4), style.Radius(IslandHeight/2),
			style.Background(mc.SurfaceContainer),
			style.Shadow(style.BoxShadow{X: 0, Y: 3, Blur: 10, Spread: 0, Color: islandShadow}),
		).Role(ui.RoleTabList)
		if mc.Outline.IsSet() {
			bar.Style(style.BorderWidth(1), style.BorderColor(mc.Outline))
		}
		bar.Children(func() {
			for i, d := range items {
				idx := i
				dest := d
				onFn := func() bool { return selected() == idx }
				pad := ui.AnimateTo(func() float32 {
					if onFn() {
						return 20
					}
					return 16
				}, animOpts)
				tint := ui.AnimateTo(func() float32 { return b2f(onFn()) }, animOpts)
				fgFn := func() style.Color {
					if onFn() {
						return mc.OnSecondaryContainer
					}
					return mc.OnSurfaceVariant
				}
				bgFn := func() style.Color {
					if v := tint.Get(); v > 0.01 {
						return mc.SecondaryContainer.Alpha(v)
					}
					return style.Transparent
				}
				item := ui.Row().Key(fmt.Sprint(key+"-nav-", idx)).Style(
					style.Height(IslandHeight-16), style.Gap(8), style.Radius((IslandHeight-16)/2),
					style.PaddingLeft(pad.Get), style.PaddingRight(pad.Get),
					style.Background(bgFn),
					style.Align(style.Center), style.Overflow(style.Clip),
				).Role(ui.RoleTab).Label(dest.Label).Checked(onFn).Tooltip(func() string {
					if !onFn() {
						return dest.Label
					}
					return ""
				}).OnClick(func() {
					choose(idx)
				})
				mobile.Ink(item)
				item.Children(func() {
					ui.Icon(dest.Icon).Style(style.Width(24), style.Height(24), style.TextColor(fgFn))
					ui.Show(onFn, func() {
						ui.Text(dest.Label).Style(style.FontSize(14), style.FontWeight(600), style.TextColor(mc.OnSecondaryContainer), style.NoWrap(true))
					})
					if dest.Badge != nil {
						dest.Badge()
					}
				})
			}
		})
	})
}

// b2f is 1 for true and 0 for false, an animation's target.
func b2f(b bool) float32 {
	if b {
		return 1
	}
	return 0
}
