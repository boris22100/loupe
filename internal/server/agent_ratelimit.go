package server

import (
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

type limiteurAgent struct {
	mu           sync.Mutex
	maxEchecs    int
	dureeBlocage time.Duration
	entrees      map[string]*tentativeIP
}

func nouveauLimiteurAgent(maxEchecs int, dureeBlocage time.Duration) *limiteurAgent {
	return &limiteurAgent{
		maxEchecs:    maxEchecs,
		dureeBlocage: dureeBlocage,
		entrees:      make(map[string]*tentativeIP),
	}
}

func (l *limiteurAgent) estBloquee(ip string, now time.Time) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	t, ok := l.entrees[ip]
	if !ok {
		return false
	}
	if !t.bloqueJusq.IsZero() {
		if now.Before(t.bloqueJusq) {
			return true
		}
		delete(l.entrees, ip)
	}
	return false
}

func (l *limiteurAgent) enregistrerEchec(ip string, now time.Time) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if len(l.entrees) >= maxEntreesAuth {
		for k, v := range l.entrees {
			if !v.bloqueJusq.IsZero() && now.After(v.bloqueJusq) {
				delete(l.entrees, k)
			}
		}
		if len(l.entrees) >= maxEntreesAuth {
			return
		}
	}
	t, ok := l.entrees[ip]
	if !ok {
		t = &tentativeIP{}
		l.entrees[ip] = t
	}
	t.echecs++
	if t.echecs >= l.maxEchecs {
		t.bloqueJusq = now.Add(l.dureeBlocage)
	}
}

func (l *limiteurAgent) reinitialiser(ip string) {
	l.mu.Lock()
	delete(l.entrees, ip)
	l.mu.Unlock()
}

func ipDepuisRequete(r *http.Request) string {
	host, _, err := net.SplitHostPort(strings.TrimSpace(r.RemoteAddr))
	if err == nil && host != "" {
		return host
	}
	return strings.TrimSpace(r.RemoteAddr)
}
