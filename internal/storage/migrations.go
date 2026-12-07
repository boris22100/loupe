package storage

import (
	"database/sql"
	"fmt"
	"time"
)

const SchemaVersionCourante = 2

type migration struct {
	version int
	nom     string
	up      func(tx *sql.Tx) error
}

var migrations = []migration{
	{
		version: 1,
		nom:     "socle initial (releves, sessions, releves_horaires, incidents)",
		up: func(tx *sql.Tx) error {
			const ddl = `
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
			_, err := tx.Exec(ddl)
			return err
		},
	},
	{
		version: 2,
		nom:     "acquittement des incidents (ack_par, ack_unix, ack_note)",
		up: func(tx *sql.Tx) error {
			colonnes := []struct {
				nom string
				ddl string
			}{
				{"ack_par", "ALTER TABLE incidents ADD COLUMN ack_par TEXT NOT NULL DEFAULT ''"},
				{"ack_unix", "ALTER TABLE incidents ADD COLUMN ack_unix INTEGER NOT NULL DEFAULT 0"},
				{"ack_note", "ALTER TABLE incidents ADD COLUMN ack_note TEXT NOT NULL DEFAULT ''"},
			}
			for _, c := range colonnes {
				existe, err := colonneExiste(tx, "incidents", c.nom)
				if err != nil {
					return err
				}
				if !existe {
					if _, err := tx.Exec(c.ddl); err != nil {
						return err
					}
				}
			}
			return nil
		},
	},
}

func colonneExiste(tx *sql.Tx, table, colonne string) (bool, error) {
	rows, err := tx.Query("PRAGMA table_info(" + table + ")")
	if err != nil {
		return false, err
	}
	defer rows.Close()
	for rows.Next() {
		var cid int
		var name, ctype string
		var notnull, pk int
		var dflt sql.NullString
		if err := rows.Scan(&cid, &name, &ctype, &notnull, &dflt, &pk); err != nil {
			return false, err
		}
		if name == colonne {
			return true, nil
		}
	}
	return false, rows.Err()
}

func migrer(db *sql.DB) error {
	if _, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS schema_version (
			version INTEGER PRIMARY KEY,
			appliquee_le INTEGER NOT NULL
		);
	`); err != nil {
		return fmt.Errorf("création table schema_version : %w", err)
	}

	var courante int
	if err := db.QueryRow(`SELECT COALESCE(MAX(version), 0) FROM schema_version`).Scan(&courante); err != nil {
		return fmt.Errorf("lecture schema_version : %w", err)
	}
	if courante > SchemaVersionCourante {
		return fmt.Errorf("base SQLite en version %d supérieure à la version supportée (%d) : downgrade interdit", courante, SchemaVersionCourante)
	}

	for _, m := range migrations {
		if m.version <= courante {
			continue
		}
		if err := appliquerMigration(db, m); err != nil {
			return fmt.Errorf("migration v%d (%s) : %w", m.version, m.nom, err)
		}
	}
	return nil
}

func appliquerMigration(db *sql.DB, m migration) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if err := m.up(tx); err != nil {
		return err
	}
	if _, err := tx.Exec(
		`INSERT INTO schema_version (version, appliquee_le) VALUES (?, ?)`,
		m.version, time.Now().Unix(),
	); err != nil {
		return err
	}
	return tx.Commit()
}

// VersionSchema retourne la version courante du schéma SQLite.
func (s *Store) VersionSchema() (int, error) {
	var v int
	err := s.db.QueryRow(`SELECT COALESCE(MAX(version), 0) FROM schema_version`).Scan(&v)
	return v, err
}
