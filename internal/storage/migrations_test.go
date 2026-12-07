package storage

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"
	"time"
)

func TestMigrationDepuis08x(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "loupe-08x.db")

	// Simuler une base 0.8.x existante (pas de schema_version, pas de colonnes ack_*)
	raw, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatalf("open raw: %v", err)
	}
	_, err = raw.Exec(`
		CREATE TABLE incidents (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			sonde_id TEXT NOT NULL,
			sonde_nom TEXT NOT NULL,
			groupe TEXT NOT NULL,
			statut TEXT NOT NULL,
			motif TEXT NOT NULL DEFAULT '',
			debut_unix INTEGER NOT NULL,
			fin_unix INTEGER NOT NULL DEFAULT 0
		);
		INSERT INTO incidents (sonde_id, sonde_nom, groupe, statut, motif, debut_unix, fin_unix)
		VALUES ('srv1', 'Serveur', 'INFRA', 'erreur', 'injoignable', 1700000000, 0);
	`)
	if err != nil {
		t.Fatalf("seed 0.8.x: %v", err)
	}
	_ = raw.Close()

	// Ouvrir avec la v0.9.0 -> doit migrer v0 -> v1 -> v2 sans perte
	st, err := Ouvrir(dbPath)
	if err != nil {
		t.Fatalf("Ouvrir après migration: %v", err)
	}
	defer st.Fermer()

	v, err := st.VersionSchema()
	if err != nil || v != SchemaVersionCourante {
		t.Fatalf("VersionSchema attendu %d, reçu %d (err=%v)", SchemaVersionCourante, v, err)
	}

	ctx := context.Background()
	liste, err := st.ListerIncidents(ctx, 10)
	if err != nil || len(liste) != 1 {
		t.Fatalf("incident existant perdu après migration: len=%d err=%v", len(liste), err)
	}
	if liste[0].Acquitte {
		t.Fatalf("incident ne devrait pas être acquitté par défaut")
	}

	now := time.Unix(1700000500, 0)
	ok, err := st.AcquitterIncident(ctx, liste[0].ID, "admin", "maintenance prévue", now)
	if err != nil || !ok {
		t.Fatalf("AcquitterIncident échoué: ok=%v err=%v", ok, err)
	}

	liste, _ = st.ListerIncidents(ctx, 10)
	if !liste[0].Acquitte || liste[0].AckPar != "admin" || liste[0].AckNote != "maintenance prévue" || liste[0].AckUnix != 1700000500 {
		t.Fatalf("acquittement inattendu: %+v", liste[0])
	}

	ok, err = st.DesacquitterIncident(ctx, liste[0].ID)
	if err != nil || !ok {
		t.Fatalf("DesacquitterIncident échoué: ok=%v err=%v", ok, err)
	}
	liste, _ = st.ListerIncidents(ctx, 10)
	if liste[0].Acquitte {
		t.Fatalf("incident devrait être désacquitté")
	}
}

func TestMigrationIdempotenteEtRefusDowngrade(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "loupe.db")

	st, err := Ouvrir(dbPath)
	if err != nil {
		t.Fatalf("Ouvrir 1: %v", err)
	}
	_ = st.Fermer()

	// Réouverture idempotente
	st2, err := Ouvrir(dbPath)
	if err != nil {
		t.Fatalf("Ouvrir 2 (idempotent): %v", err)
	}
	// Simuler une version future pour tester le refus de downgrade
	_, err = st2.db.Exec(`INSERT INTO schema_version (version, appliquee_le) VALUES (99, 1700000000)`)
	if err != nil {
		t.Fatalf("insert version 99: %v", err)
	}
	_ = st2.Fermer()

	if _, err := Ouvrir(dbPath); err == nil {
		t.Fatalf("Ouvrir aurait dû refuser une base en version 99")
	}
}
