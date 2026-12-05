package storage

import (
	"database/sql"
	"fmt"
	"time"

	_ "modernc.org/sqlite"
)

type Store struct {
	db *sql.DB
}

type Releve struct {
	SondeID   string
	Statut    string
	LatenceMs int64
	Detail    string
	Valeur    string
	Date      time.Time
}

func Ouvrir(chemin string) (*Store, error) {
	db, err := sql.Open("sqlite", chemin)
	if err != nil {
		return nil, fmt.Errorf("ouverture sqlite : %w", err)
	}
	db.SetMaxOpenConns(1)

	pragmas := []string{
		"PRAGMA journal_mode=WAL;",
		"PRAGMA synchronous=NORMAL;",
		"PRAGMA busy_timeout=5000;",
		"PRAGMA temp_store=MEMORY;",
	}
	for _, p := range pragmas {
		if _, err := db.Exec(p); err != nil {
			db.Close()
			return nil, fmt.Errorf("pragma %s : %w", p, err)
		}
	}

	schema := `
	CREATE TABLE IF NOT EXISTS releves (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		sonde_id TEXT NOT NULL,
		statut TEXT NOT NULL,
		latence_ms INTEGER NOT NULL,
		detail TEXT NOT NULL,
		valeur TEXT NOT NULL,
		horodatage INTEGER NOT NULL
	);
	CREATE INDEX IF NOT EXISTS idx_releves_sonde_date ON releves(sonde_id, horodatage DESC);
	CREATE TABLE IF NOT EXISTS sessions (
		token_hash TEXT PRIMARY KEY,
		utilisateur TEXT NOT NULL,
		expire_unix INTEGER NOT NULL
	);
	CREATE INDEX IF NOT EXISTS idx_sessions_expire ON sessions(expire_unix);
	CREATE TABLE IF NOT EXISTS releves_horaires (
		sonde_id TEXT NOT NULL,
		heure_unix INTEGER NOT NULL,
		statut TEXT NOT NULL,
		latence_min INTEGER NOT NULL,
		latence_moy INTEGER NOT NULL,
		latence_max INTEGER NOT NULL,
		nb_releves INTEGER NOT NULL,
		nb_ok INTEGER NOT NULL,
		PRIMARY KEY (sonde_id, heure_unix)
	);
	CREATE INDEX IF NOT EXISTS idx_releves_horaires_sonde_date ON releves_horaires(sonde_id, heure_unix DESC);
	CREATE TABLE IF NOT EXISTS incidents (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		sonde_id TEXT NOT NULL,
		sonde_nom TEXT NOT NULL,
		groupe TEXT NOT NULL,
		statut TEXT NOT NULL,
		motif TEXT NOT NULL DEFAULT '',
		debut_unix INTEGER NOT NULL,
		fin_unix INTEGER NOT NULL DEFAULT 0
	);
	CREATE INDEX IF NOT EXISTS idx_incidents_sonde_ouvert ON incidents(sonde_id, fin_unix);
	CREATE INDEX IF NOT EXISTS idx_incidents_debut ON incidents(debut_unix DESC);
	`
	if _, err := db.Exec(schema); err != nil {
		db.Close()
		return nil, fmt.Errorf("création schéma : %w", err)
	}

	return &Store{db: db}, nil
}

func (s *Store) Fermer() error {
	return s.db.Close()
}

func (s *Store) Enregistrer(r Releve) error {
	_, err := s.db.Exec(
		`INSERT INTO releves (sonde_id, statut, latence_ms, detail, valeur, horodatage) VALUES (?, ?, ?, ?, ?, ?)`,
		r.SondeID, r.Statut, r.LatenceMs, r.Detail, r.Valeur, r.Date.Unix(),
	)
	return err
}

func (s *Store) Historique(sondeID string, limite int) ([]string, error) {
	rows, err := s.db.Query(
		`SELECT statut FROM releves WHERE sonde_id = ? ORDER BY id DESC LIMIT ?`,
		sondeID, limite,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var inv []string
	for rows.Next() {
		var st string
		if err := rows.Scan(&st); err != nil {
			return nil, err
		}
		inv = append(inv, st)
	}

	// Inversion pour afficher du plus ancien (gauche) au plus récent (droite)
	for i, j := 0, len(inv)-1; i < j; i, j = i+1, j-1 {
		inv[i], inv[j] = inv[j], inv[i]
	}
	return inv, nil
}

func (s *Store) Purger(jours int) error {
	limite := time.Now().AddDate(0, 0, -jours).Unix()
	_, err := s.db.Exec(`DELETE FROM releves WHERE horodatage < ?`, limite)
	return err
}
