package probe

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/boris22100/loupe/internal/config"
)

func TestCheckTLSEtHTTPAutoSigne(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	hostPort := strings.TrimPrefix(srv.URL, "https://")
	resTLS := Executer(context.Background(), config.Sonde{
		ID:    "tls-local",
		Type:  "tls",
		Cible: hostPort,
	})
	if resTLS.Statut == "" || resTLS.Detail == "" {
		t.Fatalf("checkTLS réponse vide: %+v", resTLS)
	}

	// HTTP sur certificat auto-signé (vérification TLS active par défaut) -> erreur
	resHTTP := Executer(context.Background(), config.Sonde{
		ID:   "http-selfsigned",
		Type: "http",
		URL:  srv.URL,
	})
	if resHTTP.Statut != "erreur" {
		t.Fatalf("HTTPS auto-signé attendu erreur, reçu %q (%s)", resHTTP.Statut, resHTTP.Detail)
	}
}

func TestSystemeFixturesProc(t *testing.T) {
	dir := t.TempDir()

	memFile := filepath.Join(dir, "meminfo")
	_ = os.WriteFile(memFile, []byte("MemTotal:       16384000 kB\nMemAvailable:    8192000 kB\n"), 0o600)
	pct, used, total, err := lireRAM(memFile)
	if err != nil || pct < 49.0 || pct > 51.0 || used <= 0 || total <= 0 {
		t.Fatalf("lireRAM inattendu: pct=%.2f used=%.2f total=%.2f err=%v", pct, used, total, err)
	}

	uptimeFile := filepath.Join(dir, "uptime")
	_ = os.WriteFile(uptimeFile, []byte("90061.42 12345.00\n"), 0o600)
	up, err := lireUptime(uptimeFile)
	if err != nil || up == "" {
		t.Fatalf("lireUptime inattendu: up=%q err=%v", up, err)
	}

	statFile := filepath.Join(dir, "stat")
	_ = os.WriteFile(statFile, []byte("cpu  100 20 30 850 0 0 0 0\n"), 0o600)
	idle, tot, err := lireStatCPU(statFile)
	if err != nil || idle != 850 || tot != 1000 {
		t.Fatalf("lireStatCPU inattendu: idle=%d tot=%d err=%v", idle, tot, err)
	}

	dPct, _, dTot, err := lireDisque(dir)
	if err != nil || dTot <= 0 || dPct < 0 || dPct > 100 {
		t.Fatalf("lireDisque inattendu: pct=%.2f tot=%.2f err=%v", dPct, dTot, err)
	}
}

func TestTransportsSansKeepAlive(t *testing.T) {
	if !probeHTTPTransport.DisableKeepAlives {
		t.Fatalf("probeHTTPTransport doit avoir DisableKeepAlives=true pour éviter les fuites de sockets")
	}
	c := dockerClient("/var/run/docker.sock")
	tr, ok := c.Transport.(*http.Transport)
	if !ok || !tr.DisableKeepAlives {
		t.Fatalf("dockerClient doit avoir DisableKeepAlives=true pour éviter les fuites de sockets Unix")
	}
}

func TestReseauNetDevFixtures(t *testing.T) {
	dir := t.TempDir()
	netDir := filepath.Join(dir, "1", "net")
	_ = os.MkdirAll(netDir, 0o755)
	devFile := filepath.Join(netDir, "dev")
	_ = os.WriteFile(devFile, []byte("Inter-|   Receive |  Transmit\n face |bytes packets errs drop fifo frame compressed multicast|bytes packets\n    lo: 999999 10 0 0 0 0 0 0 999999 10\n  br-1: 888888 10 0 0 0 0 0 0 888888 10\n enx01: 100000 10 0 0 0 0 0 0 50000 10\n"), 0o600)

	rx, tx, err := lireOctetsReseau(dir)
	if err != nil || rx != 100000 || tx != 50000 {
		t.Fatalf("lireOctetsReseau attendu 100000/50000, reçu %d/%d (err=%v)", rx, tx, err)
	}
	if got := formaterDebitPaire(697*1024, 54*1024); got != "↓ 697 · ↑ 54 Ko/s" {
		t.Fatalf("formaterDebitPaire même unité inattendu: %q", got)
	}
	if got := formaterDebitPaire(2*1024*1024, 54*1024); got != "↓ 2.0 Mo/s · ↑ 54 Ko/s" {
		t.Fatalf("formaterDebitPaire unités mixtes inattendu: %q", got)
	}
	if formaterDebit(500) != "500 o/s" || formaterDebit(2048) != "2 Ko/s" || formaterDebit(2*1024*1024) != "2.0 Mo/s" {
		t.Fatalf("formaterDebit inattendu")
	}
}
