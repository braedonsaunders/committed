package net

import (
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"
)

// The second of two requests waits for what the first response's headers ask.
func TestWaitsForRateLimit(t *testing.T) {
	defer func() { sleep, resumeAt, secondaryHits = time.Sleep, time.Time{}, 0 }()
	reset := strconv.FormatInt(time.Now().Add(20*time.Minute).Unix(), 10)
	soon := strconv.FormatInt(time.Now().Add(2*time.Minute).Unix(), 10)
	for _, test := range []struct {
		status int
		header map[string]string
		wait   time.Duration
	}{
		{200, map[string]string{"X-RateLimit-Remaining": "1", "X-RateLimit-Reset": reset}, 0},
		{200, map[string]string{"X-RateLimit-Remaining": "0", "X-RateLimit-Reset": reset}, 5 * time.Minute}, // capped: then it checks again
		{200, map[string]string{"X-RateLimit-Remaining": "0", "X-RateLimit-Reset": soon}, 2 * time.Minute},
		{403, map[string]string{"Retry-After": "120"}, 2 * time.Minute},
		{403, map[string]string{"X-RateLimit-Remaining": "500"}, time.Minute},
	} {
		var waited time.Duration
		sleep, resumeAt, secondaryHits = func(d time.Duration) { waited = d }, time.Time{}, 0
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			for name, value := range test.header {
				w.Header().Set(name, value)
			}
			w.WriteHeader(test.status)
		}))
		request := MakeRequester(server.Client())
		for i := 0; i < 2; i++ {
			req, _ := http.NewRequest("GET", server.URL, nil)
			request(req)
		}
		server.Close()
		if waited.Round(time.Minute) != test.wait {
			t.Errorf("%v: waited %v, want %v", test.header, waited, test.wait)
		}
	}
}

// Repeated secondary rate limits back off exponentially, up to ten minutes.
func TestSecondaryLimitBacksOff(t *testing.T) {
	defer func() { sleep, resumeAt, secondaryHits, lastHit = time.Sleep, time.Time{}, 0, time.Time{} }()
	var waits []time.Duration
	sleep, resumeAt, secondaryHits, lastHit = func(d time.Duration) { waits = append(waits, d.Round(time.Minute)) }, time.Time{}, 0, time.Time{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(403) }))
	defer server.Close()
	request := MakeRequester(server.Client())
	for i := 0; i < 7; i++ {
		req, _ := http.NewRequest("GET", server.URL, nil)
		request(req)
		resumeAt = time.Now().Add(time.Until(resumeAt)) // keep the pause relative to now, as no real time passes
		lastHit = lastHit.Add(-time.Minute)             // each strike comes after the last pause
	}
	want := []time.Duration{time.Minute, 2 * time.Minute, 4 * time.Minute, 8 * time.Minute, 10 * time.Minute, 10 * time.Minute}
	for i, w := range want {
		if i >= len(waits) || waits[i] != w {
			t.Fatalf("waits %v, want %v", waits, want)
		}
	}
}

// Requests already in flight when GitHub pushes back are one strike, not several.
func TestConcurrentLimitsCountOnce(t *testing.T) {
	defer func() { sleep, resumeAt, secondaryHits, lastHit = time.Sleep, time.Time{}, 0, time.Time{} }()
	sleep, resumeAt, secondaryHits, lastHit = func(time.Duration) {}, time.Time{}, 0, time.Time{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(403) }))
	defer server.Close()
	request := MakeRequester(server.Client())
	for i := 0; i < 6; i++ {
		resumeAt = time.Time{}
		req, _ := http.NewRequest("GET", server.URL, nil)
		request(req)
	}
	if secondaryHits != 1 || time.Until(resumeAt).Round(time.Minute) != time.Minute {
		t.Fatalf("hits %d, pause %v", secondaryHits, time.Until(resumeAt))
	}
}

// A timeout's 502 is an error, not a body to parse.
func TestServerErrorIsAnError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(502) }))
	defer server.Close()
	req, _ := http.NewRequest("GET", server.URL, nil)
	if _, err := MakeRequester(server.Client())(req); err == nil {
		t.Error("a 502 was returned as a body")
	}
}
