package proxy

import (
	"context"
	"errors"
	"fmt"
	"net/netip"
	"time"
)

// dialRaceStagger is how long one address dials alone before the next one
// of the same name starts, as in a browser's Happy Eyeballs: the first
// address, which is the resolver's best answer, has that head start, and a
// slow one costs little next to a dead address that a serial dial would
// wait out to the end of its own share of the time.
const dialRaceStagger = 250 * time.Millisecond

// dialRace dials addrs in parallel, the i-th starting i×dialRaceStagger
// after the first as in Happy Eyeballs, and keeps the first success. The
// addresses belong to one name, so any of them that completes the handshake
// serves as well as another, and the winner is simply the one that answered
// first. The dials still running when a winner is chosen are cancelled, and
// a success that arrives after one loses the race is closed with closeLost.
//
// The dials' contexts end with the race, but a won connection lives on: a
// dial's context bounds its handshake (quic.Dial), not the connection it
// returns, as the serial dial's per-attempt contexts did too.
//
// When none succeeds, it returns the last dial's error, wrapped with its
// address, as a serial loop returns the last one it tried; the parent
// context's error when that is what stopped them.
func dialRace[T any](
	ctx context.Context,
	addrs []netip.Addr,
	dial func(context.Context, netip.Addr) (T, error),
	closeLost func(T),
) (T, error) {
	var zero T
	if len(addrs) == 0 {
		return zero, errors.New("no addresses to dial")
	}
	raceCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	type result struct {
		addr netip.Addr
		val  T
		err  error
	}
	done := make(chan result, len(addrs))
	for i, addr := range addrs {
		go func(i int, addr netip.Addr) {
			if i > 0 {
				// Each dial's head start over the next one
				// (RFC 8305's connection-attempt delay): the
				// race ends first if a winner is chosen.
				timer := time.NewTimer(time.Duration(i) * dialRaceStagger)
				select {
				case <-timer.C:
				case <-raceCtx.Done():
					timer.Stop()
				}
			}
			if raceCtx.Err() != nil {
				done <- result{addr, zero, raceCtx.Err()}
				return
			}
			val, err := dial(raceCtx, addr)
			done <- result{addr, val, err}
		}(i, addr)
	}
	var (
		lastErr error
		winner  T
		won     bool
	)
	for range addrs {
		r := <-done
		if r.err != nil {
			if ctx.Err() != nil {
				lastErr = ctx.Err()
			} else {
				lastErr = fmt.Errorf("dial %s: %w", r.addr, r.err)
			}
			continue
		}
		if !won {
			winner, won = r.val, true
			cancel() // The others race for nothing now.
		} else {
			closeLost(r.val) // A success that came too late.
		}
	}
	if won {
		return winner, nil
	}
	if lastErr == nil {
		lastErr = ctx.Err()
	}
	if lastErr == nil {
		lastErr = errors.New("no dial succeeded")
	}
	return zero, lastErr
}
