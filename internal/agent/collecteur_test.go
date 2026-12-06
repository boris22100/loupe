package agent

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestChoisirChemin(t *testing.T) {
	t.Setenv("TEST_LOUPE_PATH", "/custom/proc")
	if got := choisirChemin("TEST_LOUPE_PATH", "/host/proc", "/proc"); got != "/custom/proc" {
		t.Fatalf("choisirChemin env attendu /custom/proc, reçu %q", got)
	}
	t.Setenv("TEST_LOUPE_PATH", "")
	dir := t.TempDir()
	if got := choisirChemin("TEST_LOUPE_PATH", dir, "/fallback"); got != dir {
		t.Fatalf("choisirChemin conteneur attendu %q, reçu %q", dir, got)
	}
	if got := choisirChemin("TEST_LOUPE_PATH", "/chemin/inexistant/loupe", "/fallback"); got != "/fallback" {
		t.Fatalf("choisirChemin fallback attendu /fallback, reçu %q", got)
	}
}

func TestCollecteurFixtures(t *testing.T) {
	root := t.TempDir()
	procDir := filepath.Join(root, "proc")
	sysDir := filepath.Join(root, "sys")
	hwmonDir := filepath.Join(sysDir, "class", "hwmon", "hwmon0")
	_ = os.MkdirAll(procDir, 0o755)
	_ = os.MkdirAll(hwmonDir, 0o755)

	// Fixtures /proc
	_ = os.WriteFile(filepath.Join(procDir, "stat"), []byte("cpu  100 0 50 850 0 0 0 0\n"), 0o600)
	_ = os.WriteFile(filepath.Join(procDir, "meminfo"), []byte("MemTotal:       8000000 kB\nMemAvailable:   2000000 kB\n"), 0o600)
	_ = os.WriteFile(filepath.Join(procDir, "uptime"), []byte("3661.50 1200.00\n"), 0o600)

	// Fixture /sys hwmon (coretemp)
	_ = os.WriteFile(filepath.Join(hwmonDir, "name"), []byte("coretemp\n"), 0o600)
	_ = os.WriteFile(filepath.Join(hwmonDir, "temp1_input"), []byte("52000\n"), 0o600)

	c := &collecteur{
		agentID:   "node-fixture",
		procDir:   procDir,
		sysDir:    sysDir,
		rootfsDir: root,
	}

	// 1re lecture CPU (initialise prevTotal/prevIdle) puis 2e lecture (delta 50% actif)
	_ = c.cpuPct()
	_ = os.WriteFile(filepath.Join(procDir, "stat"), []byte("cpu  150 0 50 900 0 0 0 0\n"), 0o600)
	cpu := c.cpuPct()
	if cpu < 45.0 || cpu > 55.0 {
		t.Fatalf("cpuPct attendu ~50%%, reçu %.2f", cpu)
	}

	ram := c.ramPct()
	if ram < 74.0 || ram > 76.0 {
		t.Fatalf("ramPct attendu ~75%%, reçu %.2f", ram)
	}

	if up := c.uptimeSec(); up != 3661 {
		t.Fatalf("uptimeSec attendu 3661, reçu %d", up)
	}

	if d := c.disquePct(); d < 0 || d > 100 {
		t.Fatalf("disquePct hors bornes: %.2f", d)
	}

	rep := c.collecter(context.Background())
	if rep.AgentID != "node-fixture" || rep.UptimeSec != 3661 || rep.RAMPct < 74.0 {
		t.Fatalf("RapportAgent inattendu: %+v", rep)
	}
}
