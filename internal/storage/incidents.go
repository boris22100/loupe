package storage

import (
	"context"
	"database/sql"
	"time"
)

type Incident struct {
	ID        int64  `json:"id"`
	SondeID   string `json:"sonde_id"`
	SondeNom  string `json:"sonde_nom"`
	Groupe    string `json:"groupe"`
	Statut    string `json:"statut"`
	Motif     string `json:"motif"`
	DebutUnix int64  `json:"debut_unix"`
	FinUnix   int64  `json:"fin_unix"`
	DureeSec  int64  `json:"duree_sec"`
	EnCours   bool   `json:"en_cours"`
	AckPar    string `json:"ack_par,omitempty"`
	AckUnix   int64  `json:"ack_unix,omitempty"`
	AckNote   string `json:"ack_note,omitempty"`
	Acquitte  bool   `json:"acquitte"`
}

// SuivreIncident ouvre, met à jour ou clôt l'incident courant d'une sonde.
func (s *Store) SuivreIncident(sondeID, sondeNom, groupe, statut, motif string, now time.Time) error {
	if s == nil || s.db == nil || sondeID == "" {
		return nil
	}
	ts := now.Unix()

	if statut == "ok" {
		_, err := s.db.Exec(
			`UPDATE incidents SET fin_unix = ? WHERE sonde_id = ? AND fin_unix = 0`,
			ts, sondeID,
		)
		return err
	}

	if statut != "degrade" && statut != "erreur" {
		return nil
	}

	var id int64
	var ancienStatut string
	err := s.db.QueryRow(
		`SELECT id, statut FROM incidents WHERE sonde_id = ? AND fin_unix = 0 ORDER BY id DESC LIMIT 1`,
		sondeID,
	).Scan(&id, &ancienStatut)

	if err == sql.ErrNoRows {
		_, err = s.db.Exec(
			`INSERT INTO incidents (sonde_id, sonde_nom, groupe, statut, motif, debut_unix, fin_unix)
			 VALUES (?, ?, ?, ?, ?, ?, 0)`,
			sondeID, sondeNom, groupe, statut, motif, ts,
		)
		return err
	}
	if err != nil {
		return err
	}

	nouveauStatut := ancienStatut
	if ancienStatut == "degrade" && statut == "erreur" {
		nouveauStatut = "erreur"
	}
	_, err = s.db.Exec(
		`UPDATE incidents SET statut = ?, motif = ?, sonde_nom = ?, groupe = ? WHERE id = ?`,
		nouveauStatut, motif, sondeNom, groupe, id,
	)
	return err
}

// ListerIncidents retourne les derniers incidents (les plus récents d'abord).
func (s *Store) ListerIncidents(ctx context.Context, limite int) ([]Incident, error) {
	if s == nil || s.db == nil {
		return []Incident{}, nil
	}
	if limite <= 0 {
		limite = 50
	}
	if limite > 500 {
		limite = 500
	}

	rows, err := s.db.QueryContext(ctx, `
		SELECT id, sonde_id, sonde_nom, groupe, statut, motif, debut_unix, fin_unix, ack_par, ack_unix, ack_note
		FROM incidents
		ORDER BY debut_unix DESC, id DESC
		LIMIT ?`, limite)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	nowUnix := time.Now().Unix()
	res := make([]Incident, 0, 32)
	for rows.Next() {
		var inc Incident
		if err := rows.Scan(
			&inc.ID, &inc.SondeID, &inc.SondeNom, &inc.Groupe,
			&inc.Statut, &inc.Motif, &inc.DebutUnix, &inc.FinUnix,
			&inc.AckPar, &inc.AckUnix, &inc.AckNote,
		); err != nil {
			continue
		}
		inc.EnCours = inc.FinUnix == 0
		inc.Acquitte = inc.AckUnix > 0
		fin := inc.FinUnix
		if inc.EnCours {
			fin = nowUnix
		}
		if fin > inc.DebutUnix {
			inc.DureeSec = fin - inc.DebutUnix
		}
		res = append(res, inc)
	}
	return res, rows.Err()
}

// AcquitterIncident marque un incident comme acquitté par un opérateur.
func (s *Store) AcquitterIncident(ctx context.Context, id int64, par, note string, now time.Time) (bool, error) {
	if s == nil || s.db == nil || id <= 0 {
		return false, nil
	}
	res, err := s.db.ExecContext(ctx,
		`UPDATE incidents SET ack_par = ?, ack_unix = ?, ack_note = ? WHERE id = ?`,
		par, now.Unix(), note, id,
	)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n > 0, err
}

// DesacquitterIncident retire l'acquittement d'un incident.
func (s *Store) DesacquitterIncident(ctx context.Context, id int64) (bool, error) {
	if s == nil || s.db == nil || id <= 0 {
		return false, nil
	}
	res, err := s.db.ExecContext(ctx,
		`UPDATE incidents SET ack_par = '', ack_unix = 0, ack_note = '' WHERE id = ?`,
		id,
	)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n > 0, err
}

// ListerIncidentsSonde retourne les incidents d'une sonde sur les N derniers jours.
func (s *Store) ListerIncidentsSonde(ctx context.Context, sondeID string, jours, limite int) ([]Incident, error) {
	if s == nil || s.db == nil || sondeID == "" {
		return []Incident{}, nil
	}
	if jours <= 0 {
		jours = 7
	}
	if limite <= 0 {
		limite = 50
	}
	if limite > 200 {
		limite = 200
	}
	depuis := time.Now().AddDate(0, 0, -jours).Unix()

	rows, err := s.db.QueryContext(ctx, `
		SELECT id, sonde_id, sonde_nom, groupe, statut, motif, debut_unix, fin_unix, ack_par, ack_unix, ack_note
		FROM incidents
		WHERE sonde_id = ? AND (debut_unix >= ? OR fin_unix = 0)
		ORDER BY debut_unix DESC, id DESC
		LIMIT ?`, sondeID, depuis, limite)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	nowUnix := time.Now().Unix()
	res := make([]Incident, 0, 16)
	for rows.Next() {
		var inc Incident
		if err := rows.Scan(
			&inc.ID, &inc.SondeID, &inc.SondeNom, &inc.Groupe,
			&inc.Statut, &inc.Motif, &inc.DebutUnix, &inc.FinUnix,
			&inc.AckPar, &inc.AckUnix, &inc.AckNote,
		); err != nil {
			continue
		}
		inc.EnCours = inc.FinUnix == 0
		inc.Acquitte = inc.AckUnix > 0
		fin := inc.FinUnix
		if inc.EnCours {
			fin = nowUnix
		}
		if fin > inc.DebutUnix {
			inc.DureeSec = fin - inc.DebutUnix
		}
		res = append(res, inc)
	}
	return res, rows.Err()
}
