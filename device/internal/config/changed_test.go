package config

import (
	"reflect"
	"strings"
	"testing"
)

func TestChangedKeys(t *testing.T) {
	gain := func(v int) *int { return &v }
	on, off := true, false
	pw := "1000:aa:bb"
	duck := -18.0

	before := ConfigMessage{DuckDb: &duck, MicGainDb: gain(8), AecEnabled: &on}
	after := ConfigMessage{DuckDb: &duck, MicGainDb: gain(11), AecEnabled: &off,
		WakeMic: gain(2), ConsolePassword: &pw}

	got := ChangedKeys(before, after)
	want := []string{"aecEnabled=false", "consolePassword=<redacted>", "micGainDb=11", "wakeMic=2"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	// A setting that did not change is not reported: the old line printed a
	// fixed pair every time, which read as "only two keys applied".
	for _, k := range got {
		if strings.HasPrefix(k, "duckDb") {
			t.Fatalf("unchanged setting reported: %v", got)
		}
	}
	// A value going to zero drops out under omitempty; it must still show.
	if got := ChangedKeys(ConfigMessage{WakeMic: gain(3)}, ConfigMessage{}); !reflect.DeepEqual(got, []string{"wakeMic=<unset>"}) {
		t.Fatalf("zeroing: %v", got)
	}
	if s := ChangeSummary(after, after); s != "no changes" {
		t.Fatalf("identical: %q", s)
	}
	if s := ChangeSummary(before, after); !strings.HasPrefix(s, "4 changed: aecEnabled=false ") {
		t.Fatalf("summary: %q", s)
	}
}

// What the device actually logs goes through Snapshot, so check the diff end
// to end on a live Device: Apply a push and report what moved.
func TestChangedKeysThroughApply(t *testing.T) {
	d := &Device{}
	duck := -18.0
	d.Apply(ConfigMessage{DuckDb: &duck})
	before := d.Snapshot()
	g := 14
	d.Apply(ConfigMessage{DuckDb: &duck, MicGainDb: &g})
	got := ChangedKeys(before, d.Snapshot())
	if !reflect.DeepEqual(got, []string{"micGainDb=14"}) {
		t.Fatalf("got %v", got)
	}
}
