package github

// The governor paces requests by GitHub's real limit. GitHub documents about 60
// seconds of GraphQL server time per minute, estimated by response time, but in
// practice tolerates more, so the governor keeps the summed response time of the
// last minute under a budget that it discovers: it grows while GitHub answers
// and shrinks by 30% each time GitHub pushes back with a secondary rate limit.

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
	budget      float64 // seconds of response time allowed per rolling minute
	floor, cap  float64
	maxInflight int
	inflight    int
	samples     []sample
	limited     int // secondary rate limits seen
	cutAt       time.Time
	failed      int // timeouts and server errors seen
}

func NewGovernor(budget float64, maxInflight int) *Governor {
	return &Governor{budget: budget, floor: 8, cap: 900, maxInflight: maxInflight}
}

func (g *Governor) prune(now time.Time) float64 {
	cut := now.Add(-time.Minute)
	kept, used := g.samples[:0], 0.0
	for _, s := range g.samples {
		if s.end.After(cut) {
			kept = append(kept, s)
			used += s.dur
		}
	}
	g.samples = kept
	return used
}

// avg is the typical response time, used to reserve room for requests in flight.
func (g *Governor) avg() float64 {
	if len(g.samples) == 0 {
		return 2
	}
	t := 0.0
	for _, s := range g.samples {
		t += s.dur
	}
	return t / float64(len(g.samples))
}

// Acquire waits for room in the budget; call the returned func with how the request went.
func (g *Governor) Acquire() func(limited, failed bool) {
	if g == nil {
		return func(bool, bool) {}
	}
	for {
		net.Wait() // GitHub asked everyone to pause: that time isn't server time
		g.mu.Lock()
		used := g.prune(time.Now()) + float64(g.inflight)*g.avg()
		if g.inflight < g.maxInflight && used+g.avg() <= g.budget {
			g.inflight++
			g.mu.Unlock()
			start := time.Now()
			return func(limited, failed bool) {
				g.mu.Lock()
				defer g.mu.Unlock()
				g.inflight--
				g.samples = append(g.samples, sample{time.Now(), time.Since(start).Seconds()})
				switch {
				case limited:
					g.limited++
					if time.Since(g.cutAt) > 30*time.Second { // one cut per pushback, however many were in flight
						g.budget = max(g.floor, g.budget*0.7)
						g.cutAt = time.Now()
					}
				case failed:
					g.failed++
				default:
					g.budget = min(g.cap, g.budget+0.5)
				}
			}
		}
		g.mu.Unlock()
		time.Sleep(150 * time.Millisecond)
	}
}

// Status is the current budget, what the last minute used, requests in flight and pushback so far.
func (g *Governor) Status() (budget, used float64, inflight, limited, failed int) {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.budget, g.prune(time.Now()), g.inflight, g.limited, g.failed
}
