package server

import (
	"math"

	"github.com/wilbowes/EchoMuse/pkg/board"
)

// ringLEDFor is the LED nearest angleDeg on a 12-LED ring whose LED 0 sits at
// led0 degrees, both clockwise from 12 o'clock. Biscuit's LEDs sit on the
// hours (240); the Dot 3's straddle them (195), so a microphone on the hour
// lands halfway and takes the LED clockwise of it, its neighbour lit beside.
func ringLEDFor(angleDeg, led0 float64) int {
	i := int(math.Floor((angleDeg-led0)/30+0.5)) % 12
	if i < 0 {
		i += 12
	}
	return i
}

// PointAt is the listening ring with one part brighter, towards angleDeg
// (clockwise from 12 o'clock): the LED there strongly, its neighbours softly.
// The scene's own colour is lifted towards white, never replaced, as the ring
// can be any colour. At night it is the dim ring's own colour turned up, so
// the ring stays dim and warm. It is part of the animation's colours, so
// whatever repaints the ring (the volume arc's end) keeps it. Only a solid
// ring can point.
func PointAt(spec AnimSpec, angleDeg float64, night bool) AnimSpec {
	if spec.Pattern != "solid" || angleDeg < 0 {
		return spec
	}
	return pointAt(spec, ringLEDFor(angleDeg, board.CurrentLayout().RingLED0), night)
}

func pointAt(spec AnimSpec, at int, night bool) AnimSpec {
	colors := make([][3]uint8, 12)
	for i, l := range paletteFrame(spec.Colors) {
		colors[i] = [3]uint8{l.R, l.G, l.B}
	}
	lift := func(i, add int, times float64) {
		c := &colors[(i+12)%12]
		for ch, v := range c {
			if night {
				c[ch] = uint8(min(float64(v)*times, 255))
			} else {
				c[ch] = uint8(min(int(v)+add, 255))
			}
		}
	}
	lift(at, 150, 3)
	lift(at-1, 60, 1.6)
	lift(at+1, 60, 1.6)
	spec.Colors = colors
	return spec
}
