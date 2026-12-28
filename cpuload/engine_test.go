package cpuload

import (
	"sync/atomic"
	"testing"
	"time"
)

// manualClock only moves when the test moves it.
type manualClock struct{ now *uint64 }

func (m manualClock) clock() uint64    { return *m.now }
func (m manualClock) disable() uintptr { return 0 }
func (m manualClock) restore(uintptr)  {}

// countingClock moves by one tick with each read, on all goroutines.
type countingClock struct{ now *atomic.Uint64 }

func (c countingClock) clock() uint64    { return c.now.Add(1) }
func (c countingClock) disable() uintptr { return 0 }
func (c countingClock) restore(uintptr)  {}

func read[H hardware](h H, c *coreState) [numStates]uint64 {
	var t Times
	readTimes(h, c, &t, 1)
	got := [numStates]uint64{uint64(t.Sched), uint64(t.Idle), uint64(t.Spin), uint64(t.GC), uint64(t.ISR)}
	for i, d := range t.User {
		got[stateUser+i] = uint64(d)
	}
	return got
}

// times converts ticks of 25 ns.
func times(ticks *[numStates]uint64) (t Times) {
	var now uint64
	readTimes(manualClock{&now}, &coreState{ticks: *ticks}, &t, 25)
	return t
}

func sum(ticks [numStates]uint64) (total uint64) {
	for _, n := range ticks {
		total += n
	}
	return total
}

func TestSwitchNested(t *testing.T) {
	var now uint64
	h := manualClock{&now}
	var c coreState

	now = 5 // Startup.
	switchTo(h, &c, stateUser+3)
	now += 10
	outer := switchTo(h, &c, stateISR)
	now += 20
	inner := switchTo(h, &c, stateISR) // Nested interrupt.
	now += 30
	switchTo(h, &c, inner)
	now += 40
	switchTo(h, &c, outer)
	now += 50
	gc := switchTo(h, &c, stateGC)
	now += 60
	switchTo(h, &c, gc)

	if outer != stateUser+3 || inner != stateISR || gc != stateUser+3 {
		t.Errorf("previous states = %d, %d, %d", outer, inner, gc)
	}
	want := [numStates]uint64{stateSched: 5, stateISR: 90, stateGC: 60, stateUser + 3: 60}
	if c.ticks != want {
		t.Errorf("ticks = %v, want %v", c.ticks, want)
	}
}

func TestReadInFlight(t *testing.T) {
	var now uint64
	h := manualClock{&now}
	var c coreState

	now = 7
	switchTo(h, &c, stateIdle)
	now = 100
	before := c.ticks
	want := [numStates]uint64{stateSched: 7, stateIdle: 93}
	for range 2 {
		if got := read(h, &c); got != want {
			t.Errorf("ticks = %v, want %v", got, want)
		}
	}
	if c.ticks != before {
		t.Error("reading changed the record")
	}
}

func TestSumIsWallTime(t *testing.T) {
	var now uint64
	h := manualClock{&now}
	var c coreState
	for i := uint64(0); i < 10_000; i++ {
		now += i % 17
		switchTo(h, &c, uint8(i*7%numStates))
		now += i % 5
		if got := sum(read(h, &c)); got != now {
			t.Fatalf("step %d: sum = %d, want %d", i, got, now)
		}
	}
}

// TestReadConcurrent checks that no counter goes backwards for a reader on
// another core. The race detector must be off, because a reader may copy a
// record while it changes, and then discards it.
func TestReadConcurrent(t *testing.T) {
	var now atomic.Uint64
	h := countingClock{&now}
	var c coreState
	var stop atomic.Bool
	done := make(chan struct{})
	go func() {
		defer close(done)
		for i := 0; !stop.Load(); i++ {
			switchTo(h, &c, uint8(i%numStates))
			for range i % 50 {
				h.clock()
			}
		}
	}()

	prev := read(h, &c)
	for range 1_000_000 {
		lo := now.Load()
		got := read(h, &c)
		hi := now.Load()
		for s := range got {
			if got[s] < prev[s] {
				t.Errorf("state %d went from %d to %d", s, prev[s], got[s])
			}
		}
		if total := sum(got); total < lo || total > hi {
			t.Errorf("sum = %d, want %d to %d", total, lo, hi)
		}
		if t.Failed() {
			break
		}
		prev = got
	}
	stop.Store(true)
	<-done
}

func TestTimes(t *testing.T) {
	var ticks [numStates]uint64
	for i := range ticks {
		ticks[i] = uint64(i + 1)
	}
	a := times(&ticks)
	want := Times{Sched: 25, Idle: 50, Spin: 75, GC: 100, ISR: 125,
		User: [MaxWorkloads]time.Duration{150, 175, 200, 225, 250, 275, 300, 325}}
	if a != want {
		t.Errorf("times = %v, want %v", a, want)
	}
	if got := a.Total(); got != 25*91 {
		t.Errorf("total = %d", got)
	}
	for i := range ticks {
		ticks[i] *= 3
	}
	doubled := a
	for _, d := range []*time.Duration{&doubled.Sched, &doubled.Idle, &doubled.Spin, &doubled.GC, &doubled.ISR} {
		*d *= 2
	}
	for i := range doubled.User {
		doubled.User[i] *= 2
	}
	if got := times(&ticks).Sub(a); got != doubled {
		t.Errorf("difference = %v, want %v", got, doubled)
	}
}

func TestLoad(t *testing.T) {
	for _, tc := range []struct {
		times Times
		want  float32
	}{
		{Times{}, 0},
		{Times{Idle: time.Second}, 0},
		{Times{ISR: time.Second}, 1},
		{Times{Idle: 3 * time.Hour, Sched: 30 * time.Minute, User: [MaxWorkloads]time.Duration{7: 30 * time.Minute}}, 0.25},
	} {
		if got := tc.times.Load(); got != tc.want {
			t.Errorf("load of %v = %v, want %v", tc.times, got, tc.want)
		}
	}
}

func TestDisabled(t *testing.T) {
	if Enabled {
		t.Skip("the build measures CPU load")
	}
	s := Snapshot{{Idle: 1}}
	Read(&s)
	if s != (Snapshot{}) {
		t.Errorf("snapshot = %v, want zeros", s)
	}
	if old := SetWorkload(3); old != 0 {
		t.Errorf("old workload = %d, want 0", old)
	}
}
