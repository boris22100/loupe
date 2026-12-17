package server

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"encoding/json"
	"io"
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

func setupServeurTestV08(t *testing.T) http.Handler {
	t.Helper()
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "loupe.yml")
	dbPath := filepath.Join(dir, "loupe.db")

	cfgYAML := `general:
  nom: Loupe Test
  acces_prive: false
  intervalle: 30s
  retention_jours: 30
groupes:
  - nom: Infrastructure
    sondes:
      - id: agent-test
        nom: Node Test
        type: agent
        agent_id: node-test
        agent_secret: secret-integration-v08
`
	if err := os.WriteFile(cfgPath, []byte(cfgYAML), 0o600); err != nil {
		t.Fatalf("écriture config: %v", err)
	}

	t.Setenv("LOUPE_DB", dbPath)
	t.Setenv("LOUPE_ADMIN_USER", "admin")
	t.Setenv("LOUPE_ADMIN_PASS", "motdepasse-test-v08")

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
	return NouveauHandler(moteur, NouveauBroker(), NouveauBroker(), cfgPath)
}

func TestIntegrationIncidentsEtBackup(t *testing.T) {
	h := setupServeurTestV08(t)

	// 1. GET /api/incidents
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/incidents?limite=10", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/incidents attendu 200, reçu %d (%s)", rec.Code, rec.Body.String())
	}
	var payload map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatalf("JSON incidents invalide: %v", err)
	}
	if _, ok := payload["incidents"]; !ok {
		t.Fatalf("clé 'incidents' absente de la réponse: %s", rec.Body.String())
	}

	// 2. GET /api/admin/backup sans session -> 401
	recUnauth := httptest.NewRecorder()
	h.ServeHTTP(recUnauth, httptest.NewRequest(http.MethodGet, "/api/admin/backup", nil))
	if recUnauth.Code != http.StatusUnauthorized {
		t.Fatalf("GET /api/admin/backup sans auth attendu 401, reçu %d", recUnauth.Code)
	}

	// 3. Connexion /api/auth/login puis GET /api/admin/backup -> 200 + .tar.gz valide
	loginBody := `{"utilisateur":"admin","mot_de_passe":"motdepasse-test-v08"}`
	reqLogin := httptest.NewRequest(http.MethodPost, "/api/auth/login", strings.NewReader(loginBody))
	reqLogin.Header.Set("Content-Type", "application/json")
	recLogin := httptest.NewRecorder()
	h.ServeHTTP(recLogin, reqLogin)
	if recLogin.Code != http.StatusOK {
		t.Fatalf("login admin attendu 200, reçu %d (%s)", recLogin.Code, recLogin.Body.String())
	}
	cookies := recLogin.Result().Cookies()
	if len(cookies) == 0 {
		t.Fatalf("aucun cookie de session retourné au login")
	}

	reqBk := httptest.NewRequest(http.MethodGet, "/api/admin/backup", nil)
	for _, c := range cookies {
		reqBk.AddCookie(c)
	}
	recBk := httptest.NewRecorder()
	h.ServeHTTP(recBk, reqBk)
	if recBk.Code != http.StatusOK {
		t.Fatalf("GET /api/admin/backup authentifié attendu 200, reçu %d (%s)", recBk.Code, recBk.Body.String())
	}

	gz, err := gzip.NewReader(bytes.NewReader(recBk.Body.Bytes()))
	if err != nil {
		t.Fatalf("archive gzip invalide: %v", err)
	}
	defer gz.Close()
	tr := tar.NewReader(gz)
	fichiers := map[string]bool{}
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatalf("lecture tar: %v", err)
		}
		fichiers[hdr.Name] = true
	}
	if !fichiers["loupe.yml"] || !fichiers["loupe.db"] {
		t.Fatalf("archive incomplète, contenu=%v", fichiers)
	}
}

