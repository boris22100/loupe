package server

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/boris22100/loupe/internal/config"
	"github.com/boris22100/loupe/internal/engine"
	"github.com/boris22100/loupe/internal/storage"
)

func creerServeurTest(t *testing.T) (http.Handler, string) {
	t.Helper()
	t.Setenv("LOUPE_ADMIN_USER", "admin")
	t.Setenv("LOUPE_ADMIN_PASS", "MotDePasseRobuste!2026")
	t.Setenv("TEST_SECRET_WEBHOOK", "https://hooks.example.invalid/super-secret-token")

	tmp := t.TempDir()
	cfgPath := filepath.Join(tmp, "loupe.yml")
	dbPath := filepath.Join(tmp, "loupe.db")

	yamlInit := `general:
  nom: "Loupe Test"
  sous_titre: "Tests"
  intervalle: 30s
  theme: "bowiz"
statut_public:
  actif: true
  titre: "Statut Public"
  afficher_latence: false
alertes:
  confirmation_echecs: 2
  canaux:
    - nom: "alertes"
      type: webhook
      url: "${TEST_SECRET_WEBHOOK}"
groupes:
  - nom: "INFRA"
    sondes:
      - nom: "Serveur Interne"
        type: tcp
        cible: "192.168.1.23:22"
  - nom: "PUBLIC"
    sondes:
      - nom: "Site Vitrine"
        type: pangolin
        url: "https://example.invalid"
        cible_interne: "http://secret-container-internal:8080"
`
	if err := os.WriteFile(cfgPath, []byte(yamlInit), 0o644); err != nil {
		t.Fatalf("écriture config test : %v", err)
	}

	cfg, err := config.Charger(cfgPath)
	if err != nil {
		t.Fatalf("chargement config test : %v", err)
	}
	store, err := storage.Ouvrir(dbPath)
	if err != nil {
		t.Fatalf("ouverture sqlite test : %v", err)
	}
	t.Cleanup(func() { _ = store.Fermer() })

	broker := NouveauBroker()
	brokerPub := NouveauBroker()
	moteur := engine.Nouveau(cfg, store, nil)
	moteur.BalayerMaintenant(context.Background())

	return NouveauHandler(moteur, broker, brokerPub, cfgPath), cfgPath
}

func TestEntetesSecuriteHTTP(t *testing.T) {
	h, _ := creerServeurTest(t)

	for _, path := range []string{"/", "/statut", "/admin", "/api/statut", "/sante"} {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)

		if rec.Header().Get("X-Content-Type-Options") != "nosniff" {
			t.Errorf("%s : X-Content-Type-Options manquant", path)
		}
		if rec.Header().Get("X-Frame-Options") != "DENY" {
			t.Errorf("%s : X-Frame-Options attendu DENY", path)
		}
		if rec.Header().Get("Referrer-Policy") != "no-referrer" {
			t.Errorf("%s : Referrer-Policy attendu no-referrer", path)
		}
		csp := rec.Header().Get("Content-Security-Policy")
		if !strings.Contains(csp, "script-src 'self'") || strings.Contains(csp, "'unsafe-eval'") {
			t.Errorf("%s : CSP insuffisante : %q", path, csp)
		}
	}
}

