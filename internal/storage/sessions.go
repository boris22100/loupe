package storage

import (
	"database/sql"
	"time"
)

func (s *Store) EnregistrerSession(tokenHash, utilisateur string, expire time.Time) error {
	_, err := s.db.Exec(
		`INSERT OR REPLACE INTO sessions (token_hash, utilisateur, expire_unix) VALUES (?, ?, ?)`,
		tokenHash, utilisateur, expire.Unix(),
	)
	return err
}

func (s *Store) LireSession(tokenHash string, now time.Time) (string, bool, error) {
	var utilisateur string
	var expireUnix int64
	err := s.db.QueryRow(
		`SELECT utilisateur, expire_unix FROM sessions WHERE token_hash = ?`,
		tokenHash,
	).Scan(&utilisateur, &expireUnix)
	if err == sql.ErrNoRows {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	if now.Unix() > expireUnix {
		_, _ = s.db.Exec(`DELETE FROM sessions WHERE token_hash = ?`, tokenHash)
		return "", false, nil
	}
	return utilisateur, true, nil
}

func (s *Store) SupprimerSession(tokenHash string) error {
	_, err := s.db.Exec(`DELETE FROM sessions WHERE token_hash = ?`, tokenHash)
	return err
}

func (s *Store) PurgerSessionsExpirees(now time.Time) error {
	_, err := s.db.Exec(`DELETE FROM sessions WHERE expire_unix <= ?`, now.Unix())
	return err
}