func TestIntegrationAgentPushHMACEtBearer(t *testing.T) {
	agent.RegistreGlobal.Vider()
	defer agent.RegistreGlobal.Vider()
	h := setupServeurTestV08(t)

	body, _ := json.Marshal(agent.RapportAgent{
		AgentID:   "node-test",
		Hostname:  "node-test",
		Version:   "0.8.3",
		CPUPct:    10.5,
		RAMPct:    35.0,
		DisquePct: 40.0,
	})
	secret := "secret-integration-v08"

	// 1. HMAC valide -> 200
	ts := time.Now().Unix()
	reqOK := httptest.NewRequest(http.MethodPost, "/api/agent/push", bytes.NewReader(body))
	reqOK.Header.Set("Content-Type", "application/json")
	reqOK.Header.Set("X-Agent-Id", "node-test")
	reqOK.Header.Set("X-Agent-Timestamp", strconv.FormatInt(ts, 10))
	reqOK.Header.Set("X-Agent-Signature", agent.SignerRequete(secret, ts, body))
	recOK := httptest.NewRecorder()
	h.ServeHTTP(recOK, reqOK)
	if recOK.Code != http.StatusOK {
		t.Fatalf("push HMAC valide attendu 200, reçu %d (%s)", recOK.Code, recOK.Body.String())
	}

	// 2. Signature altérée -> 401
	reqBad := httptest.NewRequest(http.MethodPost, "/api/agent/push", bytes.NewReader(body))
	reqBad.Header.Set("X-Agent-Id", "node-test")
	reqBad.Header.Set("X-Agent-Timestamp", strconv.FormatInt(ts, 10))
	reqBad.Header.Set("X-Agent-Signature", "0000000000000000")
	recBad := httptest.NewRecorder()
	h.ServeHTTP(recBad, reqBad)
	if recBad.Code != http.StatusUnauthorized {
		t.Fatalf("push HMAC altéré attendu 401, reçu %d", recBad.Code)
	}

	// 3. Timestamp expiré (> 5 min) -> 401
	tsExp := time.Now().Add(-10 * time.Minute).Unix()
	reqExp := httptest.NewRequest(http.MethodPost, "/api/agent/push", bytes.NewReader(body))
	reqExp.Header.Set("X-Agent-Id", "node-test")
	reqExp.Header.Set("X-Agent-Timestamp", strconv.FormatInt(tsExp, 10))
	reqExp.Header.Set("X-Agent-Signature", agent.SignerRequete(secret, tsExp, body))
	recExp := httptest.NewRecorder()
	h.ServeHTTP(recExp, reqExp)
	if recExp.Code != http.StatusUnauthorized {
		t.Fatalf("push HMAC expiré attendu 401, reçu %d", recExp.Code)
	}

	// 4. Ancien mode Bearer (0.7.x) supprimé -> 401
	reqBearer := httptest.NewRequest(http.MethodPost, "/api/agent/push", bytes.NewReader(body))
	reqBearer.Header.Set("X-Agent-Id", "node-test")
	reqBearer.Header.Set("Authorization", "Bearer "+secret)
	recBearer := httptest.NewRecorder()
	h.ServeHTTP(recBearer, reqBearer)
	if recBearer.Code != http.StatusUnauthorized {
		t.Fatalf("push Bearer legacy attendu 401, reçu %d (%s)", recBearer.Code, recBearer.Body.String())
	}
}

func TestIntegrationAgentPushBruteForceIP(t *testing.T) {
	h := setupServeurTestV08(t)
	payload := `{"agent_id":"node-test","hostname":"node-test"}`

	for i := 0; i < 10; i++ {
		req := httptest.NewRequest(http.MethodPost, "/api/agent/push", strings.NewReader(payload))
		req.RemoteAddr = "198.51.100.42:54321"
		req.Header.Set("X-Agent-Id", "node-test")
		req.Header.Set("Authorization", "Bearer mauvais-secret")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("tentative %d: attendu 401, reçu %d", i+1, rec.Code)
		}
	}

	// 11e tentative depuis la même IP -> 429 Too Many Requests
	reqBloquee := httptest.NewRequest(http.MethodPost, "/api/agent/push", strings.NewReader(payload))
	reqBloquee.RemoteAddr = "198.51.100.42:54322"
	reqBloquee.Header.Set("X-Agent-Id", "node-test")
	reqBloquee.Header.Set("Authorization", "Bearer secret-integration-v08")
	recBloquee := httptest.NewRecorder()
	h.ServeHTTP(recBloquee, reqBloquee)
	if recBloquee.Code != http.StatusTooManyRequests {
		t.Fatalf("11e tentative attendue 429, reçu %d", recBloquee.Code)
	}
	if recBloquee.Header().Get("Retry-After") == "" {
		t.Fatalf("en-tête Retry-After absent sur 429")
	}
}

