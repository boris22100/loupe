package storage

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestStorageWALHistoriquePurgeEtRelevesDepuis(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "loupe.db")
	s, err := Ouvrir(dbPath)
	if err != nil {
		t.Fatalf("Ouvrir: %v", err)
	}
	defer s.Fermer()

	// 1. Vérifier le mode WAL
	var mode string
	if err := s.db.QueryRow("PRAGMA journal_mode;").Scan(&mode); err != nil {
		t.Fatalf("PRAGMA journal_mode: %v", err)
	}
	if !strings.EqualFold(mode, "wal") {
		t.Fatalf("journal_mode attendu wal, reçu %q", mode)
	}

	// 2. Insérer des relevés (un ancien hors fenêtre 24h, deux récents)
	now := time.Now().Truncate(time.Second)
	releves := []Releve{
		{SondeID: "web-1", Statut: "erreur", LatenceMs: 500, Detail: "timeout", Date: now.Add(-10 * 24 * time.Hour)},
		{SondeID: "web-1", Statut: "degrade", LatenceMs: 120, Detail: "lent", Date: now.Add(-2 * time.Hour)},
		{SondeID: "web-1", Statut: "ok", LatenceMs: 18, Detail: "200 OK", Date: now.Add(-1 * time.Minute)},
	}
	for _, r := range releves {
		if err := s.Enregistrer(r); err != nil {
			t.Fatalf("Enregistrer: %v", err)
		}
	}

	// 3. Historique doit renvoyer du plus ancien au plus récent
	hist, err := s.Historique("web-1", 10)
	if err != nil {
		t.Fatalf("Historique: %v", err)
	}
	if len(hist) != 3 || hist[0] != "erreur" || hist[1] != "degrade" || hist[2] != "ok" {
		t.Fatalf("Historique inattendu : %v", hist)
	}

	// 4. RelevesDepuis (fenêtre 24h) ne doit renvoyer que les 2 relevés récents
	pts, err := s.RelevesDepuis(context.Background(), "web-1", now.Add(-24*time.Hour))
	if err != nil {
		t.Fatalf("RelevesDepuis: %v", err)
	}
	if len(pts) != 2 {
		t.Fatalf("RelevesDepuis attendu 2 points, reçu %d", len(pts))
	}
	if pts[0].Statut != "degrade" || pts[1].Statut != "ok" {
		t.Fatalf("ordre RelevesDepuis inattendu : %+v", pts)
	}

	// 5. Purger(7) doit supprimer uniquement le relevé vieux de 10 jours
	if err := s.Purger(7); err != nil {
		t.Fatalf("Purger: %v", err)
	}
	histApres, err := s.Historique("web-1", 10)
	if err != nil {
		t.Fatalf("Historique après purge: %v", err)
	}
	if len(histApres) != 2 || histApres[0] != "degrade" || histApres[1] != "ok" {
		t.Fatalf("Historique après purge inattendu : %v", histApres)
	}
}

func TestStorageSessionsCycleComplet(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "sessions.db")
	s, err := Ouvrir(dbPath)
	if err != nil {
		t.Fatalf("Ouvrir: %v", err)
	}
	defer s.Fermer()

	now := time.Now().Truncate(time.Second)
	if err := s.EnregistrerSession("hash-valide", "boris", now.Add(time.Hour)); err != nil {
		t.Fatalf("EnregistrerSession valide: %v", err)
	}
	if err := s.EnregistrerSession("hash-expire", "boris", now.Add(-time.Minute)); err != nil {
		t.Fatalf("EnregistrerSession expire: %v", err)
	}

	user, ok, err := s.LireSession("hash-valide", now)
	if err != nil || !ok || user != "boris" {
		t.Fatalf("LireSession valide échoué : user=%q ok=%v err=%v", user, ok, err)
	}

	if _, ok, err := s.LireSession("hash-expire", now); err != nil || ok {
		t.Fatalf("session expirée acceptée : ok=%v err=%v", ok, err)
	}

	if err := s.SupprimerSession("hash-valide"); err != nil {
		t.Fatalf("SupprimerSession: %v", err)
	}
	if _, ok, _ := s.LireSession("hash-valide", now); ok {
		t.Fatal("session toujours présente après suppression")
	}
}
