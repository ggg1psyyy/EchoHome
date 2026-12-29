package server

import (
	"math"
	"testing"
	"time"
)

// The old mapping, kept here to hold biscuit to it: round to the nearest 30
// degrees, then count from LED 0 at 240.
func oldBiscuitLED(angleDeg float64) int {
	norm := int(math.Round(angleDeg/30)) * 30
	return ((norm - 240 + 360) % 360) / 30 % 12
}

func TestRingLEDForKeepsBiscuitsMapping(t *testing.T) {
	for a := 0.0; a < 360; a += 1 {
		if got, want := ringLEDFor(a, 240), oldBiscuitLED(a); got != want {
			t.Errorf("%v degrees: LED %d, was %d", a, got, want)
		}
	}
}

// The Dot 3's microphones are on the hours and its LEDs straddle them, LED 0
// just clockwise of 6 o'clock (41C8, 2026-10-25).
func TestRingLEDForTheDot3(t *testing.T) {
	for _, c := range []struct {
		angle float64
		want  int
	}{{180, 0}, {270, 3}, {0, 6}, {90, 9}, {195, 0}, {165, 11}, {359, 5}} {
		if got := ringLEDFor(c.angle, 195); got != c.want {
			t.Errorf("%v degrees: LED %d, want %d", c.angle, got, c.want)
		}
	}
}

func TestPointAtBrightensTheRingTowardsTheVoice(t *testing.T) {
	green := AnimSpec{Pattern: "solid", Colors: [][3]uint8{{0, 180, 0}}, Listening: true, TTLSec: 30}
	got := pointAt(green, 0, false) // its neighbours are 11 and 1
	want := map[int][3]uint8{0: {150, 255, 150}, 1: {60, 240, 60}, 11: {60, 240, 60}}
	for i, c := range got.Colors {
		w, ok := want[i]
		if !ok {
			w = [3]uint8{0, 180, 0}
		}
		if c != w {
			t.Errorf("LED %d is %v, want %v", i, c, w)
		}
	}
	if len(got.Colors) != 12 || !got.Listening || got.TTLSec != 30 || len(green.Colors) != 1 {
		t.Errorf("the rest of the ring changed: %+v (from %+v)", got, green)
	}
}

// At night the ring stays dim and warm: amber turned up, never white.
func TestPointAtStaysWarmAtNight(t *testing.T) {
	amber := AnimSpec{Pattern: "solid", Colors: [][3]uint8{{51, 13, 0}}}
	got := pointAt(amber, 5, true).Colors
	if got[5] != [3]uint8{153, 39, 0} || got[4] != [3]uint8{81, 20, 0} || got[6] != got[4] || got[7] != [3]uint8{51, 13, 0} {
		t.Errorf("night ring: %v", got)
	}
}

func TestOnlyASolidRingPoints(t *testing.T) {
	off := AnimSpec{Pattern: "off"}
	if got := PointAt(off, 90, false); len(got.Colors) != 0 {
		t.Errorf("a dark ring was given colours: %+v", got)
	}
}

// The volume arc over the listening ring gives it back with its marker.
func TestTheMarkerIsPartOfTheRingUnderneath(t *testing.T) {
	ring := &recordingRing{}
	s := testServer(ring)
	s.StartAnim(pointAt(AnimSpec{Pattern: "solid", Colors: [][3]uint8{{0, 180, 0}}, Listening: true}, 0, false))
	s.Flash(9, 9, 9, 10*time.Millisecond)
	time.Sleep(50 * time.Millisecond)
	if got := ring.last(); got.R != 150 || got.G != 255 {
		t.Fatalf("LED 0 came back as %+v, without the marker", got)
	}
}
