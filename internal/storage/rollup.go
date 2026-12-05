package storage

import (
	"context"
	"fmt"
	"time"
)

const joursBrutsMax = 7

// AgregerHorairesAvant agrège en tranches horaires (min/moy/max + pire statut)
// tous les relevés bruts antérieurs à 'avant'.
func (s *Store) AgregerHorairesAvant(avant time.Time) error {
	const q = `
	INSERT OR REPLACE INTO releves_horaires
		(sonde_id, heure_unix, statut, latence_min, latence_moy, latence_max, nb_releves, nb_ok)
	SELECT
		sonde_id,
		(horodatage / 3600) * 3600 AS heure_unix,
		CASE MAX(CASE statut WHEN 'erreur' THEN 3 WHEN 'degrade' THEN 2 ELSE 1 END)
			WHEN 3 THEN 'erreur'
			WHEN 2 THEN 'degrade'
			ELSE 'ok'
		END AS statut,
		MIN(latence_ms) AS latence_min,
		CAST(ROUND(AVG(latence_ms)) AS INTEGER) AS latence_moy,
		MAX(latence_ms) AS latence_max,
		COUNT(*) AS nb_releves,
		SUM(CASE WHEN statut = 'ok' THEN 1 ELSE 0 END) AS nb_ok
	FROM releves
	WHERE horodatage < ?
	GROUP BY sonde_id, (horodatage / 3600) * 3600`
	_, err := s.db.Exec(q, avant.Unix())
	return err
}

// PurgerAvecRetention conserve les relevés bruts sur min(retentionJours, 7) jours,
// agrège les relevés plus anciens en tranches horaires, puis purge les agrégats
// au-delà de retentionJours.
func (s *Store) PurgerAvecRetention(retentionJours int) error {
	if retentionJours <= 0 {
		retentionJours = 30
	}
	if retentionJours > 365 {
		retentionJours = 365
	}
	now := time.Now()
	joursBruts := retentionJours
	if joursBruts > joursBrutsMax {
		joursBruts = joursBrutsMax
	}
	limiteBruts := now.AddDate(0, 0, -joursBruts)

	if retentionJours > joursBrutsMax {
		if err := s.AgregerHorairesAvant(limiteBruts); err != nil {
			return fmt.Errorf("agrégation horaire : %w", err)
		}
	}
	if _, err := s.db.Exec(`DELETE FROM releves WHERE horodatage < ?`, limiteBruts.Unix()); err != nil {
		return fmt.Errorf("purge releves : %w", err)
	}
	limiteRetention := now.AddDate(0, 0, -retentionJours).Unix()
	if _, err := s.db.Exec(`DELETE FROM releves_horaires WHERE heure_unix < ?`, limiteRetention); err != nil {
		return fmt.Errorf("purge releves_horaires : %w", err)
	}
	if _, err := s.db.Exec(`DELETE FROM incidents WHERE fin_unix > 0 AND fin_unix < ?`, limiteRetention); err != nil {
		return fmt.Errorf("purge incidents : %w", err)
	}
	return nil
}

func (s *Store) relevesHorairesEntre(ctx context.Context, sondeID string, depuisUnix, avantUnix int64) ([]PointReleve, error) {
	const q = `
	SELECT heure_unix, statut, latence_min, latence_moy, latence_max, nb_releves, nb_ok
	FROM releves_horaires
	WHERE sonde_id = ? AND heure_unix >= ? AND heure_unix < ?
	ORDER BY heure_unix ASC`
	rows, err := s.db.QueryContext(ctx, q, sondeID, depuisUnix, avantUnix)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var pts []PointReleve
	for rows.Next() {
		var h, lMin, lMoy, lMax, nb, nbOk int64
		var st string
		if err := rows.Scan(&h, &st, &lMin, &lMoy, &lMax, &nb, &nbOk); err != nil {
			continue
		}
		pts = append(pts, PointReleve{
			DateUnix:  h,
			Statut:    st,
			LatenceMs: lMoy,
			Detail:    fmt.Sprintf("agrégé 1h : min %dms / moy %dms / max %dms (%d/%d ok)", lMin, lMoy, lMax, nbOk, nb),
		})
	}
	return pts, rows.Err()
}
