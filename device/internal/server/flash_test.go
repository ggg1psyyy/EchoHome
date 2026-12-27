package server

import (
	"math"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/wilbowes/EchoMuse/pkg/led"
)

type recordingRing struct {
	mu     sync.Mutex
	frames [][]led.Led
	before func(led.Led) // called with LED 0 before a frame lands
}

func (r *recordingRing) Init() error              { return nil }
func (r *recordingRing) GetNumLEDs() (int, error) { return 12, nil }
func (r *recordingRing) SetLEDs(l ...led.Led) error {
	if r.before != nil {
		r.before(l[0])
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.frames = append(r.frames, append([]led.Led(nil), l...))
	return nil
}
func (r *recordingRing) last() led.Led {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.frames[len(r.frames)-1][0]
}

func testServer(ring *recordingRing) *Server {
	s := &Server{ledController: ring}
	s.volume = newVolumeController(s.gatedLED)
	s.mute = newMuteController(s.gatedLED, nil)
	s.volume.isMuted = s.mute.IsMuted
	s.volume.showMute = s.mute.showMuteLEDs
	return s
}

func frame(r, g, b uint8) []led.Led {
	l := make([]led.Led, 12)
	for i := range l {
		l[i] = led.Led{ID: i, R: r, G: g, B: b}
	}
	return l
}

// The link pulse repaints every 50ms, so a flash that did not hold the ring
// would last one frame.
func TestFlashHoldsTheRingThenHandsItBack(t *testing.T) {
	ring := &recordingRing{}
	s := testServer(ring)
	s.SetLinkDown(true)

	s.Flash(200, 200, 200, 40*time.Millisecond)
	s.SetLEDs(frame(60, 10, 0), nil) // a pulse frame during the flash
	if got := ring.last(); got.R != 200 || got.G != 200 {
		t.Fatalf("pulse painted over the flash: %+v", got)
	}

	time.Sleep(80 * time.Millisecond)
	if got := ring.last(); got.R != 60 || got.G != 10 {
		t.Fatalf("ring not handed back to the latest frame: %+v", got)
	}
	s.SetLEDs(frame(70, 12, 0), nil)
	if got := ring.last(); got.R != 70 {
		t.Fatalf("paints still held after the flash: %+v", got)
	}
}

func TestFlashOnAMutedConnectedDeviceReturnsToRed(t *testing.T) {
	ring := &recordingRing{}
	s := testServer(ring)
	s.mute.muted = true

	s.Flash(200, 200, 200, 20*time.Millisecond)
	time.Sleep(60 * time.Millisecond)
	if got := ring.last(); got.R != 180 || got.G != 0 {
		t.Fatalf("muted device did not return to the red ring: %+v", got)
	}
}

// A meter with Source "music" follows the music plane's level, not the
// voice's: the ring while music plays.
func TestAMusicMeterFollowsTheMusicNotTheVoice(t *testing.T) {
	ring := &recordingRing{}
	s := testServer(ring)
	var music atomic.Uint64
	s.SetMusicLevel(func() float64 { return math.Float64frombits(music.Load()) })
	s.SetAudioLevel(1) // a loud reply on the voice plane: not what it follows
	zero := 0.0
	s.StartAnim(AnimSpec{Pattern: "meter", Source: "music", Colors: [][3]uint8{{200, 200, 200}}, Floor: &zero})
	time.Sleep(200 * time.Millisecond)
	if got := ring.last(); got.R > 5 {
		t.Fatalf("silent music, yet the ring is lit by the voice: %+v", got)
	}
	music.Store(math.Float64bits(0.5))
	time.Sleep(300 * time.Millisecond)
	if got := ring.last(); got.R < 100 {
		t.Fatalf("loud music, yet the ring is dim: %+v", got)
	}
	s.StartAnim(AnimSpec{Pattern: "off"})
}
