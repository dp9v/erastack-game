package server

import (
	"net"
	"net/http"
	"net/netip"
	"strings"
	"sync"
	"time"

	"github.com/dp9v/erastack-game/internal/limits"
	"golang.org/x/time/rate"
)

type key struct {
	action limits.Action
	ip     string
}

// limiter allows each address a number of actions per hour, all of which may be
// used at once.
type limiter struct {
	mu      sync.Mutex
	rates   map[limits.Action]int
	buckets map[key]*rate.Limiter
}

func newLimiter(rates map[limits.Action]int) *limiter {
	return &limiter{rates: rates, buckets: map[key]*rate.Limiter{}}
}

func (l *limiter) bucket(a limits.Action, ip string) *rate.Limiter {
	l.mu.Lock()
	defer l.mu.Unlock()
	k := key{a, ip}
	b := l.buckets[k]
	if b == nil {
		n := l.rates[a]
		b = rate.NewLimiter(rate.Every(time.Hour/time.Duration(n)), n)
		l.buckets[k] = b
	}
	return b
}

func (l *limiter) use(a limits.Action, ip string) error {
	if !l.bucket(a, ip).Allow() {
		return errTooMany
	}
	return nil
}

// spent reports whether nothing is left, without using anything.
func (l *limiter) spent(a limits.Action, ip string) bool { return l.bucket(a, ip).Tokens() < 1 }

// sweep forgets addresses that are back at their full allowance.
func (l *limiter) sweep(now time.Time) {
	l.mu.Lock()
	defer l.mu.Unlock()
	for k, b := range l.buckets {
		if b.TokensAt(now) >= float64(b.Burst()) {
			delete(l.buckets, k)
		}
	}
}

// ip identifies the visitor. Only the last forwarded address counts, because it
// is the one the reverse proxy added. IPv6 visitors usually own a whole /64.
func (s *Server) ip(r *http.Request) string {
	host, _, _ := net.SplitHostPort(r.RemoteAddr)
	if s.cfg.TrustProxy {
		all := strings.Split(strings.Join(r.Header.Values("X-Forwarded-For"), ","), ",")
		if last := strings.TrimSpace(all[len(all)-1]); last != "" {
			host = last
		}
	}
	addr, err := netip.ParseAddr(host)
	if err != nil {
		return host
	}
	addr = addr.Unmap()
	if addr.Is6() {
		p, _ := addr.WithZone("").Prefix(64)
		return p.String()
	}
	return addr.String()
}
