package probe

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/boris22100/loupe/internal/agent"
	"github.com/boris22100/loupe/internal/config"
)

func TestExecuterSondeTCP(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("net.Listen: %v", err)
	}
	defer ln.Close()
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			_ = c.Close()
		}
	}()

	res := Executer(context.Background(), config.Sonde{ID: "tcp-ok", Type: "tcp", Cible: ln.Addr().String()})
	if res.Statut != "ok" {
		t.Fatalf("TCP attendu ok, reçu %q (%s)", res.Statut, res.Detail)
	}

	_ = ln.Close()
	resKO := Executer(context.Background(), config.Sonde{ID: "tcp-ko", Type: "tcp", Cible: ln.Addr().String()})
	if resKO.Statut != "erreur" {
		t.Fatalf("TCP fermé attendu erreur, reçu %q", resKO.Statut)
	}
}

func TestExecuterSondeHTTPErreur(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer srv.Close()

	res := Executer(context.Background(), config.Sonde{ID: "http-503", Type: "http", URL: srv.URL})
	if res.Statut != "erreur" {
		t.Fatalf("HTTP 503 attendu erreur, reçu %q (%s)", res.Statut, res.Detail)
	}
}

func TestExecuterSondeAdGuard(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/control/stats" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"num_dns_queries":1000,"num_blocked_filtering":250,"avg_processing_time":0.0042}`))
	}))
	defer srv.Close()

	res := Executer(context.Background(), config.Sonde{ID: "adg-1", Type: "adguard", URL: srv.URL})
	if res.Statut != "ok" {
		t.Fatalf("AdGuard attendu ok, reçu %q (%s)", res.Statut, res.Detail)
	}
}

func TestExecuterSondeAgentEtExpiration(t *testing.T) {
	agent.RegistreGlobal.Vider()
	defer agent.RegistreGlobal.Vider()

	agent.RegistreGlobal.EnregistrerA(agent.RapportAgent{
		AgentID:   "node-1",
		Hostname:  "node-1",
		Version:   "0.8.2",
		UptimeSec: 3600,
		CPUPct:    15,
		RAMPct:    40,
		DisquePct: 50,
	}, time.Now())

	res := Executer(context.Background(), config.Sonde{ID: "ag-1", Type: "agent", AgentID: "node-1"})
	if res.Statut != "ok" {
		t.Fatalf("Agent actif attendu ok, reçu %q (%s)", res.Statut, res.Detail)
	}

	agent.RegistreGlobal.EnregistrerA(agent.RapportAgent{AgentID: "node-old"}, time.Now().Add(-10*time.Minute))
	resExp := Executer(context.Background(), config.Sonde{ID: "ag-2", Type: "agent", AgentID: "node-old"})
	if resExp.Statut != "erreur" {
		t.Fatalf("Agent expiré attendu erreur, reçu %q (%s)", resExp.Statut, resExp.Detail)
	}
}

func TestAnalyserBlueprintPangolinEtHelpers(t *testing.T) {
	yamlBP := []byte(`
proxy-resources:
  app1:
    name: Mon App
    full-domain: app.example.org
    protocol: http
    sso: true
    targets:
      - site: srv1
        hostname: 127.0.0.1
        port: 8080
        method: http
`)
	bp, err := AnalyserBlueprintPangolin(yamlBP)
	if err != nil || bp == nil {
		t.Fatalf("AnalyserBlueprintPangolin: err=%v bp=%+v", err, bp)
	}
	if _, err := AnalyserBlueprintPangolin([]byte(":::invalide")); err == nil {
		t.Fatalf("YAML invalide aurait dû retourner une erreur")
	}

	if !strings.Contains(formaterUptime(26*time.Hour), "1 j") {
		t.Fatalf("formaterUptime inattendu: %s", formaterUptime(26*time.Hour))
	}
	if fmtDureeCourte(90) == "" || cibleCourte("https://app.example.org:8443/path") == "" {
		t.Fatalf("helpers de formatage vides")
	}

	f := filepath.Join(t.TempDir(), "temp1_input")
	_ = os.WriteFile(f, []byte("45500\n"), 0o600)
	if v, ok := lireMillidegres(f); !ok || v < 45.4 || v > 45.6 {
		t.Fatalf("lireMillidegres inattendu: %.2f ok=%v", v, ok)
	}
}
