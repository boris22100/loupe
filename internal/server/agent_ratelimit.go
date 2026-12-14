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

func extraireIPClient(r *http.Request) string {
	if trustProxyActif() {
		if xff := strings.TrimSpace(r.Header.Get("X-Forwarded-For")); xff != "" {
			parts := strings.Split(xff, ",")
			for i := len(parts) - 1; i >= 0; i-- {
				cand := strings.TrimSpace(parts[i])
				if cand != "" {
					if ip := net.ParseIP(cand); ip != nil {
						return ip.String()
					}
					return cand
				}
			}
		}
		if xri := strings.TrimSpace(r.Header.Get("X-Real-IP")); xri != "" {
			if ip := net.ParseIP(xri); ip != nil {
				return ip.String()
			}
			return xri
		}
	}
	host, _, err := net.SplitHostPort(strings.TrimSpace(r.RemoteAddr))
	if err == nil && host != "" {
		if ip := net.ParseIP(host); ip != nil {
			return ip.String()
		}
		return host
	}
	return strings.TrimSpace(r.RemoteAddr)
}

func (l *limiteurAgent) purgerExpiresLocked(now time.Time) {
	for k, v := range l.entrees {
		if !v.bloqueJusq.IsZero() && now.After(v.bloqueJusq) {
			delete(l.entrees, k)
		}
	}
}

func (l *limiteurAgent) estBloquee(cle string, now time.Time) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.purgerExpiresLocked(now)
	t, ok := l.entrees[cle]
	if !ok {
		return false
	}
	if !t.bloqueJusq.IsZero() && now.Before(t.bloqueJusq) {
		return true
	}
	return false
}

func (l *limiteurAgent) enregistrerEchec(cle string, now time.Time) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.purgerExpiresLocked(now)
	if len(l.entrees) >= maxEntreesAuth {
		// Ne jamais évincer une entrée actuellement bloquée ; libérer d'abord les non bloquées
		for k, v := range l.entrees {
			if v.bloqueJusq.IsZero() || !now.Before(v.bloqueJusq) {
				delete(l.entrees, k)
				if len(l.entrees) < maxEntreesAuth {
					break
				}
			}
		}
		if len(l.entrees) >= maxEntreesAuth {
			return
		}
	}
	t, ok := l.entrees[cle]
	if !ok {
		t = &tentativeIP{}
		l.entrees[cle] = t
	}
	t.echecs++
	if t.echecs >= l.maxEchecs {
		t.bloqueJusq = now.Add(l.dureeBlocage)
		t.echecs = 0
	}
}

func (l *limiteurAgent) reinitialiser(cle string) {
	l.mu.Lock()
	delete(l.entrees, cle)
	l.mu.Unlock()
}

func ipDepuisRequete(r *http.Request) string {
	return extraireIPClient(r)
}
