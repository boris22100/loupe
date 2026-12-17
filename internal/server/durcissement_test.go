package server

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/boris22100/loupe/internal/agent"
	"github.com/boris22100/loupe/internal/config"
	"github.com/boris22100/loupe/internal/engine"
	"github.com/boris22100/loupe/internal/storage"
)

// connecterAdminTest effectue un login valide et renvoie le cookie de session.
func connecterAdminTest(t *testing.T, h http.Handler) *http.Cookie {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "https://loupe.example.org/api/auth/login",
		strings.NewReader(`{"utilisateur":"admin","mot_de_passe":"MotDePasseRobuste!2026"}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Sec-Fetch-Site", "same-origin")
	req.Header.Set("Origin", "https://loupe.example.org")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("login admin attendu 200, reçu %d (%s)", rec.Code, rec.Body.String())
	}
	cookies := rec.Result().Cookies()
	if len(cookies) == 0 {
		t.Fatal("aucun cookie de session après login")
	}
	return cookies[0]
}

// TestCSRFBarrieresLogin vérifie les trois barrières CSRF (audit L1) sur la
// mutation authentifiée par cookie la plus sensible : /api/auth/login.
func TestCSRFBarrieresLogin(t *testing.T) {
	h, _ := creerServeurTest(t)

	creds := `{"utilisateur":"admin","mot_de_passe":"MotDePasseRobuste!2026"}`

	// 1. Sec-Fetch-Site: cross-site -> 403 (même avec identifiants valides)
	req := httptest.NewRequest(http.MethodPost, "https://loupe.example.org/api/auth/login", strings.NewReader(creds))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Sec-Fetch-Site", "cross-site")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("Sec-Fetch-Site cross-site attendu 403, reçu %d", rec.Code)
	}

	// 2. Sec-Fetch-Site: same-site (sous-domaine voisin, SameSite=Strict ne
	// suffit pas) -> 403
	req = httptest.NewRequest(http.MethodPost, "https://loupe.example.org/api/auth/login", strings.NewReader(creds))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Sec-Fetch-Site", "same-site")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("Sec-Fetch-Site same-site attendu 403, reçu %d", rec.Code)
	}

	// 3. Origin d'un tiers -> 403
	req = httptest.NewRequest(http.MethodPost, "https://loupe.example.org/api/auth/login", strings.NewReader(creds))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Sec-Fetch-Site", "same-origin")
	req.Header.Set("Origin", "https://attaquant.example.org")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("Origin tierce attendu 403, reçu %d", rec.Code)
	}

	// 4. Content-Type non JSON (formulaire cross-site forgé) -> 415
	req = httptest.NewRequest(http.MethodPost, "https://loupe.example.org/api/auth/login", strings.NewReader(creds))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Sec-Fetch-Site", "same-origin")
	req.Header.Set("Origin", "https://loupe.example.org")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnsupportedMediaType {
		t.Fatalf("Content-Type non JSON attendu 415, reçu %d", rec.Code)
	}

	// 5. Requête légitime (same-origin + Origin cohérente + JSON) -> 200
	req = httptest.NewRequest(http.MethodPost, "https://loupe.example.org/api/auth/login", strings.NewReader(creds))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Sec-Fetch-Site", "same-origin")
	req.Header.Set("Origin", "https://loupe.example.org")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("login légitime attendu 200, reçu %d (%s)", rec.Code, rec.Body.String())
	}
}

// TestCSRFOriginRejeteeSurMutationAdmin vérifie que les routes mutatives
// admin rejettent une Origin tierce même avec une session valide (L1).
func TestCSRFOriginRejeteeSurMutationAdmin(t *testing.T) {
	h, _ := creerServeurTest(t)
	cookie := connecterAdminTest(t, h)

	// PUT /api/admin/config avec Origin tierce -> 403
	req := httptest.NewRequest(http.MethodPut, "https://loupe.example.org/api/admin/config",
		strings.NewReader(`{}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Sec-Fetch-Site", "same-origin")
	req.Header.Set("Origin", "https://attaquant.example.org")
	req.AddCookie(cookie)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("PUT config avec Origin tierce attendu 403, reçu %d", rec.Code)
	}

	// POST /api/admin/maintenance sans Origin mais Sec-Fetch-Site cross-site -> 403
	req = httptest.NewRequest(http.MethodPost, "https://loupe.example.org/api/admin/maintenance",
		strings.NewReader(`{"active":true,"motif":"test"}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Sec-Fetch-Site", "cross-site")
	req.AddCookie(cookie)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("POST maintenance cross-site attendu 403, reçu %d", rec.Code)
	}
}

// TestAccesPriveDefautPrive vérifie que le tableau de bord est protégé par
// défaut (audit L3) : sans `acces_prive` explicite, les API de lecture
// exigent une session admin.
func TestAccesPriveDefautPrive(t *testing.T) {
	h, _ := creerServeurTest(t) // le YAML de test ne définit pas acces_prive

	for _, path := range []string{"/api/etat", "/api/flux"} {
		req := httptest.NewRequest(http.MethodGet, "https://loupe.example.org"+path, nil)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusUnauthorized {
			t.Errorf("%s sans session : code %d, attendu 401 (accès privé par défaut)", path, rec.Code)
		}
	}

	// Avec session admin -> 200 sur /api/etat
	cookie := connecterAdminTest(t, h)
	req := httptest.NewRequest(http.MethodGet, "https://loupe.example.org/api/etat", nil)
	req.AddCookie(cookie)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Errorf("/api/etat avec session admin : code %d, attendu 200", rec.Code)
	}
}

// TestCorpsTropGros413 vérifie le plafond MaxBytesReader (commune 5) sur une
// route mutative : un corps au-delà du plafond renvoie 413.
func TestCorpsTropGros413(t *testing.T) {
	h, _ := creerServeurTest(t)
	cookie := connecterAdminTest(t, h)

	// POST /api/admin/maintenance (plafond 8 Kio) avec un motif trop long -> 413
	grosMotif := `{"active":true,"motif":"` + strings.Repeat("a", 9000) + `"}`
	req := httptest.NewRequest(http.MethodPost, "https://loupe.example.org/api/admin/maintenance", strings.NewReader(grosMotif))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Sec-Fetch-Site", "same-origin")
	req.Header.Set("Origin", "https://loupe.example.org")
	req.AddCookie(cookie)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("corps > 8 Kio sur maintenance attendu 413, reçu %d", rec.Code)
	}
}

// TestAgentPushSignatureValideJamaisRejetee vérifie l'audit L5 : une requête
// agent authentifiée valide n'est jamais rejetée en 429, même si l'adresse IP
// source a été bloquée par des échecs anonymes antérieurs.
func TestAgentPushSignatureValideJamaisRejetee(t *testing.T) {
	agent.RegistreGlobal.Vider()
	t.Cleanup(agent.RegistreGlobal.Vider)

	t.Setenv("TEST_AGENT_SECRET_L5", "secret-agent-l5-0123456789")

	h, cfg := creerServeurAgentL5(t)
	_ = cfg

	payload := `{"agent_id":"l5node","hostname":"l5node","cpu_pct":10,"ram_pct":20,"disque_pct":30}`

	// 1. 10 échecs anonymes (mauvaise signature) depuis la même IP -> blocage IP
	for i := 0; i < 10; i++ {
		req := httptest.NewRequest(http.MethodPost, "https://loupe.example.org/api/agent/push", strings.NewReader(payload))
		req.Header.Set("X-Agent-Id", "l5node")
		req.Header.Set("X-Agent-Timestamp", strconv.FormatInt(time.Now().Unix(), 10))
		req.Header.Set("X-Agent-Signature", "0000000000000000000000000000000000000000000000000000000000000000")
		req.RemoteAddr = "203.0.113.55:4444"
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("push invalide %d attendu 401, reçu %d", i+1, rec.Code)
		}
	}

	// L'IP est désormais bloquée : un push anonyme de plus -> 429
	reqAnon := httptest.NewRequest(http.MethodPost, "https://loupe.example.org/api/agent/push", strings.NewReader(payload))
	reqAnon.Header.Set("X-Agent-Id", "l5node")
	reqAnon.Header.Set("X-Agent-Timestamp", strconv.FormatInt(time.Now().Unix(), 10))
	reqAnon.Header.Set("X-Agent-Signature", "0000000000000000000000000000000000000000000000000000000000000000")
	reqAnon.RemoteAddr = "203.0.113.55:4444"
	recAnon := httptest.NewRecorder()
	h.ServeHTTP(recAnon, reqAnon)
	if recAnon.Code != http.StatusTooManyRequests {
		t.Fatalf("IP bloquée attendu 429, reçu %d", recAnon.Code)
	}

	// 2. Mais un push SIGNÉ VALIDE depuis la même IP bloquée -> 200 (L5)
	ts := time.Now().Unix()
	req := httptest.NewRequest(http.MethodPost, "https://loupe.example.org/api/agent/push", strings.NewReader(payload))
	req.Header.Set("X-Agent-Id", "l5node")
	req.Header.Set("X-Agent-Timestamp", strconv.FormatInt(ts, 10))
	req.Header.Set("X-Agent-Signature", agent.SignerRequete("secret-agent-l5-0123456789", ts, []byte(payload)))
	req.RemoteAddr = "203.0.113.55:4444"
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("signature valide depuis IP bloquée attendu 200 (jamais rejetée), reçu %d (%s)", rec.Code, rec.Body.String())
	}
}

// TestAgentPushEchecsComptesParAgentID vérifie que le blocage n'empêche pas
// les échecs d'autres agents (comptage isolé par X-Agent-Id authentifié, L5).
func TestAgentPushEchecsComptesParAgentID(t *testing.T) {
	agent.RegistreGlobal.Vider()
	t.Cleanup(agent.RegistreGlobal.Vider)

	t.Setenv("TEST_AGENT_SECRET_L5", "secret-agent-l5-0123456789")

	h, _ := creerServeurAgentL5(t)
	payload := `{"agent_id":"l5node","hostname":"l5node","cpu_pct":10,"ram_pct":20,"disque_pct":30}`

	// Échecs sous l'identité d'un autre agent (agent_id inconnu) depuis la même IP
	for i := 0; i < 10; i++ {
		req := httptest.NewRequest(http.MethodPost, "https://loupe.example.org/api/agent/push", strings.NewReader(payload))
		req.Header.Set("X-Agent-Id", "autre-agent")
		req.Header.Set("X-Agent-Timestamp", strconv.FormatInt(time.Now().Unix(), 10))
		req.Header.Set("X-Agent-Signature", "0000000000000000000000000000000000000000000000000000000000000000")
		req.RemoteAddr = "203.0.113.66:4444"
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("push invalide agent inconnu %d attendu 401, reçu %d", i+1, rec.Code)
		}
	}

	// Un push signé valide d'un agent légitime depuis la même IP n'est pas
	// impacté par le blocage de la clé "autre-agent" (L5)
	ts := time.Now().Unix()
	req := httptest.NewRequest(http.MethodPost, "https://loupe.example.org/api/agent/push", strings.NewReader(payload))
	req.Header.Set("X-Agent-Id", "l5node")
	req.Header.Set("X-Agent-Timestamp", strconv.FormatInt(ts, 10))
	req.Header.Set("X-Agent-Signature", agent.SignerRequete("secret-agent-l5-0123456789", ts, []byte(payload)))
	req.RemoteAddr = "203.0.113.66:4444"
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("push légitime après blocage d'une autre clé attendu 200, reçu %d (%s)", rec.Code, rec.Body.String())
	}
}

// creerServeurAgentL5 monte un serveur avec une sonde agent dédiée aux tests L5.
func creerServeurAgentL5(t *testing.T) (http.Handler, string) {
	t.Helper()

	tmp := t.TempDir()
	cfgPath := filepath.Join(tmp, "loupe.yml")
	dbPath := filepath.Join(tmp, "loupe.db")

	yamlCfg := `general:
  nom: "Loupe L5"
  acces_prive: false
  intervalle: 30s
groupes:
  - nom: "NOEUDS"
    sondes:
      - nom: "Noeud L5"
        type: agent
        agent_id: "l5node"
        agent_secret: "${TEST_AGENT_SECRET_L5}"
        delai_expiration: 60
`
	if err := os.WriteFile(cfgPath, []byte(yamlCfg), 0o644); err != nil {
		t.Fatalf("écriture config : %v", err)
	}

	cfg, err := config.Charger(cfgPath)
	if err != nil {
		t.Fatalf("chargement config : %v", err)
	}
	store, err := storage.Ouvrir(dbPath)
	if err != nil {
		t.Fatalf("ouverture sqlite : %v", err)
	}
	t.Cleanup(func() { _ = store.Fermer() })

	moteur := engine.Nouveau(cfg, store, nil)
	return NouveauHandler(moteur, NouveauBroker(), NouveauBroker(), cfgPath), cfgPath
}
