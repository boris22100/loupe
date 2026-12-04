package storage

import (
	"context"
	"database/sql"
	"fmt"
	"strconv"
	"strings"
	"time"
)

type PointReleve struct {
	DateUnix  int64  `json:"date_unix"`
	Statut    string `json:"statut"`
	LatenceMs int64  `json:"latence_ms"`
	Detail    string `json:"detail"`
	Valeur    string `json:"valeur"`
}

func (s *Store) RelevesDepuis(ctx context.Context, sondeID string, depuis time.Time) ([]PointReleve, error) {
	var table string
	err := s.db.QueryRowContext(
		ctx,
		`SELECT name FROM sqlite_master WHERE type='table' AND name NOT LIKE 'sqlite_%' ORDER BY name LIMIT 1`,
	).Scan(&table)
	if err != nil {
		return nil, fmt.Errorf("table historique introuvable : %w", err)
	}

	colsRows, err := s.db.QueryContext(ctx, fmt.Sprintf(`PRAGMA table_info("%s")`, table))
	if err != nil {
		return nil, fmt.Errorf("inspection schéma %s : %w", table, err)
	}
	defer colsRows.Close()

	var colSonde, colStatut, colLatence, colDetail, colValeur, colDate string
	for colsRows.Next() {
		var cid, notNull, pk int
		var name, colType string
		var dflt any
		if err := colsRows.Scan(&cid, &name, &colType, &notNull, &dflt, &pk); err != nil {
			continue
		}
		low := strings.ToLower(name)
		switch {
		case low == "sonde_id" || low == "sondeid" || low == "probe_id":
			colSonde = name
		case low == "statut" || low == "status":
			colStatut = name
		case low == "latence_ms" || low == "latencems" || low == "latency_ms" || low == "latence":
			colLatence = name
		case low == "detail" || low == "message":
			colDetail = name
		case low == "valeur" || low == "value":
			colValeur = name
		case strings.Contains(low, "date") || strings.Contains(low, "cree") ||
			strings.Contains(low, "horodatage") || strings.Contains(low, "time") ||
			low == "ts" || low == "created_at":
			if colDate == "" {
				colDate = name
			}
		}
	}
	if colSonde == "" || colStatut == "" || colLatence == "" || colDate == "" {
		return nil, fmt.Errorf("colonnes attendues incomplètes dans %s", table)
	}

	exprDetail := `''`
	if colDetail != "" {
		exprDetail = fmt.Sprintf(`COALESCE("%s", '')`, colDetail)
	}
	exprValeur := `''`
	if colValeur != "" {
		exprValeur = fmt.Sprintf(`COALESCE("%s", '')`, colValeur)
	}

	query := fmt.Sprintf(
		`SELECT "%s", "%s", "%s", %s, %s FROM "%s" WHERE "%s" = ? ORDER BY rowid DESC LIMIT 25000`,
		colDate, colStatut, colLatence, exprDetail, exprValeur, table, colSonde,
	)

	rows, err := s.db.QueryContext(ctx, query, sondeID)
	if err != nil {
		return nil, fmt.Errorf("lecture historique %s : %w", sondeID, err)
	}
	defer rows.Close()

	points := make([]PointReleve, 0, 256)
	for rows.Next() {
		var rawDate any
		var statut sql.NullString
		var latence sql.NullInt64
		var detail, valeur sql.NullString

		if err := rows.Scan(&rawDate, &statut, &latence, &detail, &valeur); err != nil {
			continue
		}
		t, ok := parseDateSQLite(rawDate)
		if !ok || t.Before(depuis) {
			continue
		}
		points = append(points, PointReleve{
			DateUnix:  t.Unix(),
			Statut:    statut.String,
			LatenceMs: latence.Int64,
			Detail:    detail.String,
			Valeur:    valeur.String,
		})
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	for i, j := 0, len(points)-1; i < j; i, j = i+1, j-1 {
		points[i], points[j] = points[j], points[i]
	}
	return points, nil
}

func parseDateSQLite(v any) (time.Time, bool) {
	switch val := v.(type) {
	case time.Time:
		return val, true
	case int64:
		if val > 1_000_000_000_000 {
			return time.UnixMilli(val), true
		}
		return time.Unix(val, 0), true
	case float64:
		iv := int64(val)
		if iv > 1_000_000_000_000 {
			return time.UnixMilli(iv), true
		}
		return time.Unix(iv, 0), true
	case []byte:
		return parseDateString(string(val))
	case string:
		return parseDateString(val)
	default:
		return time.Time{}, false
	}
}

func parseDateString(s string) (time.Time, bool) {
	s = strings.TrimSpace(s)
	if s == "" {
		return time.Time{}, false
	}
	if n, err := strconv.ParseInt(s, 10, 64); err == nil {
		if n > 1_000_000_000_000 {
			return time.UnixMilli(n), true
		}
		return time.Unix(n, 0), true
	}
	formats := []string{
		time.RFC3339Nano,
		time.RFC3339,
		"2006-01-02 15:04:05.999999999-07:00",
		"2006-01-02 15:04:05.999999999Z07:00",
		"2006-01-02 15:04:05-07:00",
		"2006-01-02 15:04:05Z07:00",
		"2006-01-02 15:04:05",
		"2006-01-02T15:04:05",
	}
	for _, layout := range formats {
		if t, err := time.Parse(layout, s); err == nil {
			return t, true
		}
	}
	return time.Time{}, false
}
