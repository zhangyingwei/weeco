package appui

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// A switch moves as UISwitch's: the knob follows a spring, so flipping it
// again mid-flight starts from where it shows and keeps its speed, and it
// settles with a hint of overshoot instead of stopping dead. Duration is
// a spring's period, not its settle time.
var switchSpring = ui.SpringOptions{Duration: 300 * time.Millisecond, Bounce: 0.18}

// The track fills quicker than the knob travels: the on state reads at
// once, while the spring still has its say. It is a crossfade, so it
// keeps fading with Reduce Motion on.
var switchTint = ui.Animation{Duration: 160 * time.Millisecond, Ease: ui.EaseOut, NonMotion: true}

// switchKnobPosition follows on with the switch's spring. Make it in the
// component that shows the switch, and pass it to switchControl and to
// what must follow the knob, as the spinner shown in its place while an
// Agent changes.
func switchKnobPosition(on *ui.Signal[bool]) *ui.Animated {
	return ui.Spring(func() float32 {
		if on.Get() {
			return 1
		}
		return 0
	}, switchSpring)
}

// switchControl is a switch with the system's motion: a track, a knob and
// a slight stretch on the way. It keeps SwitchBase's semantics — a click,
// Enter or Space flips it, assistive technology reads it as a switch — and
// draws its own focus ring around the track.
func switchControl(on *ui.Signal[bool], pos *ui.Animated, label string) ui.Element {
	tint := ui.AnimateTo(func() float32 {
		if on.Get() {
			return 1
		}
		return 0
	}, switchTint)
	press := ui.NewAnimated(0, ui.Animation{Duration: 110 * time.Millisecond, Ease: ui.EaseOut})
	el := ui.SwitchBase(on).
		Style(s.Width(36), s.Height(20), s.NoShrink(true)).
		FocusRing(false).
		Label(label).
		OnPress(func(down bool) {
			if down {
				press.Set(1)
			} else {
				press.Set(0)
			}
		})
	el.Draw(func(p *ui.Painter, r ui.Rect) {
		th := p.Theme()
		// The fill follows on, not the spring: a track that fades as slowly
		// as the knob travels reads sluggish.
		fill := clampUnit(tint.Peek())
		off := th.Resolve(th.Border).Mix(th.Resolve(th.Text), 0.15)
		p.Fill(r, off.Mix(th.Resolve(th.Accent), fill), r.H/2)

		const inset = float32(2)
		d := r.H - 2*inset
		travel := r.W - 2*inset - d
		// The knob grows under the press and stretches with its speed, as
		// UISwitch's does; the stretch makes a fast flip read as weight
		// rather than a teleport, and gives way at rest.
		speed := pos.Velocity()
		if speed < 0 {
			speed = -speed
		}
		width := d + clampUnit(press.Peek())*1.8 + min(speed*0.35, 1.6)
		center := r.X + inset + d/2 + clampUnit(pos.Peek())*travel
		center = max(r.X+inset+d/2, min(center, r.X+r.W-inset-d/2))
		knob := ui.Rect{X: center - width/2, Y: r.Y + inset, W: width, H: d}
		knobColor := s.RGB(255, 255, 255)
		if th.Dark {
			// In dark mode the on-track is near-white (Accent); darken the knob
			// to AccentText as the track fills so the thumb keeps crisp
			// monochrome contrast against the bright track.
			knobColor = knobColor.Mix(th.Resolve(th.AccentText), fill)
		}
		p.Shadow(knob, d/2, 0, 1, 3, 0, s.RGBA(0, 0, 0, 0.25))
		p.Fill(knob, knobColor, d/2)
		if el.FocusVisible() {
			p.FocusRing(r, r.H/2)
		}
	})
	// Draw reads these values with Peek; the effect follows them and asks
	// for the repaint each time one changes, as MyGo's Draw contract asks.
	ui.Effect(func() {
		tint.Get()
		press.Get()
		pos.Get()
		el.Repaint()
	})
	return el
}

func clampUnit(v float32) float32 {
	return max(0, min(1, v))
}
