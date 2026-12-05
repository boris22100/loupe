package server

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/boris22100/loupe/internal/storage"
)

func TestServirArchiveBackupContenu(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "loupe.yml")
	if err := os.WriteFile(cfgPath, []byte("general:\n  nom: Test\n"), 0o600); err != nil {
		t.Fatalf("écriture loupe.yml: %v", err)
	}
	store, err := storage.Ouvrir(filepath.Join(dir, "loupe.db"))
	if err != nil {
		t.Fatalf("Ouvrir: %v", err)
	}
	defer store.Fermer()
	_ = store.Enregistrer(storage.Releve{SondeID: "s1", Statut: "ok", LatenceMs: 12, Date: time.Now()})

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/admin/backup", nil)
	servirArchiveBackup(rec, req, cfgPath, store)

	if rec.Code != http.StatusOK {
		t.Fatalf("code HTTP attendu 200, reçu %d (%s)", rec.Code, rec.Body.String())
	}

	gz, err := gzip.NewReader(bytes.NewReader(rec.Body.Bytes()))
	if err != nil {
		t.Fatalf("gzip.NewReader: %v", err)
	}
	defer gz.Close()

	trouves := map[string]int64{}
	tr := tar.NewReader(gz)
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatalf("tar.Next: %v", err)
		}
		trouves[hdr.Name] = hdr.Size
	}

	if trouves["loupe.yml"] == 0 || trouves["loupe.db"] == 0 {
		t.Fatalf("fichiers attendus manquants ou vides dans l'archive : %+v", trouves)
	}
}
