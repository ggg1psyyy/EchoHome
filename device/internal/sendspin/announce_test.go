package sendspin

import (
	"net"
	"net/http"
	"path/filepath"
	"slices"
	"strconv"
	"testing"
)

// emOS from 2027.1.0 starts the firmware after two minutes without a network.
// The player must come up all the same: registering its record itself failed
// there, and it stayed off until the next config push.
func TestThePlayerStartsBeforeItsRecordCanBeAnnounced(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := ln.Addr().(*net.TCPAddr).Port
	ln.Close()

	var got []string
	withdrawn := 0
	c, err := New(Config{
		StorePath: filepath.Join(t.TempDir(), "sendspin.json"),
		Name:      "Kitchen", Instance: "echohome-X", Port: port,
		Announce: func(instance, service string, p int, txt []string) func() {
			got = append([]string{instance, service, strconv.Itoa(p)}, txt...)
			return func() { withdrawn++ } // no network yet: nothing announced
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := c.Start(); err != nil {
		t.Fatalf("not started: %v", err)
	}
	want := []string{"echohome-X", "_sendspin._tcp", strconv.Itoa(port), "path=/sendspin", "name=Kitchen"}
	if !slices.Equal(got, want) {
		t.Errorf("announced %q, want %q", got, want)
	}
	r, err := http.Get("http://127.0.0.1:" + strconv.Itoa(port) + Path)
	if err != nil {
		t.Fatalf("not listening: %v", err)
	}
	r.Body.Close()
	if withdrawn != 0 {
		t.Fatal("withdrawn while it runs")
	}
	c.Stop("shutdown")
	if withdrawn != 1 {
		t.Fatalf("withdrawn %d times at Stop, want once", withdrawn)
	}
}
