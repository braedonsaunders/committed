package github

// The governor paces requests the way TCP paces packets. What GitHub reacts to
// is how much we ask of it at once: past some concurrency its responses slow,
// and then it throttles. So the governor holds a concurrency limit that grows by
// about one per round of successful requests and halves when GitHub throttles.
// One cut per burst: requests already in flight when it pushed back don't cut
// again. Timeouts don't cut: they come from heavy requests, which the daemon
// avoids by batching on expected cost.
//
// GitHub also caps the compute time a token may use: about 60 seconds of
// GraphQL work per minute of real time
// (https://docs.github.com/en/graphql/overview/rate-limits-and-query-limits-for-the-graphql-api#secondary-rate-limits),
// and response time is the closest measure of that we have. So requests also
// spend from a bucket of response-seconds that refills at a steady rate. Each
// request reserves the recent average when it starts and settles the real cost
// when it ends, which keeps a burst of slow requests from overdrawing it.
// Response time overstates CPU time, so the refill rate is probed the same way
// as concurrency: it creeps up while GitHub is happy and is cut when it throttles.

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

	credit  float64   // response-seconds we may still spend
	rate    float64   // credit regained per second
	burst   float64   // most credit we hold
	avg     float64   // moving average of response time, the reservation
	filled  time.Time // when credit was last topped up
	ceiling float64   // learned: a little under the rate GitHub last throttled at
}

const (
	computeRate  = 1.5 // start at 90s of GitHub's time per minute: response time runs well above CPU time, and that much has been seen not to throttle
	computeMax   = 4
	computeBurst = 15
)

func NewGovernor(start float64, maxInflight int) *Governor {
	return &Governor{limit: max(1, start), maxInflight: maxInflight,
		credit: computeBurst, rate: computeRate, burst: computeBurst, avg: 1, filled: time.Now(), ceiling: computeMax}
}

func (g *Governor) refill(now time.Time) {
	g.credit = min(g.burst, g.credit+now.Sub(g.filled).Seconds()*g.rate)
	g.filled = now
}

// Acquire waits for a free slot; call the returned func with how the request went.
func (g *Governor) Acquire() func(limited, failed bool) {
	if g == nil {
		return func(bool, bool) {}
	}
	for {
		net.Wait() // GitHub asked everyone to pause
		g.mu.Lock()
		g.refill(time.Now())
		if g.inflight < int(g.limit) && g.inflight < g.maxInflight && g.credit >= g.avg {
			g.inflight++
			reserved := g.avg
			g.credit -= reserved
			g.mu.Unlock()
			start := time.Now()
			return func(limited, failed bool) { g.done(start, reserved, limited, failed) }
		}
		g.mu.Unlock()
		time.Sleep(100 * time.Millisecond)
	}
}

func (g *Governor) done(start time.Time, reserved float64, limited, failed bool) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.inflight--
	dur := time.Since(start).Seconds()
	g.samples = append(g.samples, sample{time.Now(), dur})
	g.refill(time.Now())
	g.credit += reserved - dur // may go negative: then nothing starts until it's paid back
	g.avg = 0.8*g.avg + 0.2*dur
	cut := func(f float64) {
		if time.Since(g.cutAt) > 20*time.Second {
			g.limit = max(1, g.limit*f)
			g.cutAt = time.Now()
		}
	}
	switch {
	case limited:
		g.limited++
		if time.Since(g.cutAt) > 20*time.Second {
			// GitHub averages over minutes, so each throttle costs a long pause: remember
			// where it happened and settle below it rather than probing back up to it
			g.ceiling = max(1, g.rate*0.85)
			g.rate = max(0.5, g.rate*0.7)
			g.credit = min(g.credit, 0)
		}
		cut(0.5)
	case failed: // a timeout means that request was too heavy, not that GitHub is overloaded
		g.failed++
	default:
		g.limit = min(float64(g.maxInflight), g.limit+1/g.limit)
		g.rate = min(g.ceiling, g.rate+0.005*dur)         // per second used, so batching doesn't slow the probe
		g.ceiling = min(computeMax, g.ceiling+0.0002*dur) // and the ceiling creeps back up, slowly
	}
}

// Rate is how many seconds of GitHub's time per second the governor currently allows.
func (g *Governor) Rate() float64 {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.rate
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
