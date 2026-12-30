package simpleratelimiter

import (
	"fmt"
	"log"
	"net"
	"net/http"
	"sync"
	"time"
)

type RateLimiter struct {
	redirectServerUrl string
}

type Limiter struct {
	mu     sync.Mutex
	tokens float64
	burst  float64
	last   time.Time
	rate   float64
}

func (l *Limiter) Allow() bool {
	l.mu.Lock()
	defer l.mu.Unlock()

	secondsSinceLast := time.Since(l.last).Seconds()
	log.Println("seconds since last:", secondsSinceLast)
	log.Println("tokens:", l.tokens)

	if secondsSinceLast > l.rate {
		l.tokens = l.burst
		l.last = time.Now()
	}

	if l.tokens > 0 {
		l.tokens = l.tokens - 1
		return true
	}

	return false
}

func NewLimiter(rate, bursts float64) *Limiter {
	return &Limiter{
		mu:     sync.Mutex{},
		last:   time.Now(),
		tokens: bursts,
		burst:  bursts,
		rate:   rate,
	}
}

var limitersMu sync.Mutex
var limiters = map[string]*Limiter{}

func (rl RateLimiter) ServeHTTP(w http.ResponseWriter, r *http.Request) {

	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		w.WriteHeader(400)
		fmt.Fprintf(w, "couldn't read client address")
		return
	}

	limitersMu.Lock()

	limiter, found := limiters[host]

	if !found {
		limiters[host] = NewLimiter(5, 10)
	}

	limitersMu.Unlock()

	if limiter.Allow() {
		http.Redirect(w, r, rl.redirectServerUrl, 301)
	} else {
		w.WriteHeader(429)
		fmt.Fprintf(w, "sorry, rate limit exceeded.")
	}
}

func Start(redirectServerUrl string, port string) {
	rl := RateLimiter{
		redirectServerUrl: redirectServerUrl,
	}
	if port == "" {
		port = "8989"
	}

	err := http.ListenAndServe(
		fmt.Sprintf(":%s", port),
		rl)

	if err != nil {
		log.Fatal(err)
	}
}
