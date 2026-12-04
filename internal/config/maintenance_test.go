package config

import (
	"testing"
	"time"
)

func TestMaintenanceManuelleEtExpiration(t *testing.T) {
	now := time.Date(2026, 12, 4, 14, 0, 0, 0, time.UTC)

	m := Maintenance{Active: true, Motif: "Upgrade noyau", FinUnix: now.Add(30 * time.Minute).Unix()}
	st := m.Evaluer(now, "Europe/Paris", "")
	if !st.Active || st.Automatique || st.Motif != "Upgrade noyau" {
		t.Fatalf("maintenance manuelle attendue active, reçu: %+v", st)
	}

	mExpire := Maintenance{Active: true, Motif: "Terminée", FinUnix: now.Add(-1 * time.Minute).Unix()}
	if st2 := mExpire.Evaluer(now, "Europe/Paris", ""); st2.Active {
		t.Fatalf("maintenance expirée ne doit plus être active: %+v", st2)
	}
}

func TestMaintenanceFenetrePlanifieeEtMinuit(t *testing.T) {
	loc, err := time.LoadLocation("Europe/Paris")
	if err != nil {
		loc = time.UTC
	}

	m := Maintenance{
		Fenetres: []FenetreMaintenance{
			{
				Nom:     "Backup nocturne",
				Jours:   []string{"dim"},
				Debut:   "23:30",
				Fin:     "01:30",
				Actif:   true,
				Groupes: []string{"INFRASTRUCTURE"},
			},
		},
	}

	// Dimanche 23h45 -> actif pour INFRASTRUCTURE, inactif pour DOCKER
	dimSoir := time.Date(2026, 12, 6, 23, 45, 0, 0, loc)
	if !m.Evaluer(dimSoir, "Europe/Paris", "INFRASTRUCTURE").Active {
		t.Fatal("attendu actif dimanche 23h45 pour INFRASTRUCTURE")
	}
	if m.Evaluer(dimSoir, "Europe/Paris", "DOCKER").Active {
		t.Fatal("attendu inactif pour DOCKER (hors périmètre groupe)")
	}

	// Lundi 00h45 (passage à minuit depuis la fenêtre du dimanche) -> actif
	lunNuit := time.Date(2026, 12, 7, 0, 45, 0, 0, loc)
	if !m.Evaluer(lunNuit, "Europe/Paris", "INFRASTRUCTURE").Active {
		t.Fatal("attendu actif lundi 00h45 (fenêtre à cheval sur minuit)")
	}

	// Lundi 02h00 -> inactif
	lunApres := time.Date(2026, 12, 7, 2, 0, 0, 0, loc)
	if m.Evaluer(lunApres, "Europe/Paris", "INFRASTRUCTURE").Active {
		t.Fatal("attendu inactif lundi 02h00")
	}
}

func TestEstSondePubliqueParDefaut(t *testing.T) {
	vrai, faux := true, false
	cas := []struct {
		nom     string
		sonde   Sonde
		attendu bool
	}{
		{"pangolin public", Sonde{Type: "pangolin", URL: "https://example.org", CibleInterne: "http://app:8080"}, true},
		{"http public", Sonde{Type: "http", URL: "https://blog.example.org"}, true},
		{"http IP privée", Sonde{Type: "http", URL: "http://192.168.1.6:8080"}, false},
		{"http localhost", Sonde{Type: "http", URL: "http://localhost:8080"}, false},
		{"systeme interne", Sonde{Type: "systeme"}, false},
		{"temperature interne", Sonde{Type: "temperature"}, false},
		{"docker interne", Sonde{Type: "docker"}, false},
		{"forcing public explicite", Sonde{Type: "tcp", Cible: "mail.example.org:993", Publique: &vrai}, true},
		{"masquage public explicite", Sonde{Type: "http", URL: "https://secret.example.org", Publique: &faux}, false},
	}

	for _, c := range cas {
		if got := EstSondePublique(c.sonde); got != c.attendu {
			t.Errorf("%s : EstSondePublique=%v, attendu %v", c.nom, got, c.attendu)
		}
	}
}
