package proxy

import (
	"context"
	"errors"
	"fmt"
	"net/netip"
	"sync"
	"testing"
	"time"
)

func testAddr(v byte) netip.Addr { return netip.AddrFrom4([4]byte{192, 0, 2, v}) }

// mapLen counts a sync.Map, which has no method of its own.
func mapLen(m *sync.Map) int {
	n := 0
	m.Range(func(_, _ any) bool { n++; return true })
	return n
}

// A dial that counts its calls and succeeds after d, unless the context
// ends first. d must not overlap the race's end for the pick to be sure.
func slowDial(d time.Duration, calls *sync.Map) func(context.Context, netip.Addr) (string, error) {
	return func(ctx context.Context, ip netip.Addr) (string, error) {
		calls.Store(ip.String(), true)
		select {
		case <-time.After(d):
			return "conn:" + ip.String(), nil
		case <-ctx.Done():
			return "", ctx.Err()
		}
	}
}

// A dial that finishes its handshake after d whatever the context does
// next: it returns a connection, one the race may find has already lost.
// quic.Dial behaves so when the handshake completed just as the race ended.
func lateSuccessDial(d time.Duration, calls *sync.Map) func(context.Context, netip.Addr) (string, error) {
	return func(ctx context.Context, ip netip.Addr) (string, error) {
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
		calls.Store(ip.String(), true)
		time.Sleep(d)
		return "conn:" + ip.String(), nil
	}
}

func TestDialRaceFirstSuccessWins(t *testing.T) {
	var calls sync.Map
	start := time.Now()
	// The first address answers slowly, the second at once: the second
	// wins long before the first, which a serial dial would have waited
	// out first.
	winner, err := dialRace(
		context.Background(),
		[]netip.Addr{testAddr(1), testAddr(2)},
		func(ctx context.Context, ip netip.Addr) (string, error) {
			d := 3 * time.Second
			if ip == testAddr(2) {
				d = 0
			}
			return slowDial(d, &calls)(ctx, ip)
		},
		func(string) {},
	)
	if err != nil {
		t.Fatalf("dialRace: %v", err)
	}
	if want := "conn:" + testAddr(2).String(); winner != want {
		t.Errorf("winner %q, want %q", winner, want)
	}
	// The winner answered at the second dial's start, one stagger in.
	if elapsed := time.Since(start); elapsed > 2*dialRaceStagger {
		t.Errorf("the race took %v, longer than the stagger and a fast answer", elapsed)
	}
}

func TestDialRaceCancelsLosersAndSkipsUnstarted(t *testing.T) {
	var calls sync.Map
	var mu sync.Mutex
	closed := map[string]bool{}
	winner, err := dialRace(
		context.Background(),
		[]netip.Addr{testAddr(1), testAddr(2), testAddr(3)},
		func(ctx context.Context, ip netip.Addr) (string, error) {
			switch ip {
			case testAddr(1):
				// Answers after the second dial has started, but first.
				return slowDial(3*dialRaceStagger/2, &calls)(ctx, ip)
			case testAddr(2):
				// Started before the winner, finishes after it: a success
				// that has lost the race and is closed.
				return lateSuccessDial(2*dialRaceStagger, &calls)(ctx, ip)
			default:
				return slowDial(0, &calls)(ctx, ip)
			}
		},
		func(v string) {
			mu.Lock()
			closed[v] = true
			mu.Unlock()
		},
	)
	if err != nil {
		t.Fatalf("dialRace: %v", err)
	}
	if want := "conn:" + testAddr(1).String(); winner != want {
		t.Errorf("winner %q, want %q", winner, want)
	}
	// The third dial never started: the race was over in its head start.
	if mapLen(&calls) != 2 {
		t.Errorf("%d dials started, want 2", mapLen(&calls))
	}
	mu.Lock()
	defer mu.Unlock()
	if !closed["conn:"+testAddr(2).String()] {
		t.Errorf("the late success was not closed: %v", closed)
	}
	if closed[winner] {
		t.Errorf("the winner was closed")
	}
	if len(closed) != 1 {
		t.Errorf("closed %v, want just the late success", closed)
	}
}

