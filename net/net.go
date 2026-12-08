package net

import "net/http"
import "fmt"
import "io/ioutil"
import "log"
import "strconv"
import "sync"
import "time"

type Requester func(req *http.Request) ([]byte, error)

type Wrapper func(Requester) Requester

func Compose(wrappers ...Wrapper) Wrapper {
	return func(r Requester) Requester {
		for _, wrapper := range wrappers {
			r = wrapper(r)
		}
		return r
	}
}

func TokenAuth(token string) Wrapper {
	return func(r Requester) Requester {
		return func(req *http.Request) ([]byte, error) {
			req.Header.Add("Authorization", fmt.Sprintf("bearer %s", token))
			return r(req)
		}
	}
}

var (
	secondaryHits int          // consecutive secondary rate limits; each one doubles the pause, up to 10 minutes
	lastHit       time.Time    // when the last one arrived
	resumeAt      time.Time    // when GitHub's rate limit allows the next request
	resumeLock    sync.Mutex   // guards resumeAt for concurrent requesters
	sleep         = time.Sleep // replaced in tests
)

func waitTime() time.Duration {
	resumeLock.Lock()
	defer resumeLock.Unlock()
	return time.Until(resumeAt)
}

// pauseUntil makes every requester wait until t, unless one already waits longer.
func pauseUntil(t time.Time) {
	resumeLock.Lock()
	defer resumeLock.Unlock()
	if t.After(resumeAt) {
		resumeAt = t
	}
}

// Wait sleeps until GitHub's rate limit allows the next request.
func Wait() {
	if wait := waitTime(); wait > 0 {
		sleep(wait)
	}
}

func MakeRequester(client *http.Client) Requester {
	return func(req *http.Request) ([]byte, error) {
		if wait := waitTime(); wait > 0 {
			log.Printf("Rate limit reached, waiting %v", wait.Round(time.Second))
			sleep(wait)
		}
		resp, err := client.Do(req)

		if err != nil {
			return []byte{}, err
		}
		defer resp.Body.Close()

		// wait for Retry-After seconds, for the reset once no points are left, or else a minute after a 403/429:
		// https://docs.github.com/en/rest/using-the-rest-api/best-practices-for-using-the-rest-api#handle-rate-limit-errors-appropriately
		secondary := resp.StatusCode == http.StatusForbidden || resp.StatusCode == http.StatusTooManyRequests
		if secondary {
			resumeLock.Lock()
			// requests already in flight when GitHub pushed back are the same strike, not new ones
			if time.Since(lastHit) > 30*time.Second {
				secondaryHits++
			}
			lastHit = time.Now()
			backoff := min(time.Minute<<min(max(secondaryHits, 1)-1, 4), 10*time.Minute)
			resumeLock.Unlock()
			pauseUntil(time.Now().Add(backoff))
		} else if resp.StatusCode < 400 {
			resumeLock.Lock()
			secondaryHits = 0
			resumeLock.Unlock()
		}
		if seconds, err := strconv.Atoi(resp.Header.Get("Retry-After")); err == nil {
			pauseUntil(time.Now().Add(time.Duration(seconds) * time.Second))
		} else if resp.Header.Get("X-RateLimit-Remaining") == "0" {
			// GraphQL refuses with a 200 until the reset:
			// https://docs.github.com/en/graphql/overview/rate-limits-and-query-limits-for-the-graphql-api#exceeding-the-rate-limit
			// at most five minutes at a time: around the hourly reset GitHub can report a stale reset time
			reset, _ := strconv.Atoi(resp.Header.Get("X-RateLimit-Reset"))
			pauseUntil(minTime(time.Unix(int64(reset), 0), time.Now().Add(5*time.Minute)))
		}
		// secondary rate limits without Retry-After back off exponentially (above):
		// https://docs.github.com/en/graphql/overview/rate-limits-and-query-limits-for-the-graphql-api#secondary-rate-limits
		if resp.StatusCode >= 500 { // a timeout is a 502 with an HTML page, so don't hand that on as the body
			return []byte{}, fmt.Errorf("%s from %s", resp.Status, req.URL)
		}

		bodyText, err := ioutil.ReadAll(resp.Body)
		if err != nil {
			return []byte{}, err
		}

		return bodyText, nil
	}
}

func minTime(a, b time.Time) time.Time {
	if a.Before(b) {
		return a
	}
	return b
}
