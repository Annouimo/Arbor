package ui

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestNavigationGesture(t *testing.T) {
	var g navigationGesture
	now := time.Now()
	check := func(e ui.ScrollEvent, x, y int) {
		t.Helper()
		if a, b := g.step(e, now); a != x || b != y {
			t.Fatalf("%+v: got %d,%d", e, a, b)
		}
	}
	for _, c := range []struct {
		dx, dy float32
		end    ui.ScrollPhase
		x, y   int
	}{
		{5, 0, ui.ScrollEnded, 0, 0}, {80, 0, ui.ScrollCanceled, 0, 0}, {-60, 0, ui.ScrollEnded, -1, 0}, {0, 60, ui.ScrollEnded, 0, -1}, {80, 0, ui.ScrollEnded, 1, 0},
	} {
		check(ui.ScrollEvent{Phase: ui.ScrollBegan, DX: 10}, 0, 0)
		check(ui.ScrollEvent{Phase: ui.ScrollMoved, DX: c.dx, DY: c.dy}, 0, 0)
		check(ui.ScrollEvent{Phase: c.end}, c.x, c.y)
		check(ui.ScrollEvent{Momentum: true, DX: 60}, 0, 0)
	}
	check(ui.ScrollEvent{DY: -40}, 0, 1)
	check(ui.ScrollEvent{DY: -40}, 0, 0)
}