func TestIntegrationIncidentAck(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "loupe.yml")
	dbPath := filepath.Join(dir, "loupe.db")

	cfgYAML := `general:
  nom: Loupe Test
  acces_prive: false
  intervalle: 30s
  retention_jours: 30
groupes:
  - nom: Infrastructure
    sondes:
      - id: agent-test
        nom: Node Test
        type: agent
        agent_id: node-test
        agent_secret: secret-integration-v08
`
	if err := os.WriteFile(cfgPath, []byte(cfgYAML), 0o600); err != nil {
		t.Fatalf("écriture config: %v", err)
	}
	t.Setenv("LOUPE_DB", dbPath)
	t.Setenv("LOUPE_ADMIN_USER", "admin")
	t.Setenv("LOUPE_ADMIN_PASS", "motdepasse-test-v08")

	cfg, err := config.Charger(cfgPath)
	if err != nil {
		t.Fatalf("config.Charger: %v", err)
	}
	store, err := storage.Ouvrir(dbPath)
	if err != nil {
		t.Fatalf("storage.Ouvrir: %v", err)
	}
	t.Cleanup(func() { _ = store.Fermer() })

	if err := store.SuivreIncident("agent-test", "Node Test", "Infrastructure", "erreur", "timeout", time.Now()); err != nil {
		t.Fatalf("SuivreIncident: %v", err)
	}

	moteur := engine.Nouveau(cfg, store, nil)
	h := NouveauHandler(moteur, NouveauBroker(), NouveauBroker(), cfgPath)

	// 1. POST /api/incidents/1/ack sans session -> 401
	recUnauth := httptest.NewRecorder()
	h.ServeHTTP(recUnauth, httptest.NewRequest(http.MethodPost, "/api/incidents/1/ack", strings.NewReader(`{"note":"test"}`)))
	if recUnauth.Code != http.StatusUnauthorized {
		t.Fatalf("POST ack sans auth attendu 401, reçu %d", recUnauth.Code)
	}

	// 2. Connexion admin
	recLogin := httptest.NewRecorder()
	reqLogin := httptest.NewRequest(http.MethodPost, "/api/auth/login", strings.NewReader(`{"utilisateur":"admin","mot_de_passe":"motdepasse-test-v08"}`))
	reqLogin.Header.Set("Content-Type", "application/json")
	h.ServeHTTP(recLogin, reqLogin)
	if recLogin.Code != http.StatusOK || len(recLogin.Result().Cookies()) == 0 {
		t.Fatalf("login admin échoué: %d", recLogin.Code)
	}
	cookie := recLogin.Result().Cookies()[0]

	// 3. POST /api/incidents/1/ack authentifié -> 200
	recAck := httptest.NewRecorder()
	reqAck := httptest.NewRequest(http.MethodPost, "/api/incidents/1/ack", strings.NewReader(`{"note":"maintenance en cours"}`))
	reqAck.Header.Set("Content-Type", "application/json")
	reqAck.AddCookie(cookie)
	h.ServeHTTP(recAck, reqAck)
	if recAck.Code != http.StatusOK {
		t.Fatalf("POST ack attendu 200, reçu %d (%s)", recAck.Code, recAck.Body.String())
	}
	var ackResp map[string]any
	_ = json.Unmarshal(recAck.Body.Bytes(), &ackResp)
	if ackResp["acquitte"] != true || ackResp["ack_par"] != "admin" || ackResp["ack_note"] != "maintenance en cours" {
		t.Fatalf("réponse ack inattendue: %v", ackResp)
	}

	// 4. GET /api/incidents avec session -> peut_ack: true
	recList := httptest.NewRecorder()
	reqList := httptest.NewRequest(http.MethodGet, "/api/incidents?limite=10", nil)
	reqList.AddCookie(cookie)
	h.ServeHTTP(recList, reqList)
	var listResp map[string]any
	_ = json.Unmarshal(recList.Body.Bytes(), &listResp)
	if listResp["peut_ack"] != true {
		t.Fatalf("peut_ack attendu true, reçu %v", listResp["peut_ack"])
	}

	// 5. DELETE /api/incidents/1/ack -> 200
	recDel := httptest.NewRecorder()
	reqDel := httptest.NewRequest(http.MethodDelete, "/api/incidents/1/ack", nil)
	reqDel.AddCookie(cookie)
	h.ServeHTTP(recDel, reqDel)
	if recDel.Code != http.StatusOK {
		t.Fatalf("DELETE ack attendu 200, reçu %d", recDel.Code)
	}

	// 5b. GET /api/incidents?sonde_id=agent-test&jours=7 -> 200 avec l'incident
	recSonde := httptest.NewRecorder()
	h.ServeHTTP(recSonde, httptest.NewRequest(http.MethodGet, "/api/incidents?sonde_id=agent-test&jours=7&limite=10", nil))
	if recSonde.Code != http.StatusOK || !strings.Contains(recSonde.Body.String(), `"sonde_id":"agent-test"`) {
		t.Fatalf("GET /api/incidents?sonde_id=... inattendu: %d %s", recSonde.Code, recSonde.Body.String())
	}

	// 6. ID inexistant -> 404
	rec404 := httptest.NewRecorder()
	req404 := httptest.NewRequest(http.MethodPost, "/api/incidents/9999/ack", strings.NewReader(`{}`))
	req404.AddCookie(cookie)
	h.ServeHTTP(rec404, req404)
	if rec404.Code != http.StatusNotFound {
		t.Fatalf("POST ack ID inconnu attendu 404, reçu %d", rec404.Code)
	}
}

