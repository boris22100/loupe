package server

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"strconv"
	"testing"
	"time"

	"github.com/boris22100/loupe/internal/agent"
	"github.com/boris22100/loupe/internal/config"
	"github.com/boris22100/loupe/internal/engine"
	"github.com/boris22100/loupe/internal/probe"
	"github.com/boris22100/loupe/internal/storage"
)

func TestAgentPushAuthIsolationEtSeuils(t *testing.T) {
	agent.RegistreGlobal.Vider()
	t.Cleanup(agent.RegistreGlobal.Vider)

	t.Setenv("LOUPE_STATUT_HOST", "statut.example.org")
	t.Setenv("TEST_AGENT_SECRET", "secret-agent-pidns-0123456789")

	tmp := t.TempDir()
	cfgPath := filepath.Join(tmp, "loupe.yml")
	dbPath := filepath.Join(tmp, "loupe.db")

	yamlCfg := `general:
  nom: "Loupe Agent Test"
  intervalle: 30s
groupes:
  - nom: "NOEUDS"
    sondes:
      - nom: "Raspberry Pi pidns"
        type: agent
        agent_id: "pidns"
        agent_secret: "${TEST_AGENT_SECRET}"
        delai_expiration: 60
        seuil_cpu: 80
        seuil_ram: 85
        seuil_disque: 85
        seuil_temp_cpu: 70
        seuil_nvme: 60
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
	h := NouveauHandler(moteur, NouveauBroker(), NouveauBroker(), cfgPath)

	payload := `{"agent_id":"pidns","hostname":"pidns","cpu_pct":18.5,"ram_pct":32.0,"disque_pct":44.0,"temp_cpu":47.2,"docker_present":true,"docker_actifs":4,"docker_total":4,"uptime_sec":90000}`

	// 1. Push sans secret -> 401
	reqNoAuth := httptest.NewRequest(http.MethodPost, "https://loupe.example.org/api/agent/push", strings.NewReader(payload))
	reqNoAuth.Header.Set("X-Agent-Id", "pidns")
	recNoAuth := httptest.NewRecorder()
	h.ServeHTTP(recNoAuth, reqNoAuth)
	if recNoAuth.Code != http.StatusUnauthorized {
		t.Fatalf("push sans secret attendu 401, reçu %d", recNoAuth.Code)
	}

	// 2. Push avec mauvais secret -> 401
	reqBad := httptest.NewRequest(http.MethodPost, "https://loupe.example.org/api/agent/push", strings.NewReader(payload))
	reqBad.Header.Set("X-Agent-Id", "pidns")
	reqBad.Header.Set("Authorization", "Bearer mauvais-secret")
	recBad := httptest.NewRecorder()
	h.ServeHTTP(recBad, reqBad)
	if recBad.Code != http.StatusUnauthorized {
		t.Fatalf("push mauvais secret attendu 401, reçu %d", recBad.Code)
	}

	// 3. Push sur domaine public LOUPE_STATUT_HOST -> 404
	reqPub := httptest.NewRequest(http.MethodPost, "https://statut.example.org/api/agent/push", strings.NewReader(payload))
	reqPub.Header.Set("X-Agent-Id", "pidns")
	reqPub.Header.Set("Authorization", "Bearer secret-agent-pidns-0123456789")
	recPub := httptest.NewRecorder()
	h.ServeHTTP(recPub, reqPub)
	if recPub.Code != http.StatusNotFound {
		t.Fatalf("push sur LOUPE_STATUT_HOST attendu 404, reçu %d", recPub.Code)
	}

	// 3b. Ancien mode Bearer (0.7.x) refusé -> 401
	reqLegacy := httptest.NewRequest(http.MethodPost, "https://loupe.example.org/api/agent/push", strings.NewReader(payload))
	reqLegacy.Header.Set("X-Agent-Id", "pidns")
	reqLegacy.Header.Set("Authorization", "Bearer secret-agent-pidns-0123456789")
	recLegacy := httptest.NewRecorder()
	h.ServeHTTP(recLegacy, reqLegacy)
	if recLegacy.Code != http.StatusUnauthorized {
		t.Fatalf("push Bearer legacy attendu 401, reçu %d", recLegacy.Code)
	}

	// 4. Push HMAC valide -> 200 et sonde OK
	ts := time.Now().Unix()
	reqOK := httptest.NewRequest(http.MethodPost, "https://loupe.example.org/api/agent/push", strings.NewReader(payload))
	reqOK.Header.Set("X-Agent-Id", "pidns")
	reqOK.Header.Set("X-Agent-Timestamp", strconv.FormatInt(ts, 10))
	reqOK.Header.Set("X-Agent-Signature", agent.SignerRequete("secret-agent-pidns-0123456789", ts, []byte(payload)))
	recOK := httptest.NewRecorder()
	h.ServeHTTP(recOK, reqOK)
	if recOK.Code != http.StatusOK {
		t.Fatalf("push valide attendu 200, reçu %d (%s)", recOK.Code, recOK.Body.String())
	}

	sonde := cfg.Groupes[0].Sondes[0]
	res := probe.Executer(context.Background(), sonde)
	if res.Statut != "ok" || !strings.Contains(res.Detail, "pidns") || !strings.Contains(res.Detail, "47°C") {
		t.Fatalf("sonde agent attendue ok avec détails pidns, reçu : %+v", res)
	}

	// 5. Température critique (+10°C au-dessus du seuil 70°C) -> erreur
	agent.RegistreGlobal.Enregistrer(agent.RapportAgent{AgentID: "pidns", Hostname: "pidns", CPUPct: 20, RAMPct: 30, DisquePct: 40, TempCPU: 82})
	if resCrit := probe.Executer(context.Background(), sonde); resCrit.Statut != "erreur" {
		t.Fatalf("température critique attendue erreur, reçu : %+v", resCrit)
	}

	// 6. Expiration battement (> 60 s) -> erreur hors ligne
	agent.RegistreGlobal.EnregistrerA(agent.RapportAgent{AgentID: "pidns", Hostname: "pidns"}, time.Now().Add(-120*time.Second))
	if resExp := probe.Executer(context.Background(), sonde); resExp.Statut != "erreur" || resExp.Valeur != "Hors ligne" {
		t.Fatalf("agent expiré attendu Hors ligne, reçu : %+v", resExp)
	}
}
