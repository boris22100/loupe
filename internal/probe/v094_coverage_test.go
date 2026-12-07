package probe

import (
	"context"
	"encoding/binary"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/boris22100/loupe/internal/config"
)

func TestCheckPangolinComplet(t *testing.T) {
	extOK := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer extOK.Close()

	extSSO := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Location", "https://sso.example.org/login")
		w.WriteHeader(http.StatusFound)
	}))
	defer extSSO.Close()

	extErr := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadGateway)
	}))
	defer extErr.Close()

	intOK := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer intOK.Close()

	intErr := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer intErr.Close()

	tcpLn, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen tcp: %v", err)
	}
	defer tcpLn.Close()
	go func() {
		for {
			c, err := tcpLn.Accept()
			if err != nil {
				return
			}
			_ = c.Close()
		}
	}()

	// Vide -> erreur
	if res := Executer(context.Background(), config.Sonde{Type: "pangolin"}); res.Statut != "erreur" {
		t.Fatalf("pangolin vide attendu erreur, reçu %+v", res)
	}
	// Externe OK + interne OK -> ok
	if res := Executer(context.Background(), config.Sonde{Type: "pangolin", URL: extOK.URL, CibleInterne: intOK.URL}); res.Statut != "ok" {
		t.Fatalf("pangolin OK+OK attendu ok, reçu %+v", res)
	}
	// Externe SSO 302 + interne OK -> ok
	if res := Executer(context.Background(), config.Sonde{Type: "pangolin", URL: extSSO.URL, CibleInterne: intOK.URL, SSOActif: true}); res.Statut != "ok" {
		t.Fatalf("pangolin SSO+OK attendu ok, reçu %+v", res)
	}
	// Externe OK + interne KO (sans SSO -> degrade, avec SSO -> erreur)
	if res := Executer(context.Background(), config.Sonde{Type: "pangolin", URL: extOK.URL, CibleInterne: intErr.URL}); res.Statut != "degrade" {
		t.Fatalf("pangolin OK+KO sans SSO attendu degrade, reçu %+v", res)
	}
	if res := Executer(context.Background(), config.Sonde{Type: "pangolin", URL: extSSO.URL, CibleInterne: intErr.URL, SSOActif: true}); res.Statut != "erreur" {
		t.Fatalf("pangolin SSO+KO attendu erreur, reçu %+v", res)
	}
	// Externe KO + interne OK -> erreur
	if res := Executer(context.Background(), config.Sonde{Type: "pangolin", URL: extErr.URL, CibleInterne: intOK.URL}); res.Statut != "erreur" {
		t.Fatalf("pangolin KO+OK attendu erreur, reçu %+v", res)
	}
	// Interne TCP seul -> ok
	if res := Executer(context.Background(), config.Sonde{Type: "pangolin", CibleInterne: tcpLn.Addr().String()}); res.Statut != "ok" {
		t.Fatalf("pangolin interne TCP attendu ok, reçu %+v", res)
	}
	// Externe seul -> ok
	if res := Executer(context.Background(), config.Sonde{Type: "pangolin", URL: extOK.URL}); res.Statut != "ok" {
		t.Fatalf("pangolin externe seul attendu ok, reçu %+v", res)
	}
}

