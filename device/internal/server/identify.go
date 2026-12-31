package server

import (
	"log"
	"math"
	"time"

	"github.com/wilbowes/EchoMuse/pkg/led"
)

// How long the Echo flashes when the dashboard asks: identifyQuiet with the
// ring alone, then with a chime as well, for an Echo that is out of sight (the
// owner, 2026-12-31). The device owns it: no controller failure can leave the
// ring held. A press of the action button ends it at any time.
const (
	identifyQuiet    = 30 * time.Second
	identifyDuration = 45 * time.Second
)

const (
	identifyChimeEvery = 1200 * time.Millisecond // two pulses of the ring

	identifyPeriod = 600 * time.Millisecond
	identifyTick   = 50 * time.Millisecond
)

// identifyPeak is the pulse's brightest colour. Red is mute, orange is "no
// controller", cyan is the volume arc, white is pending and amber is a ringing
// timer, so violet cannot be mistaken for any of them.
var identifyPeak = [3]float64{150, 70, 255}

// identifyState is the ring's top layer: "which Echo is this?". While it is
// active every write to the ring except its own is dropped (see gatedRing),
// whatever else owns the ring: a turn, a reply, the mute ring, the volume arc,
// the link pulse or a flash. Those keep updating their state underneath, and
// the ring is handed back to whichever of them applies when identify ends.
//
// The mute BUTTON's LED is a separate GPIO and is untouched, so it keeps
// showing mute for free.
type identifyState struct {
	gen      uint64
	active   bool
	start    time.Time
	deadline time.Time
	chimeAt  time.Time // the next chime
	quiet    bool      // no chime has played, so there is none to stop

	// render makes one chime and play sounds it, nil stopping one (cmd gives
	// both). Apart, because rendering asks for the volume, whose lock may be
	// held by a painter waiting on identifyMu.
	render func() []float64
	play   func([]float64)

	report func(active bool) // told when it starts and when it ends

	swallow bool // the press that ended it: its release goes nowhere either
}

// SetIdentifySound gives Identify its chime.
func (s *Server) SetIdentifySound(render func() []float64, play func([]float64)) {
	s.identifyMu.Lock()
	s.identify.render, s.identify.play = render, play
	s.identifyMu.Unlock()
}

// OnIdentifyChange has f told when Identify starts and when it ends.
func (s *Server) OnIdentifyChange(f func(active bool)) {
	s.identifyMu.Lock()
	s.identify.report = f
	s.identifyMu.Unlock()
}

// ReportIdentify tells f whether Identify runs. One report at a time, each
// reading the state itself, so the last one sent is always the truth however a
// start and a press cross. It writes to the link: never from a painter or the
// button's own goroutine.
func (s *Server) ReportIdentify() {
	s.identifyReportMu.Lock()
	defer s.identifyReportMu.Unlock()
	s.identifyMu.Lock()
	report, active := s.identify.report, s.identify.active
	s.identifyMu.Unlock()
	if report != nil {
		report(active)
	}
}

func (s *Server) identifyActive() bool {
	s.identifyMu.Lock()
	defer s.identifyMu.Unlock()
	return s.identify.active
}

// gatedRing is the ring controller every painter except identify writes
// through. It is the one chokepoint: the volume arc, the mute ring, a flash
// and the animators all paint directly, so guarding SetLEDs alone would leave
// them free to stomp identify.
type gatedRing struct {
	s  *Server
	lc led.Controller
}

func (g gatedRing) Init() error              { return g.lc.Init() }
func (g gatedRing) GetNumLEDs() (int, error) { return g.lc.GetNumLEDs() }
func (g gatedRing) SetLEDs(l ...led.Led) error {
	if g.s.identifyActive() {
		return nil
	}
	return g.lc.SetLEDs(l...)
}

// gatedLED returns the ring behind the identify gate, or an untyped nil while
// the LED hardware is not up yet, so callers' nil checks keep working.
func (s *Server) gatedLED() led.Controller {
	s.ledMu.Lock()
	lc := s.ledController
	s.ledMu.Unlock()
	if lc == nil {
		return nil
	}
	return gatedRing{s: s, lc: lc}
}

// identifyFrame is the whole ring at a point in the pulse (phase 0..1):
// brightness swings between 15% and 100% of the peak colour.
func identifyFrame(phase float64) []led.Led {
	b := 0.15 + 0.85*(0.5-0.5*math.Cos(2*math.Pi*phase))
	frame := make([]led.Led, numLEDs)
	for i := range frame {
		frame[i] = led.Led{
			ID: i,
			R:  uint8(math.Round(identifyPeak[0] * b)),
			G:  uint8(math.Round(identifyPeak[1] * b)),
			B:  uint8(math.Round(identifyPeak[2] * b)),
		}
	}
	return frame
}

