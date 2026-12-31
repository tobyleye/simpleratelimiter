package simpleratelimiter

import (
	"fmt"
	"log"
	"math"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"sync"
	"time"
)

type RateLimiter struct {
	redirectServerUrl string
	proxy             *httputil.ReverseProxy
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

	now := time.Now()
	elapsedSeconds := now.Sub(l.last).Seconds()
	newTokens := l.tokens + (elapsedSeconds * l.rate)
	newTokens = math.Min(newTokens, l.burst)
	l.tokens = newTokens

	l.last = now

	if l.tokens >= 1 {
		l.tokens = l.tokens - 1
		return true
	}

	return false
}

func NewLimiter(rate, burst float64) *Limiter {
	return &Limiter{
		mu:     sync.Mutex{},
		last:   time.Now(),
		tokens: burst,
		burst:  burst,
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
		limiter = NewLimiter(5, 10)
		limiters[host] = limiter
	}

	limitersMu.Unlock()

	if limiter.Allow() {
		rl.proxy.ServeHTTP(w, r)
	} else {
		w.Header().Add("Retry-After", "1")
		w.WriteHeader(http.StatusTooManyRequests)
		fmt.Fprintf(w, "sorry, rate limit exceeded.")
	}
}

func Start(redirectServerUrl string, port string) {

	u, err := url.Parse(redirectServerUrl)
	if err != nil {
		log.Fatal(err)
	}

	proxy := httputil.NewSingleHostReverseProxy(u)

	rl := RateLimiter{
		redirectServerUrl: redirectServerUrl,
		proxy:             proxy,
	}
	if port == "" {
		port = "8989"
	}

	err = http.ListenAndServe(
		fmt.Sprintf(":%s", port),
		rl)

	if err != nil {
		log.Fatal(err)
	}
}
