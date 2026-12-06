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
