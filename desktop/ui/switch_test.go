package appui

import (
	"bytes"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// switchTester shows one switch on its own, centered in a small window,
// and returns the signal and the spring that paints its knob.
func switchTester(t *testing.T) (*ui.Signal[bool], *ui.Animated, *ui.Tester) {
	t.Helper()
	on := ui.NewSignal(false)
	var pos *ui.Animated
	const label = "测试开关"
	tt := ui.NewTester(func() {
		pos = switchKnobPosition(on)
		ui.Row().Style(s.Padding(20)).Children(func() {
			switchControl(on, pos, label)
		})
	}, 200, 100)
	t.Cleanup(tt.Close)
	tt.Frame()
	return on, pos, tt
}

// The knob moves over frames instead of jumping to its target: a switch
// that lands in the same frame as the click reads as broken, not quick.
func TestSwitchKnobMovesOnASpring(t *testing.T) {
	on, pos, tt := switchTester(t)
	before := append([]byte(nil), tt.Image().Pix...)
	if err := tt.Click("测试开关"); err != nil {
		t.Fatal(err)
	}
	if !on.Peek() {
		t.Fatal("the click did not flip the switch")
	}
	tt.Advance(60 * time.Millisecond)
	if bytes.Equal(before, tt.Image().Pix) {
		t.Fatal("the switch did not repaint while its knob moved")
	}
	mid := pos.Peek()
	if mid <= 0.05 || mid >= 0.95 {
		t.Fatalf("knob at %v 60 ms in: it jumped instead of moving", mid)
	}
	tt.Advance(2 * time.Second)
	if got := pos.Peek(); got < 0.999 {
		t.Fatalf("knob rested at %v, not on", got)
	}
}

// A flip while the knob is on its way starts from where it shows and keeps
// its speed, as a spring does: it does not snap back to the start.
func TestSwitchKnobInterruptsWithoutJumping(t *testing.T) {
	on, pos, tt := switchTester(t)
	if err := tt.Click("测试开关"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(80 * time.Millisecond)
	before := pos.Peek()
	if err := tt.Click("测试开关"); err != nil {
		t.Fatal(err)
	}
	if on.Peek() {
		t.Fatal("the second click did not flip the switch back")
	}
	// The spring samples its path at the time of the change, which may be a
	// little past the last frame; it must not fall back toward the start.
	if got := pos.Peek(); got < before-0.05 {
		t.Fatalf("the reversal jumped the knob backward: %v -> %v", before, got)
	}
	tt.Advance(20 * time.Millisecond)
	if got := pos.Peek(); got < before-0.25 {
		t.Fatalf("the knob jumped backward: %v -> %v", before, got)
	}
	tt.Advance(2 * time.Second)
	if got := pos.Peek(); got > 0.001 {
		t.Fatalf("knob rested at %v, not off", got)
	}
}

// With Reduce Motion the knob is where the switch is at once, as the
// system asks.
func TestSwitchKnobSnapsWithReduceMotion(t *testing.T) {
	on, pos, tt := switchTester(t)
	tt.SetReduceMotion(true)
	if err := tt.Click("测试开关"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !on.Peek() || pos.Peek() != 1 {
		t.Fatalf("on=%v pos=%v with Reduce Motion", on.Peek(), pos.Peek())
	}
}
