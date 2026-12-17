package server

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"io"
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

func TestE2EBalayageEtBackupRoundTripSQLite(t *testing.T) {
	srvOK := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer srvOK.Close()

	srvKO := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srvKO.Close()

	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "loupe.yml")
	dbPath := filepath.Join(dir, "loupe.db")

	cfgYAML := `general:
  nom: Loupe E2E
  acces_prive: false
  intervalle: 30s
  retention_jours: 30
alertes:
  confirmation_echecs: 1
groupes:
  - nom: Services
    sondes:
      - id: services:service-ok:0
        nom: Service OK
        type: http
        url: ` + srvOK.URL + `
      - id: services:service-ko:1
        nom: Service KO
        type: http
        url: ` + srvKO.URL + `
`
	if err := os.WriteFile(cfgPath, []byte(cfgYAML), 0o600); err != nil {
		t.Fatalf("écriture config: %v", err)
	}

	t.Setenv("LOUPE_DB", dbPath)
	t.Setenv("LOUPE_ADMIN_USER", "admin")
	t.Setenv("LOUPE_ADMIN_PASS", "e2e-pass-v084")

	cfg, err := config.Charger(cfgPath)
	if err != nil {
		t.Fatalf("config.Charger: %v", err)
	}
	store, err := storage.Ouvrir(dbPath)
	if err != nil {
		t.Fatalf("storage.Ouvrir: %v", err)
	}
	t.Cleanup(func() { _ = store.Fermer() })

	moteur := engine.Nouveau(cfg, store, nil)
	moteur.BalayerMaintenant(context.Background())

	h := NouveauHandler(moteur, NouveauBroker(), NouveauBroker(), cfgPath)

	// 1. /api/etat
	recEtat := httptest.NewRecorder()
	h.ServeHTTP(recEtat, httptest.NewRequest(http.MethodGet, "/api/etat", nil))
	if recEtat.Code != http.StatusOK || !strings.Contains(recEtat.Body.String(), "services:service-ok:0") || !strings.Contains(recEtat.Body.String(), "services:service-ko:1") {
		t.Fatalf("/api/etat inattendu (%d): %s", recEtat.Code, recEtat.Body.String())
	}

	// 2. /api/sonde
	recSonde := httptest.NewRecorder()
	h.ServeHTTP(recSonde, httptest.NewRequest(http.MethodGet, "/api/sonde?id=services:service-ok:0", nil))
	if recSonde.Code != http.StatusOK {
		t.Fatalf("/api/sonde attendu 200, reçu %d (%s)", recSonde.Code, recSonde.Body.String())
	}

	// 3. /api/incidents
	recInc := httptest.NewRecorder()
	h.ServeHTTP(recInc, httptest.NewRequest(http.MethodGet, "/api/incidents?limite=10", nil))
	if recInc.Code != http.StatusOK {
		t.Fatalf("/api/incidents attendu 200, reçu %d", recInc.Code)
	}
	var incPayload map[string]any
	if err := json.Unmarshal(recInc.Body.Bytes(), &incPayload); err != nil {
		t.Fatalf("JSON incidents invalide: %v", err)
	}

	// 4. Login + Backup + extraction .tar.gz + réouverture réelle du SQLite
	reqLogin := httptest.NewRequest(http.MethodPost, "/api/auth/login", strings.NewReader(`{"utilisateur":"admin","mot_de_passe":"e2e-pass-v084"}`))
	reqLogin.Header.Set("Content-Type", "application/json")
	recLogin := httptest.NewRecorder()
	h.ServeHTTP(recLogin, reqLogin)
	if recLogin.Code != http.StatusOK {
		t.Fatalf("login attendu 200, reçu %d", recLogin.Code)
	}

	reqBk := httptest.NewRequest(http.MethodGet, "/api/admin/backup", nil)
	for _, c := range recLogin.Result().Cookies() {
		reqBk.AddCookie(c)
	}
	recBk := httptest.NewRecorder()
	h.ServeHTTP(recBk, reqBk)
	if recBk.Code != http.StatusOK {
		t.Fatalf("backup attendu 200, reçu %d", recBk.Code)
	}

	gz, err := gzip.NewReader(bytes.NewReader(recBk.Body.Bytes()))
	if err != nil {
		t.Fatalf("gzip invalide: %v", err)
	}
	defer gz.Close()
	tr := tar.NewReader(gz)
	extractedDB := filepath.Join(t.TempDir(), "restored.db")
	foundDB := false
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatalf("tar: %v", err)
		}
		if hdr.Name == "loupe.db" {
			data, err := io.ReadAll(tr)
			if err != nil {
				t.Fatalf("lecture loupe.db: %v", err)
			}
			if err := os.WriteFile(extractedDB, data, 0o600); err != nil {
				t.Fatalf("écriture restored.db: %v", err)
			}
			foundDB = true
		}
	}
	if !foundDB {
		t.Fatalf("loupe.db absent de l'archive")
	}

	storeRestored, err := storage.Ouvrir(extractedDB)
	if err != nil {
		t.Fatalf("réouverture SQLite restauré impossible: %v", err)
	}
	_ = storeRestored.Fermer()
}