func TestCheckDockerEtConteneurUnixSocket(t *testing.T) {
	sock := filepath.Join(t.TempDir(), "docker.sock")
	ln, err := net.Listen("unix", sock)
	if err != nil {
		t.Fatalf("listen unix: %v", err)
	}
	defer ln.Close()

	mux := http.NewServeMux()
	mux.HandleFunc("/containers/json", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`[{"Names":["/nextcloud"],"State":"running"},{"Names":["/backup-job"],"State":"exited"}]`))
	})
	mux.HandleFunc("/containers/nextcloud/json", func(w http.ResponseWriter, r *http.Request) {
		started := time.Now().Add(-2 * time.Hour).UTC().Format(time.RFC3339Nano)
		_, _ = fmt.Fprintf(w, `{"RestartCount":0,"State":{"Status":"running","Running":true,"StartedAt":"%s","Health":{"Status":"healthy"}}}`, started)
	})
	mux.HandleFunc("/containers/malade/json", func(w http.ResponseWriter, r *http.Request) {
		started := time.Now().Add(-10 * time.Minute).UTC().Format(time.RFC3339Nano)
		_, _ = fmt.Fprintf(w, `{"RestartCount":2,"State":{"Status":"running","Running":true,"StartedAt":"%s","Health":{"Status":"unhealthy"}}}`, started)
	})
	mux.HandleFunc("/containers/arrete/json", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"RestartCount":1,"State":{"Status":"exited","Running":false,"ExitCode":137}}`))
	})
	mux.HandleFunc("/containers/absent/json", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	})
	srv := &http.Server{Handler: mux}
	go func() { _ = srv.Serve(ln) }()
	defer srv.Close()

	// Docker global : 1/2 -> degrade, puis avec ignorer backup-job -> ok
	if res := Executer(context.Background(), config.Sonde{Type: "docker", Socket: sock}); res.Statut != "degrade" || res.Valeur != "1/2" {
		t.Fatalf("docker 1/2 attendu degrade, reçu %+v", res)
	}
	if res := Executer(context.Background(), config.Sonde{Type: "docker", Socket: sock, Ignorer: []string{"backup-job"}}); res.Statut != "ok" || res.Valeur != "1/1" {
		t.Fatalf("docker avec ignorer attendu ok 1/1, reçu %+v", res)
	}
	if res := Executer(context.Background(), config.Sonde{Type: "docker", Socket: sock + ".absent"}); res.Statut != "erreur" {
		t.Fatalf("docker socket absent attendu erreur, reçu %+v", res)
	}

	// Docker conteneur précis
	if res := Executer(context.Background(), config.Sonde{Type: "docker_conteneur", Socket: sock, Conteneur: "nextcloud"}); res.Statut != "ok" {
		t.Fatalf("conteneur healthy attendu ok, reçu %+v", res)
	}
	if res := Executer(context.Background(), config.Sonde{Type: "docker_conteneur", Socket: sock, Conteneur: "malade"}); res.Statut == "ok" {
		t.Fatalf("conteneur unhealthy ne doit pas être ok: %+v", res)
	}
	if res := Executer(context.Background(), config.Sonde{Type: "docker_conteneur", Socket: sock, Conteneur: "arrete"}); res.Statut != "erreur" {
		t.Fatalf("conteneur arrêté attendu erreur, reçu %+v", res)
	}
	if res := Executer(context.Background(), config.Sonde{Type: "docker_conteneur", Socket: sock, Conteneur: "absent"}); res.Statut != "erreur" {
		t.Fatalf("conteneur 404 attendu erreur, reçu %+v", res)
	}
	if res := Executer(context.Background(), config.Sonde{Type: "docker_conteneur", Socket: sock}); res.Statut != "erreur" {
		t.Fatalf("conteneur sans nom attendu erreur, reçu %+v", res)
	}
}

func TestCheckSystemeEtTemperatureFauxProcSys(t *testing.T) {
	// Faux /proc pour checkSysteme + debitReseauHote
	procDir := t.TempDir()
	_ = os.WriteFile(filepath.Join(procDir, "stat"), []byte("cpu  1000 100 500 8400 0 0 0 0 0 0\n"), 0o644)
	_ = os.WriteFile(filepath.Join(procDir, "meminfo"), []byte("MemTotal:       16384000 kB\nMemFree:         4000000 kB\nMemAvailable:   12000000 kB\n"), 0o644)
	_ = os.WriteFile(filepath.Join(procDir, "uptime"), []byte("90061.50 172000.00\n"), 0o644)
	_ = os.MkdirAll(filepath.Join(procDir, "net"), 0o755)
	netDev := "Inter-|   Receive |  Transmit\n face |bytes packets errs drop fifo frame compressed multicast|bytes packets errs drop fifo colls carrier compressed\n  eth0: 500000 100 0 0 0 0 0 0 250000 50 0 0 0 0 0 0\n"
	_ = os.WriteFile(filepath.Join(procDir, "net", "dev"), []byte(netDev), 0o644)

	sSys := config.Sonde{Type: "systeme", CheminProc: procDir, CheminDisque: t.TempDir(), SeuilCPU: 95, SeuilRAM: 95, SeuilDisque: 99}
	res1 := Executer(context.Background(), sSys)
	if res1.Statut == "erreur" || !strings.Contains(res1.Detail, "CPU") {
		t.Fatalf("checkSysteme 1 inattendu: %+v", res1)
	}
	// 2e passage avec compteurs réseau incrémentés -> couvre le delta debitReseauHote
	netDev2 := "Inter-|   Receive |  Transmit\n face |bytes packets errs drop fifo frame compressed multicast|bytes packets errs drop fifo colls carrier compressed\n  eth0: 900000 150 0 0 0 0 0 0 450000 80 0 0 0 0 0 0\n"
	_ = os.WriteFile(filepath.Join(procDir, "net", "dev"), []byte(netDev2), 0o644)
	res2 := Executer(context.Background(), sSys)
	if res2.Statut == "erreur" {
		t.Fatalf("checkSysteme 2 inattendu: %+v", res2)
	}
	if resErr := Executer(context.Background(), config.Sonde{Type: "systeme", CheminProc: filepath.Join(procDir, "inexistant")}); resErr.Statut != "erreur" {
		t.Fatalf("checkSysteme proc absent attendu erreur, reçu %+v", resErr)
	}

	// Faux /sys/class/hwmon pour checkTemperature (OK + critique)
	sysDir := t.TempDir()
	h0 := filepath.Join(sysDir, "class", "hwmon", "hwmon0")
	h1 := filepath.Join(sysDir, "class", "hwmon", "hwmon1")
	_ = os.MkdirAll(h0, 0o755)
	_ = os.MkdirAll(h1, 0o755)
	_ = os.WriteFile(filepath.Join(h0, "name"), []byte("coretemp\n"), 0o644)
	_ = os.WriteFile(filepath.Join(h0, "temp1_label"), []byte("Package id 0\n"), 0o644)
	_ = os.WriteFile(filepath.Join(h0, "temp1_input"), []byte("52000\n"), 0o644)
	_ = os.WriteFile(filepath.Join(h1, "name"), []byte("nvme\n"), 0o644)
	_ = os.WriteFile(filepath.Join(h1, "temp1_input"), []byte("41000\n"), 0o644)

	if res := Executer(context.Background(), config.Sonde{Type: "temperature", CheminSys: sysDir, SeuilCPU: 80, SeuilNVMe: 65}); res.Statut != "ok" || !strings.Contains(res.Detail, "52") {
		t.Fatalf("checkTemperature hwmon OK inattendu: %+v", res)
	}
	_ = os.WriteFile(filepath.Join(h0, "temp1_input"), []byte("95000\n"), 0o644)
	if res := Executer(context.Background(), config.Sonde{Type: "temperature", CheminSys: sysDir, SeuilCPU: 80, SeuilNVMe: 65}); res.Statut != "erreur" {
		t.Fatalf("checkTemperature 95°C attendu erreur, reçu %+v", res)
	}

	// Fallback /sys/class/thermal/thermal_zone0
	sysTh := t.TempDir()
	tz := filepath.Join(sysTh, "class", "thermal", "thermal_zone0")
	_ = os.MkdirAll(tz, 0o755)
	_ = os.WriteFile(filepath.Join(tz, "type"), []byte("x86_pkg_temp\n"), 0o644)
	_ = os.WriteFile(filepath.Join(tz, "temp"), []byte("54000\n"), 0o644)
	if res := Executer(context.Background(), config.Sonde{Type: "temperature", CheminSys: sysTh, SeuilCPU: 80}); res.Statut != "ok" {
		t.Fatalf("checkTemperature thermal_zone attendu ok, reçu %+v", res)
	}
}

func TestCheckDNSLocalUDP(t *testing.T) {
	pc, err := net.ListenPacket("udp4", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen udp: %v", err)
	}
	defer pc.Close()

	go func() {
		buf := make([]byte, 512)
		for {
			n, addr, err := pc.ReadFrom(buf)
			if err != nil || n < 17 {
				return
			}
			// Trouver la fin de la section Question (QNAME + QTYPE + QCLASS)
			idx := 12
			for idx < n && buf[idx] != 0 {
				idx += int(buf[idx]) + 1
			}
			if idx+5 > n {
				continue
			}
			qtype := binary.BigEndian.Uint16(buf[idx+1 : idx+3])
			qEnd := idx + 5

			resp := make([]byte, 0, qEnd+16)
			resp = append(resp, buf[0], buf[1], 0x81, 0x80, 0x00, 0x01)
			if qtype == 1 { // A record
				resp = append(resp, 0x00, 0x01, 0x00, 0x00, 0x00, 0x00)
				resp = append(resp, buf[12:qEnd]...)
				resp = append(resp, 0xc0, 0x0c, 0x00, 0x01, 0x00, 0x01, 0x00, 0x00, 0x00, 0x3c, 0x00, 0x04, 192, 0, 2, 10)
			} else { // AAAA -> NODATA
				resp = append(resp, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00)
				resp = append(resp, buf[12:qEnd]...)
			}
			_, _ = pc.WriteTo(resp, addr)
		}
	}()

	res := Executer(context.Background(), config.Sonde{
		Type:    "dns",
		Serveur: pc.LocalAddr().String(),
		Domaine: "loupe.local",
	})
	if res.Statut != "ok" || !strings.Contains(res.Detail, "192.0.2.10") {
		t.Fatalf("checkDNS local attendu ok (192.0.2.10), reçu %+v", res)
	}

	ctxKO, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	if resKO := Executer(ctxKO, config.Sonde{Type: "dns", Serveur: "127.0.0.1:1", Domaine: "loupe.local"}); resKO.Statut != "erreur" {
		t.Fatalf("checkDNS KO attendu erreur, reçu %+v", resKO)
	}
}
