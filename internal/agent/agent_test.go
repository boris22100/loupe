package agent

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestRegistreCycleDeVie(t *testing.T) {
	reg := NouveauRegistre()
	rep := RapportAgent{
		AgentID:   "srv-test",
		Hostname:  "srv-test.home.arpa",
		Version:   "0.8.2",
		CPUPct:    12.5,
		RAMPct:    42.0,
		DisquePct: 33.1,
	}
	t0 := time.Unix(1765000000, 0)
	reg.EnregistrerA(rep, t0)

	e, ok := reg.Dernier("srv-test")
	if !ok || e.Rapport.Hostname != "srv-test.home.arpa" || !e.RecuLe.Equal(t0) {
		t.Fatalf("Dernier inattendu : ok=%v e=%+v", ok, e)
	}
	if len(reg.Lister()) != 1 {
		t.Fatalf("Lister attendu 1 entrée, reçu %d", len(reg.Lister()))
	}
	reg.Vider()
	if _, ok := reg.Dernier("srv-test"); ok {
		t.Fatalf("registre devrait être vide après Vider()")
	}
}

func TestLireMaxTempHwmon(t *testing.T) {
	dir := t.TempDir()
	_ = os.WriteFile(filepath.Join(dir, "temp1_input"), []byte("47500\n"), 0o600)
	_ = os.WriteFile(filepath.Join(dir, "temp2_input"), []byte("53200\n"), 0o600)

	maxT, ok := lireMaxTempHwmon(dir)
	if !ok || maxT < 53.0 || maxT > 53.5 {
		t.Fatalf("température max attendue ~53.2, reçu %.2f (ok=%v)", maxT, ok)
	}
}