// Identify is the dashboard's request: the ring for identifyDuration, the chime
// from identifyQuiet on.
func (s *Server) Identify() { s.StartIdentify(identifyQuiet, identifyDuration) }

// StartIdentify takes the whole ring for d, with the chime after quiet. Asked
// again while running it starts the times over and not the pulse, which keeps
// its phase (a restart reads as a flicker, the repeating-gif bug the link pulse
// once had).
func (s *Server) StartIdentify(quiet, d time.Duration) {
	s.ledMu.Lock()
	lc := s.ledController
	s.ledMu.Unlock()
	if lc == nil {
		return
	}

	now := time.Now()
	s.identifyMu.Lock()
	defer s.identifyMu.Unlock()
	s.identify.deadline = now.Add(d)
	s.identify.chimeAt = now.Add(quiet)
	if s.identify.active {
		s.hushIdentify()
		return
	}
	s.identify.gen++
	s.identify.active = true
	s.identify.start = now
	s.identify.quiet = true
	gen, start := s.identify.gen, now

	// Painted before the goroutine's first tick, on the raw controller: the
	// gate is already closed to everyone else. Every identify frame is painted
	// under identifyMu, so none can land after StopIdentify gave the ring back.
	if err := lc.SetLEDs(identifyFrame(0)...); err != nil {
		log.Printf("identify LED set failed: %v", err)
	}
	go s.runIdentify(gen, start, lc)
	go s.ReportIdentify()
}

func (s *Server) runIdentify(gen uint64, start time.Time, lc led.Controller) {
	ticker := time.NewTicker(identifyTick)
	defer ticker.Stop()
	for range ticker.C {
		s.identifyMu.Lock()
		if s.identify.gen != gen || !s.identify.active {
			s.identifyMu.Unlock()
			return
		}
		now := time.Now()
		if now.After(s.identify.deadline) {
			s.identify.active = false
			s.hushIdentify()
			s.identifyMu.Unlock()
			s.finishIdentify()
			return
		}
		phase := math.Mod(float64(time.Since(start))/float64(identifyPeriod), 1)
		if err := lc.SetLEDs(identifyFrame(phase)...); err != nil {
			log.Printf("identify LED set failed: %v", err)
		}
		// Only a chime that has room to finish.
		render := s.identify.render
		due := render != nil && !now.Before(s.identify.chimeAt) &&
			!now.Add(identifyChimeEvery).After(s.identify.deadline)
		if due {
			s.identify.chimeAt = s.identify.chimeAt.Add(identifyChimeEvery)
		}
		s.identifyMu.Unlock()
		if due {
			s.chimeIdentify(gen, now, render())
		}
	}
}

// chimeIdentify sounds a chime that was due at now, unless identify has ended
// or been asked for again while it was rendered.
func (s *Server) chimeIdentify(gen uint64, now time.Time, chime []float64) {
	s.identifyMu.Lock()
	defer s.identifyMu.Unlock()
	if s.identify.gen != gen || !s.identify.active || s.identify.chimeAt.After(now.Add(identifyChimeEvery)) {
		return
	}
	s.identify.quiet = false
	s.identify.play(chime)
}

// hushIdentify stops a chime that may be sounding. identifyMu held.
func (s *Server) hushIdentify() {
	if !s.identify.quiet && s.identify.play != nil {
		s.identify.play(nil)
	}
	s.identify.quiet = true
}

// StopIdentify ends it early, light and sound; false when it was not running.
func (s *Server) StopIdentify() bool {
	s.identifyMu.Lock()
	if !s.identify.active {
		s.identifyMu.Unlock()
		return false
	}
	s.identify.active = false
	s.hushIdentify()
	s.identifyMu.Unlock()
	s.finishIdentify()
	return true
}

// IdentifyButton takes the action button while the Echo identifies itself: the
// press ends it and does nothing else, and nor does its release. False leaves
// the event to its usual path.
func (s *Server) IdentifyButton(down bool) bool {
	if down {
		stopped := s.StopIdentify()
		s.identifyMu.Lock()
		s.identify.swallow = stopped
		s.identifyMu.Unlock()
		return stopped
	}
	s.identifyMu.Lock()
	defer s.identifyMu.Unlock()
	was := s.identify.swallow
	s.identify.swallow = false
	return was
}

// finishIdentify hands the ring to whoever owns it underneath. A volume arc
// whose window is still open was dropped, so it is repainted; its own expiry
// then hands back as usual.
func (s *Server) finishIdentify() {
	go s.ReportIdentify()
	if s.volume.DisplayActive() {
		s.volume.showLEDs(s.volume.Get())
		return
	}
	s.restoreRing()
}
