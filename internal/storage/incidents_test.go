package storage

import (
	"context"
	"path/filepath"
	"testing"
	"time"
)

func TestStorageCycleDeVieIncident(t *testing.T) {
	s, err := Ouvrir(filepath.Join(t.TempDir(), "incidents.db"))
	if err != nil {
		t.Fatalf("Ouvrir: %v", err)
	}
	defer s.Fermer()

	t0 := time.Unix(1765000000, 0)
	if err := s.SuivreIncident("web-1", "Site Web", "Prod", "degrade", "latence 1200ms", t0); err != nil {
		t.Fatalf("SuivreIncident degrade: %v", err)
	}
	if err := s.SuivreIncident("web-1", "Site Web", "Prod", "erreur", "HTTP 503", t0.Add(2*time.Minute)); err != nil {
		t.Fatalf("SuivreIncident erreur: %v", err)
	}
	if err := s.SuivreIncident("web-1", "Site Web", "Prod", "ok", "HTTP 200", t0.Add(5*time.Minute)); err != nil {
		t.Fatalf("SuivreIncident ok: %v", err)
	}

	liste, err := s.ListerIncidents(context.Background(), 10)
	if err != nil {
		t.Fatalf("ListerIncidents: %v", err)
	}
	if len(liste) != 1 {
		t.Fatalf("attendu 1 incident, reçu %d : %+v", len(liste), liste)
	}
	inc := liste[0]
	if inc.Statut != "erreur" || inc.EnCours || inc.DureeSec != 300 || inc.Motif != "HTTP 503" {
		t.Fatalf("incident inattendu : %+v", inc)
	}
}
