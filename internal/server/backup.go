package server

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/boris22100/loupe/internal/storage"
)

func ajouterFichierTar(tw *tar.Writer, nomArchive, cheminSource string) error {
	info, err := os.Stat(cheminSource)
	if err != nil {
		return err
	}
	f, err := os.Open(cheminSource)
	if err != nil {
		return err
	}
	defer f.Close()

	hdr := &tar.Header{
		Name:    nomArchive,
		Mode:    0o600,
		Size:    info.Size(),
		ModTime: info.ModTime(),
	}
	if err := tw.WriteHeader(hdr); err != nil {
		return err
	}
	_, err = io.Copy(tw, f)
	return err
}

func servirArchiveBackup(w http.ResponseWriter, r *http.Request, configPath string, store *storage.Store) {
	var tmpDir string
	var err error
	dbPath := os.Getenv("LOUPE_DB")
	if dbPath == "" {
		dbPath = "data/loupe.db"
	}
	for _, base := range []string{"", filepath.Dir(dbPath), filepath.Dir(configPath)} {
		if tmpDir, err = os.MkdirTemp(base, ".loupe-backup-*"); err == nil {
			break
		}
	}
	if err != nil {
		ecrireJSON(w, http.StatusInternalServerError, map[string]string{"erreur": "création répertoire temporaire impossible"})
		return
	}
	defer os.RemoveAll(tmpDir)

	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)

	if configPath != "" {
		if err := ajouterFichierTar(tw, "loupe.yml", configPath); err != nil {
			_ = tw.Close()
			_ = gz.Close()
			ecrireJSON(w, http.StatusInternalServerError, map[string]string{"erreur": "lecture loupe.yml impossible"})
			return
		}
	}

	if store != nil {
		snapPath := filepath.Join(tmpDir, "loupe.db")
		if err := store.SauvegarderVers(r.Context(), snapPath); err != nil {
			_ = tw.Close()
			_ = gz.Close()
			ecrireJSON(w, http.StatusInternalServerError, map[string]string{"erreur": "snapshot sqlite impossible"})
			return
		}
		if err := ajouterFichierTar(tw, "loupe.db", snapPath); err != nil {
			_ = tw.Close()
			_ = gz.Close()
			ecrireJSON(w, http.StatusInternalServerError, map[string]string{"erreur": "archivage sqlite impossible"})
			return
		}
	}

	if err := tw.Close(); err != nil {
		_ = gz.Close()
		ecrireJSON(w, http.StatusInternalServerError, map[string]string{"erreur": "finalisation tar impossible"})
		return
	}
	if err := gz.Close(); err != nil {
		ecrireJSON(w, http.StatusInternalServerError, map[string]string{"erreur": "finalisation gzip impossible"})
		return
	}

	nom := fmt.Sprintf("loupe-backup-%s.tar.gz", time.Now().Format("20060102-150405"))
	w.Header().Set("Content-Type", "application/gzip")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, nom))
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(buf.Bytes())
}