func TestIntegrationBackupEtRestauration(t *testing.T) {
	srcDir := t.TempDir()
	cfgPath := filepath.Join(srcDir, "loupe.yml")
	dbPath := filepath.Join(srcDir, "loupe.db")

	cfgYAML := `general:
  nom: Loupe Restore
  acces_prive: false
  intervalle: 30s
  retention_jours: 30
groupes:
  - nom: Messagerie
    sondes:
      - id: mail-smtp
        nom: Stalwart SMTP
        type: smtp
        cible: mail.mallach.fr:587
        starttls: true
`
	if err := os.WriteFile(cfgPath, []byte(cfgYAML), 0o600); err != nil {
		t.Fatalf("write cfg: %v", err)
	}
	t.Setenv("LOUPE_DB", dbPath)
	t.Setenv("LOUPE_ADMIN_USER", "admin")
	t.Setenv("LOUPE_ADMIN_PASS", "motdepasse-restore-v094")

	cfg, err := config.Charger(cfgPath)
	if err != nil {
		t.Fatalf("config.Charger: %v", err)
	}
	store, err := storage.Ouvrir(dbPath)
	if err != nil {
		t.Fatalf("storage.Ouvrir: %v", err)
	}
	t.Cleanup(func() { _ = store.Fermer() })

	if err := store.SuivreIncident("mail-smtp", "Stalwart SMTP", "Messagerie", "erreur", "timeout 587", time.Now()); err != nil {
		t.Fatalf("SuivreIncident: %v", err)
	}
	h := NouveauHandler(engine.Nouveau(cfg, store, nil), NouveauBroker(), NouveauBroker(), cfgPath)

	// Login + acquittement via API avant backup
	recLogin := httptest.NewRecorder()
	reqLogin := httptest.NewRequest(http.MethodPost, "/api/auth/login", strings.NewReader(`{"utilisateur":"admin","mot_de_passe":"motdepasse-restore-v094"}`))
	reqLogin.Header.Set("Content-Type", "application/json")
	h.ServeHTTP(recLogin, reqLogin)
	cookie := recLogin.Result().Cookies()[0]

	recAck := httptest.NewRecorder()
	reqAck := httptest.NewRequest(http.MethodPost, "/api/incidents/1/ack", strings.NewReader(`{"note":"migration en cours"}`))
	reqAck.Header.Set("Content-Type", "application/json")
	reqAck.AddCookie(cookie)
	h.ServeHTTP(recAck, reqAck)
	if recAck.Code != http.StatusOK {
		t.Fatalf("ack avant backup attendu 200, reçu %d (%s)", recAck.Code, recAck.Body.String())
	}

	recBkp := httptest.NewRecorder()
	reqBkp := httptest.NewRequest(http.MethodGet, "/api/admin/backup", nil)
	reqBkp.AddCookie(cookie)
	h.ServeHTTP(recBkp, reqBkp)
	if recBkp.Code != http.StatusOK {
		t.Fatalf("backup attendu 200, reçu %d", recBkp.Code)
	}

	// Extraction dans un dossier vierge et redémarrage complet sur les fichiers restaurés
	restoreDir := t.TempDir()
	gzr, err := gzip.NewReader(bytes.NewReader(recBkp.Body.Bytes()))
	if err != nil {
		t.Fatalf("gzip.NewReader: %v", err)
	}
	defer gzr.Close()
	tr := tar.NewReader(gzr)
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatalf("tar.Next: %v", err)
		}
		data, err := io.ReadAll(tr)
		if err != nil {
			t.Fatalf("ReadAll %s: %v", hdr.Name, err)
		}
		if err := os.WriteFile(filepath.Join(restoreDir, filepath.Base(hdr.Name)), data, 0o600); err != nil {
			t.Fatalf("write restored %s: %v", hdr.Name, err)
		}
	}

	restoredCfg, err := config.Charger(filepath.Join(restoreDir, "loupe.yml"))
	if err != nil || restoredCfg.General.Nom != "Loupe Restore" || !restoredCfg.Groupes[0].Sondes[0].StartTLS {
		t.Fatalf("config restaurée invalide: err=%v cfg=%+v", err, restoredCfg)
	}
	restoredStore, err := storage.Ouvrir(filepath.Join(restoreDir, "loupe.db"))
	if err != nil {
		t.Fatalf("storage.Ouvrir restauré: %v", err)
	}
	t.Cleanup(func() { _ = restoredStore.Fermer() })

	restoredH := NouveauHandler(engine.Nouveau(restoredCfg, restoredStore, nil), NouveauBroker(), NouveauBroker(), filepath.Join(restoreDir, "loupe.yml"))
	recInc := httptest.NewRecorder()
	restoredH.ServeHTTP(recInc, httptest.NewRequest(http.MethodGet, "/api/incidents?sonde_id=mail-smtp&jours=7", nil))
	if recInc.Code != http.StatusOK || !strings.Contains(recInc.Body.String(), "migration en cours") {
		t.Fatalf("incident acquitté absent après restauration: %d %s", recInc.Code, recInc.Body.String())
	}
}

