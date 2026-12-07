package agent

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestTamponRapportsFIFOEtRejeu(t *testing.T) {
	tmp := NouveauTampon(3)
	tmp.Ajouter(RapportAgent{AgentID: "a", DateUnix: 1})
	tmp.Ajouter(RapportAgent{AgentID: "a", DateUnix: 2})
	tmp.Ajouter(RapportAgent{AgentID: "a", DateUnix: 3})
	tmp.Ajouter(RapportAgent{AgentID: "a", DateUnix: 4}) // évince DateUnix=1

	if tmp.Len() != 3 {
		t.Fatalf("longueur attendue 3, reçu %d", tmp.Len())
	}

	var vus []int64
	// Échoue au 2e élément -> doit garder 3 et 4
	n := tmp.ViderAvec(func(r RapportAgent) error {
		if r.DateUnix == 3 {
			return errors.New("réseau HS")
		}
		vus = append(vus, r.DateUnix)
		return nil
	})
	if n != 1 || len(vus) != 1 || vus[0] != 2 || tmp.Len() != 2 {
		t.Fatalf("vidage partiel inattendu: n=%d vus=%v restant=%d", n, vus, tmp.Len())
	}

	// Reprise réseau -> vide les 2 restants dans l'ordre
	n = tmp.ViderAvec(func(r RapportAgent) error {
		vus = append(vus, r.DateUnix)
		return nil
	})
	if n != 2 || tmp.Len() != 0 || len(vus) != 3 || vus[1] != 3 || vus[2] != 4 {
		t.Fatalf("vidage complet inattendu: n=%d vus=%v restant=%d", n, vus, tmp.Len())
	}
}

func TestVerifierProcessusProcComm(t *testing.T) {
	procDir := t.TempDir()
	for pid, comm := range map[string]string{"101": "stalwart-mail\n", "202": "nginx\n"} {
		d := filepath.Join(procDir, pid)
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatalf("mkdir: %v", err)
		}
		if err := os.WriteFile(filepath.Join(d, "comm"), []byte(comm), 0o644); err != nil {
			t.Fatalf("write comm: %v", err)
		}
	}

	liste := parseListeProcessus(" stalwart-mail, nginx , postgres , nginx ")
	res := verifierProcessus(procDir, liste)
	if !res["stalwart-mail"] || !res["nginx"] || res["postgres"] {
		t.Fatalf("résultat processus inattendu: %+v", res)
	}
}