func TestDialRaceStaggersStarts(t *testing.T) {
	var mu sync.Mutex
	starts := map[netip.Addr]time.Time{}
	addrs := []netip.Addr{testAddr(1), testAddr(2), testAddr(3)}
	_, err := dialRace(
		context.Background(),
		addrs,
		func(ctx context.Context, ip netip.Addr) (string, error) {
			mu.Lock()
			starts[ip] = time.Now()
			mu.Unlock()
			// None answers: every dial starts and runs out.
			select {
			case <-time.After(dialRaceStagger):
				return "", errors.New("unreachable")
			case <-ctx.Done():
				return "", ctx.Err()
			}
		},
		func(string) {},
	)
	if err == nil {
		t.Fatal("dialRace returned no error when every dial failed")
	}
	mu.Lock()
	defer mu.Unlock()
	for i, ip := range addrs {
		if _, ok := starts[ip]; !ok {
			t.Fatalf("dial %d never started", i+1)
		}
	}
	// Loose bounds: the starts are real timing, only their ordering and
	// rough spacing are the point.
	for i := 1; i < len(addrs); i++ {
		gap := starts[addrs[i]].Sub(starts[addrs[i-1]])
		if gap < dialRaceStagger/2 {
			t.Errorf("dial %d started %v after the one before, less than half the stagger", i+1, gap)
		}
		if gap > 2*dialRaceStagger {
			t.Errorf("dial %d started %v after the one before, more than twice the stagger", i+1, gap)
		}
	}
}

func TestDialRaceAllFailReturnsLastError(t *testing.T) {
	_, err := dialRace(
		context.Background(),
		[]netip.Addr{testAddr(1), testAddr(2)},
		func(context.Context, netip.Addr) (string, error) {
			return "", fmt.Errorf("unreachable")
		},
		func(string) {},
	)
	if err == nil {
		t.Fatal("dialRace returned no error when every dial failed")
	}
	want := "dial " + testAddr(2).String() + ": unreachable"
	if err.Error() != want {
		t.Errorf("error %q, want %q", err, want)
	}
}

func TestDialRaceNoAddresses(t *testing.T) {
	_, err := dialRace(
		context.Background(),
		nil,
		func(context.Context, netip.Addr) (string, error) { return "x", nil },
		func(string) {},
	)
	if err == nil || err.Error() != "no addresses to dial" {
		t.Errorf("error %v, want no addresses to dial", err)
	}
}

func TestDialRaceContextDone(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := dialRace(
		ctx,
		[]netip.Addr{testAddr(1), testAddr(2)},
		slowDial(time.Hour, &sync.Map{}),
		func(string) {},
	)
	if !errors.Is(err, context.Canceled) {
		t.Errorf("error %v, want context.Canceled", err)
	}
}

func TestDialRaceContextDeadlineWinsTheError(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	var calls sync.Map
	_, err := dialRace(
		ctx,
		[]netip.Addr{testAddr(1), testAddr(2)},
		slowDial(time.Hour, &calls),
		func(string) {},
	)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("error %v, want the parent context's deadline", err)
	}
	// The first dial started; the second was still in its head start
	// when the deadline hit, so it never began.
	if n := mapLen(&calls); n != 1 {
		t.Errorf("%d dials started, want 1", n)
	}
}

func TestDialRaceSingleAddress(t *testing.T) {
	winner, err := dialRace(
		context.Background(),
		[]netip.Addr{testAddr(7)},
		slowDial(0, &sync.Map{}),
		func(string) {},
	)
	if err != nil {
		t.Fatalf("dialRace: %v", err)
	}
	if want := "conn:" + testAddr(7).String(); winner != want {
		t.Errorf("winner %q, want %q", winner, want)
	}
}