func TestRoutesAdminProtegeesSansSession(t *testing.T) {
	h, _ := creerServeurTest(t)

	routes := []struct {
		method string
		path   string
	}{
		{http.MethodGet, "/api/admin/config"},
		{http.MethodPut, "/api/admin/config"},
		{http.MethodGet, "/api/admin/config/yaml"},
		{http.MethodPost, "/api/admin/config/yaml"},
		{http.MethodPost, "/api/admin/tester"},
		{http.MethodPost, "/api/admin/maintenance"},
		{http.MethodPost, "/api/admin/pangolin/parse"},
	}

	for _, rt := range routes {
		req := httptest.NewRequest(rt.method, rt.path, strings.NewReader("{}"))
		if rt.method == http.MethodPost || rt.method == http.MethodPut {
			req.Header.Set("Content-Type", "application/json")
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusUnauthorized {
			t.Errorf("%s %s sans session : code %d, attendu 401", rt.method, rt.path, rec.Code)
		}
	}
}

func TestAuthBruteForceEtPreservationSecrets(t *testing.T) {
	h, cfgPath := creerServeurTest(t)

	// 1. 5 échecs consécutifs depuis la même IP -> blocage 429 au 6e essai
	for i := 0; i < 5; i++ {
		req := httptest.NewRequest(http.MethodPost, "/api/auth/login", strings.NewReader(`{"utilisateur":"admin","mot_de_passe":"mauvais"}`))
		req.Header.Set("Content-Type", "application/json")
		req.RemoteAddr = "203.0.113.10:1234"
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("tentative %d : code %d, attendu 401", i+1, rec.Code)
		}
	}
	reqBloque := httptest.NewRequest(http.MethodPost, "/api/auth/login", strings.NewReader(`{"utilisateur":"admin","mot_de_passe":"MotDePasseRobuste!2026"}`))
	reqBloque.Header.Set("Content-Type", "application/json")
	reqBloque.RemoteAddr = "203.0.113.10:1234"
	recBloque := httptest.NewRecorder()
	h.ServeHTTP(recBloque, reqBloque)
	if recBloque.Code != http.StatusTooManyRequests {
		t.Fatalf("anti-brute-force attendu 429, reçu %d", recBloque.Code)
	}

	// 2. Connexion légitime depuis une autre IP -> cookie HttpOnly + SameSite=Strict (audit L1)
	reqOK := httptest.NewRequest(http.MethodPost, "/api/auth/login", strings.NewReader(`{"utilisateur":"admin","mot_de_passe":"MotDePasseRobuste!2026"}`))
	reqOK.Header.Set("Content-Type", "application/json")
	reqOK.RemoteAddr = "203.0.113.20:5678"
	recOK := httptest.NewRecorder()
	h.ServeHTTP(recOK, reqOK)
	if recOK.Code != http.StatusOK {
		t.Fatalf("login valide attendu 200, reçu %d", recOK.Code)
	}
	cookies := recOK.Result().Cookies()
	if len(cookies) == 0 || !cookies[0].HttpOnly || cookies[0].SameSite != http.SameSiteStrictMode {
		t.Fatalf("cookie session non conforme sécurité : %+v", cookies)
	}

	// 3. Vérifier que GET /api/admin/config ne déplie jamais ${TEST_SECRET_WEBHOOK}
	reqCfg := httptest.NewRequest(http.MethodGet, "/api/admin/config", nil)
	reqCfg.AddCookie(cookies[0])
	recCfg := httptest.NewRecorder()
	h.ServeHTTP(recCfg, reqCfg)
	if recCfg.Code != http.StatusOK {
		t.Fatalf("GET /api/admin/config attendu 200, reçu %d", recCfg.Code)
	}
	bodyStr := recCfg.Body.String()
	if strings.Contains(bodyStr, "super-secret-token") {
		t.Fatal("fuite de secret .env dans /api/admin/config")
	}
	if !strings.Contains(bodyStr, "${TEST_SECRET_WEBHOOK}") {
		t.Fatal("variable ${TEST_SECRET_WEBHOOK} non préservée")
	}

	// 4. Sauvegarde via PUT et vérification que le fichier disque conserve la variable intacte
	reqPut := httptest.NewRequest(http.MethodPut, "/api/admin/config", bytes.NewReader(recCfg.Body.Bytes()))
	reqPut.Header.Set("Content-Type", "application/json")
	reqPut.AddCookie(cookies[0])
	recPut := httptest.NewRecorder()
	h.ServeHTTP(recPut, reqPut)
	if recPut.Code != http.StatusOK {
		t.Fatalf("PUT /api/admin/config attendu 200, reçu %d (%s)", recPut.Code, recPut.Body.String())
	}
	diskBytes, _ := os.ReadFile(cfgPath)
	if strings.Contains(string(diskBytes), "super-secret-token") {
		t.Fatal("le secret .env a été écrit en clair dans loupe.yml")
	}
}

func TestIsolationDonneesPageStatutPublique(t *testing.T) {
	h, _ := creerServeurTest(t)

	// 1. /api/statut ne doit contenir aucune IP interne, conteneur interne, secret ni détail technique
	req := httptest.NewRequest(http.MethodGet, "/api/statut", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/statut attendu 200, reçu %d", rec.Code)
	}
	raw := rec.Body.String()
	interdits := []string{
		"192.168.1.23",
		"secret-container-internal",
		"Serveur Interne",
		"super-secret-token",
		"cible_interne",
	}
	for _, mot := range interdits {
		if strings.Contains(raw, mot) {
			t.Errorf("fuite interne détectée dans /api/statut : %q présent dans %s", mot, raw)
		}
	}

	var pub engine.EtatPublic
	if err := json.Unmarshal(rec.Body.Bytes(), &pub); err != nil {
		t.Fatalf("JSON /api/statut invalide : %v", err)
	}
	if len(pub.Groupes) != 1 || len(pub.Groupes[0].Sondes) != 1 || pub.Groupes[0].Sondes[0].Nom != "Site Vitrine" {
		t.Fatalf("filtrage public inattendu : %+v", pub.Groupes)
	}

	// 2. /statut HTML ne doit exposer aucun lien vers /admin
	reqHTML := httptest.NewRequest(http.MethodGet, "/statut", nil)
	recHTML := httptest.NewRecorder()
	h.ServeHTTP(recHTML, reqHTML)
	if recHTML.Code != http.StatusOK {
		t.Fatalf("GET /statut attendu 200, reçu %d", recHTML.Code)
	}
	if strings.Contains(recHTML.Body.String(), "/admin") {
		t.Fatal("la page publique /statut ne doit contenir aucune référence à /admin")
	}
}

