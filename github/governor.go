package github

// The governor paces requests the way TCP paces packets. What GitHub reacts to
// is how much we ask of it at once: past some concurrency its responses slow,
// and then it throttles. So the governor holds a concurrency limit that grows by
// about one per round of successful requests and halves when GitHub throttles.
// One cut per burst: requests already in flight when it pushed back don't cut
// again. Timeouts don't cut: they come from heavy requests, which the daemon
// avoids by batching on expected cost.

import (
	"sync"
	"time"

	"most-active-github-users-counter/net"
)

type sample struct {
	end time.Time
	dur float64
}

type Governor struct {
	mu          sync.Mutex
	limit       float64 // requests allowed in flight
	maxInflight int
	inflight    int
	samples     []sample // the last minute's response times, for status
	limited     int      // secondary rate limits seen
	failed      int      // timeouts and server errors seen
	cutAt       time.Time
}

func NewGovernor(start float64, maxInflight int) *Governor {
	return &Governor{limit: max(1, start), maxInflight: maxInflight}
}

// Acquire waits for a free slot; call the returned func with how the request went.
func (g *Governor) Acquire() func(limited, failed bool) {
	if g == nil {
		return func(bool, bool) {}
	}
	for {
		net.Wait() // GitHub asked everyone to pause
		g.mu.Lock()
		if g.inflight < int(g.limit) && g.inflight < g.maxInflight {
			g.inflight++
			g.mu.Unlock()
			start := time.Now()
			return func(limited, failed bool) { g.done(start, limited, failed) }
		}
		g.mu.Unlock()
		time.Sleep(100 * time.Millisecond)
	}
}

func (g *Governor) done(start time.Time, limited, failed bool) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.inflight--
	g.samples = append(g.samples, sample{time.Now(), time.Since(start).Seconds()})
	cut := func(f float64) {
		if time.Since(g.cutAt) > 20*time.Second {
			g.limit = max(1, g.limit*f)
			g.cutAt = time.Now()
		}
	}
	switch {
	case limited:
		g.limited++
		cut(0.5)
	case failed: // a timeout means that request was too heavy, not that GitHub is overloaded
		g.failed++
	default:
		g.limit = min(float64(g.maxInflight), g.limit+1/g.limit)
	}
}

// Status is the concurrency limit, the last minute's summed response time, requests in flight and pushback so far.
func (g *Governor) Status() (limit, used float64, inflight, limited, failed int) {
	g.mu.Lock()
	defer g.mu.Unlock()
	cut := time.Now().Add(-time.Minute)
	kept := g.samples[:0]
	for _, s := range g.samples {
		if s.end.After(cut) {
			kept = append(kept, s)
			used += s.dur
		}
	}
	g.samples = kept
	return g.limit, used, g.inflight, g.limited, g.failed
}
