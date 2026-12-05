package storage

import (
	"context"
	"fmt"
	"os"
)

// SauvegarderVers crée un snapshot SQLite autonome et cohérent à chaud (compatible WAL).
func (s *Store) SauvegarderVers(ctx context.Context, destPath string) error {
	if s == nil || s.db == nil {
		return fmt.Errorf("store sqlite non initialisé")
	}
	_ = os.Remove(destPath)
	if _, err := s.db.ExecContext(ctx, `VACUUM INTO ?`, destPath); err != nil {
		return fmt.Errorf("VACUUM INTO : %w", err)
	}
	return nil
}