func TestContratAPIv1(t *testing.T) {
	h := setupServeurTestV08(t)

	verifierCles := func(path string, cles []string) {
		t.Helper()
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("%s attendu 200, reçu %d", path, rec.Code)
		}
		var obj map[string]any
		if err := json.Unmarshal(rec.Body.Bytes(), &obj); err != nil {
			t.Fatalf("%s JSON invalide: %v", path, err)
		}
		for _, k := range cles {
			if _, ok := obj[k]; !ok {
				t.Fatalf("%s : clé contrat %q absente (%s)", path, k, rec.Body.String())
			}
		}
	}

	recSante := httptest.NewRecorder()
	h.ServeHTTP(recSante, httptest.NewRequest(http.MethodGet, "/sante", nil))
	if recSante.Code != http.StatusOK || strings.TrimSpace(recSante.Body.String()) != "ok" {
		t.Fatalf("/sante attendu 200 'ok', reçu %d %q", recSante.Code, recSante.Body.String())
	}
	verifierCles("/api/etat", []string{"nom", "statut_global", "total_ok", "total_degrade", "total_erreur", "maintenance", "groupes"})
	verifierCles("/api/statut", []string{"titre", "statut_global", "maintenance", "options", "groupes"})
	verifierCles("/api/incidents?limite=5", []string{"incidents", "peut_ack"})
}
