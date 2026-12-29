package server

import (
	"math"

	"github.com/wilbowes/EchoMuse/pkg/board"
)

// ringLEDFor is the LED nearest angleDeg on a 12-LED ring whose LED 0 sits at
// led0 degrees, both clockwise from 12 o'clock. On both Dots the LEDs straddle
// the hours (225 and 195), so 6 o'clock lands halfway and takes the LED
// clockwise of it: directionLift lights both.
func ringLEDFor(angleDeg, led0 float64) int {
	i := int(math.Floor((angleDeg-led0)/30+0.5)) % 12
	if i < 0 {
		i += 12
	}
	return i
}

// How much an LED brightens: up to the voice, or beside it.
const (
	liftAt     = 150
	liftBeside = 60
)

// directionLift is how much each LED brightens to point at angleDeg: the LED
// there strongly and its neighbours softly, or, for a direction nearer the gap
// between two LEDs than either, those two alike and nothing else. One bright
// LED is up to 15 degrees off, which on both Dots is every hour.
func directionLift(angleDeg, led0 float64) (lift [12]int) {
	near := ringLEDFor(angleDeg, led0)
	// How far past that LED's centre, -15 to 15.
	off := math.Mod(angleDeg-led0-float64(near)*30+720+180, 360) - 180
	next, prev := (near+1)%12, (near+11)%12
	switch {
	case off > 7.5:
		lift[near], lift[next] = liftAt, liftAt
	case off < -7.5:
		lift[near], lift[prev] = liftAt, liftAt
	default:
		lift[near], lift[next], lift[prev] = liftAt, liftBeside, liftBeside
	}
	return lift
}

// PointAt is the listening ring with one part brighter, towards angleDeg
// (clockwise from 12 o'clock), as directionLift says. The scene's own colour
// is lifted towards white, never replaced, as the ring can be any colour. At
// night it is the dim ring's own colour turned up, so the ring stays dim and
// warm. It is part of the animation's colours, so whatever repaints the ring
// (the volume arc's end) keeps it. Only a solid ring can point.
func PointAt(spec AnimSpec, angleDeg float64, night bool) AnimSpec {
	if spec.Pattern != "solid" || angleDeg < 0 {
		return spec
	}
	return pointAt(spec, directionLift(angleDeg, board.CurrentLayout().RingLED0), night)
}

func pointAt(spec AnimSpec, lift [12]int, night bool) AnimSpec {
	colors := make([][3]uint8, 12)
	for i, l := range paletteFrame(spec.Colors) {
		c := [3]uint8{l.R, l.G, l.B}
		for ch, v := range c {
			switch {
			case lift[i] == 0:
			case !night:
				c[ch] = uint8(min(int(v)+lift[i], 255))
			case lift[i] == liftAt:
				c[ch] = uint8(min(float64(v)*3, 255))
			default:
				c[ch] = uint8(min(float64(v)*1.6, 255))
			}
		}
		colors[i] = c
	}
	spec.Colors = colors
	return spec
}
