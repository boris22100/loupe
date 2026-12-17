package server

import (
	"log"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/boris22100/loupe/internal/storage"
)

const nomCookieSession = "loupe_session"

type sessionInfo struct {
	utilisateur string
	expire      time.Time
}

type tentativeIP struct {
	echecs     int
	bloqueJusq time.Time
}

type GestionnaireAuth struct {
	actif    bool
	userHash [32]byte
	passHash [32]byte
	userNom  string

	mu         sync.Mutex
	store      *storage.Store
	sessions   map[string]sessionInfo
	tentatives map[string]*tentativeIP
}

func NouvelAuthDepuisEnv() *GestionnaireAuth {
	return NouvelAuthDepuisEnvAvecStore(nil)
}

var motsDePasseInterdits = map[string]struct{}{
	"admin":                     {},
	"password":                  {},
	"changeme":                  {},
	"changer-ce-mot-de-passe":   {},
	"changer-ce-mot-de-passe-long": {},
	"votre-mot-de-passe":        {},
}

func validerMotDePasseAdmin(pass string) (string, bool) {
	p := strings.TrimSpace(pass)
	if p == "" {
		return "", false
	}
	if len(p) < 12 {
		log.Printf("AVERTISSEMENT : LOUPE_ADMIN_PASS trop court (< 12 caractères) — /admin désactivé")
		return "", false
	}
	if _, interdit := motsDePasseInterdits[strings.ToLower(p)]; interdit {
		log.Printf("AVERTISSEMENT : LOUPE_ADMIN_PASS utilise une valeur d'exemple interdite — /admin désactivé")
		return "", false
	}
	return p, true
}

func NouvelAuthDepuisEnvAvecStore(store *storage.Store) *GestionnaireAuth {
	user := strings.TrimSpace(os.Getenv("LOUPE_ADMIN_USER"))
	if user == "" {
		user = "admin"
	}
	pass, actif := validerMotDePasseAdmin(os.Getenv("LOUPE_ADMIN_PASS"))

	g := &GestionnaireAuth{
		actif:      actif,
		userHash:   sha256.Sum256([]byte(user)),
		passHash:   sha256.Sum256([]byte(pass)),
		userNom:    user,
		store:      store,
		sessions:   make(map[string]sessionInfo),
		tentatives: make(map[string]*tentativeIP),
	}
	return g
}

func hashTokenSession(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func (a *GestionnaireAuth) EstActif() bool {
	return a.actif
}


const maxEntreesAuth = 10000

func (a *GestionnaireAuth) purgerExpireesLocked(now time.Time) {
	for ip, t := range a.tentatives {
		if !t.bloqueJusq.IsZero() && now.After(t.bloqueJusq) {
			delete(a.tentatives, ip)
		}
	}
	if len(a.tentatives) > maxEntreesAuth {
		for ip, t := range a.tentatives {
			if t.bloqueJusq.IsZero() || !now.Before(t.bloqueJusq) {
				delete(a.tentatives, ip)
				if len(a.tentatives) <= maxEntreesAuth/2 {
					break
				}
			}
		}
	}
	for tok, s := range a.sessions {
		if now.After(s.expire) {
			delete(a.sessions, tok)
		}
	}
	if len(a.sessions) > maxEntreesAuth {
		for tok := range a.sessions {
			delete(a.sessions, tok)
			if len(a.sessions) <= maxEntreesAuth/2 {
				break
			}
		}
	}
}

func ipClient(r *http.Request) string {
	return extraireIPClient(r)
}

func estHTTPS(r *http.Request) bool {
	if r.TLS != nil {
		return true
	}
	return strings.EqualFold(strings.TrimSpace(r.Header.Get("X-Forwarded-Proto")), "https")
}

func (a *GestionnaireAuth) EstBloque(ip string) (bool, time.Duration) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.purgerExpireesLocked(time.Now())
	t, ok := a.tentatives[ip]
	if !ok {
		return false, 0
	}
	if time.Now().Before(t.bloqueJusq) {
		return true, time.Until(t.bloqueJusq)
	}
	return false, 0
}

func (a *GestionnaireAuth) VerifierIdentifiants(ip, utilisateur, motDePasse string) (string, time.Duration, bool) {
	if !a.actif {
		return "", 0, false
	}

	uHash := sha256.Sum256([]byte(strings.TrimSpace(utilisateur)))
	pHash := sha256.Sum256([]byte(motDePasse))
	uOK := subtle.ConstantTimeCompare(uHash[:], a.userHash[:]) == 1
	pOK := subtle.ConstantTimeCompare(pHash[:], a.passHash[:]) == 1

	a.mu.Lock()
	defer a.mu.Unlock()
	now := time.Now()
	a.purgerExpireesLocked(now)

	// Contrôle de blocage et comptage dans la MÊME section critique
	// (audit L6) : pas de fenêtre de course entre EstBloque et l'incrément.
	if t, ok := a.tentatives[ip]; ok && now.Before(t.bloqueJusq) {
		return "", time.Until(t.bloqueJusq), false
	}

	if !uOK || !pOK {
		t := a.tentatives[ip]
		if t == nil {
			t = &tentativeIP{}
			a.tentatives[ip] = t
		}
		t.echecs++
		if t.echecs >= 5 {
			t.bloqueJusq = time.Now().Add(5 * time.Minute)
			t.echecs = 0
		}
		return "", 0, false
	}

	delete(a.tentatives, ip)

	// Nettoyage léger des sessions expirées
	for k, s := range a.sessions {
		if now.After(s.expire) {
			delete(a.sessions, k)
		}
	}

	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", 0, false
	}
	token := hex.EncodeToString(buf)
	expire := now.Add(24 * time.Hour)
	if a.store != nil {
		_ = a.store.PurgerSessionsExpirees(now)
		if err := a.store.EnregistrerSession(hashTokenSession(token), a.userNom, expire); err != nil {
			return "", 0, false
		}
	} else {
		a.sessions[token] = sessionInfo{
			utilisateur: a.userNom,
			expire:      expire,
		}
	}
	return token, 0, true
}

func (a *GestionnaireAuth) PoserCookie(w http.ResponseWriter, r *http.Request, token string) {
	http.SetCookie(w, &http.Cookie{
		Name:     nomCookieSession,
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteStrictMode,
		Secure:   estHTTPS(r),
		MaxAge:   86400,
	})
}

func (a *GestionnaireAuth) EffacerCookie(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(nomCookieSession); err == nil && c.Value != "" {
		if a.store != nil {
			_ = a.store.SupprimerSession(hashTokenSession(c.Value))
		} else {
			a.mu.Lock()
			delete(a.sessions, c.Value)
			a.mu.Unlock()
		}
	}
	http.SetCookie(w, &http.Cookie{
		Name:     nomCookieSession,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteStrictMode,
		Secure:   estHTTPS(r),
		MaxAge:   -1,
	})
}

func (a *GestionnaireAuth) UtilisateurSession(r *http.Request) (string, bool) {
	if !a.actif {
		return "", false
	}
	c, err := r.Cookie(nomCookieSession)
	if err != nil || c.Value == "" {
		return "", false
	}
	if a.store != nil {
		user, ok, err := a.store.LireSession(hashTokenSession(c.Value), time.Now())
		if err != nil || !ok {
			return "", false
		}
		return user, true
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	a.purgerExpireesLocked(time.Now())
	s, ok := a.sessions[c.Value]
	if !ok {
		return "", false
	}
	if time.Now().After(s.expire) {
		delete(a.sessions, c.Value)
		return "", false
	}
	return s.utilisateur, true
}