func TestHoteStatutDedieIsolation(t *testing.T) {
	t.Setenv("LOUPE_STATUT_HOST", "statut.example.org")
	h, _ := creerServeurTest(t)

	// 1. Racine "/" sur le domaine public sert statut.html (sans /admin) avec en-têtes sécurité
	reqRoot := httptest.NewRequest(http.MethodGet, "https://statut.example.org/", nil)
	recRoot := httptest.NewRecorder()
	h.ServeHTTP(recRoot, reqRoot)
	if recRoot.Code != http.StatusOK {
		t.Fatalf("GET / sur LOUPE_STATUT_HOST attendu 200, reçu %d", recRoot.Code)
	}
	if strings.Contains(recRoot.Body.String(), "/admin") || !strings.Contains(recRoot.Body.String(), "/statut.js") {
		t.Fatal("GET / sur LOUPE_STATUT_HOST doit servir la page publique /statut uniquement")
	}
	if recRoot.Header().Get("X-Frame-Options") != "DENY" {
		t.Fatal("en-têtes de sécurité absents sur LOUPE_STATUT_HOST")
	}

	// 2. Routes publiques autorisées
	for _, okPath := range []string{"/statut", "/api/statut", "/style.css", "/statut.js", "/favicon.svg", "/logo.svg", "/sante"} {
		req := httptest.NewRequest(http.MethodGet, "https://statut.example.org"+okPath, nil)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Errorf("%s sur LOUPE_STATUT_HOST : code %d, attendu 200", okPath, rec.Code)
		}
	}

	// 3. Toutes les routes internes / admin renvoient 404 sur le domaine public
	bloques := []string{"/admin", "/admin/", "/api/etat", "/api/flux", "/api/sonde", "/api/auth/moi", "/api/admin/config", "/app.js", "/admin.js", "/index.html", "/admin.html"}
	for _, path := range bloques {
		req := httptest.NewRequest(http.MethodGet, "https://statut.example.org"+path, nil)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusNotFound {
			t.Errorf("%s sur LOUPE_STATUT_HOST : code %d, attendu 404", path, rec.Code)
		}
	}

	// 4. Anti-contournement : un client ne peut pas contourner via X-Forwarded-Host
	reqSpoof := httptest.NewRequest(http.MethodGet, "https://statut.example.org/admin", nil)
	reqSpoof.Header.Set("X-Forwarded-Host", "loupe.example.org")
	recSpoof := httptest.NewRecorder()
	h.ServeHTTP(recSpoof, reqSpoof)
	if recSpoof.Code != http.StatusNotFound {
		t.Fatalf("tentative contournement X-Forwarded-Host attendu 404, reçu %d", recSpoof.Code)
	}

	// 5a. Sans LOUPE_TRUST_PROXY, X-Forwarded-Host est ignoré (ne déclenche pas l'isolation sur un Host interne)
	reqProxyNoTrust := httptest.NewRequest(http.MethodGet, "http://loupe:8080/sante", nil)
	reqProxyNoTrust.Header.Set("X-Forwarded-Host", "statut.example.org")
	recProxyNoTrust := httptest.NewRecorder()
	h.ServeHTTP(recProxyNoTrust, reqProxyNoTrust)
	if recProxyNoTrust.Code != http.StatusOK {
		t.Fatalf("sans LOUPE_TRUST_PROXY /sante attendu 200, reçu %d", recProxyNoTrust.Code)
	}

	// 5b. Avec LOUPE_TRUST_PROXY=1, X-Forwarded-Host: statut.example.org bloque /admin en 404
	t.Setenv("LOUPE_TRUST_PROXY", "1")
	reqProxy := httptest.NewRequest(http.MethodGet, "http://loupe:8080/admin", nil)
	reqProxy.Header.Set("X-Forwarded-Host", "statut.example.org")
	recProxy := httptest.NewRecorder()
	h.ServeHTTP(recProxy, reqProxy)
	if recProxy.Code != http.StatusNotFound {
		t.Fatalf("requête X-Forwarded-Host statut avec LOUPE_TRUST_PROXY=1 sur /admin attendu 404, reçu %d", recProxy.Code)
	}
	t.Setenv("LOUPE_TRUST_PROXY", "")

	// 6. Hôte normal : "/" sert toujours le tableau de bord complet
	reqNormal := httptest.NewRequest(http.MethodGet, "https://loupe.example.org/", nil)
	recNormal := httptest.NewRecorder()
	h.ServeHTTP(recNormal, reqNormal)
	if recNormal.Code != http.StatusOK || !strings.Contains(recNormal.Body.String(), "/app.js") {
		t.Fatalf("hôte normal / doit servir le tableau de bord complet (code %d)", recNormal.Code)
	}
}
