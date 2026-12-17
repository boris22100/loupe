package server

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"github.com/boris22100/loupe/internal/storage"
)

func TestPersistanceSessionSQLite(t *testing.T) {
	t.Setenv("LOUPE_ADMIN_USER", "admin")
	t.Setenv("LOUPE_ADMIN_PASS", "MotDePasseRobuste!2026")

	dbPath := filepath.Join(t.TempDir(), "loupe.db")
	store, err := storage.Ouvrir(dbPath)
	if err != nil {
		t.Fatalf("ouverture sqlite: %v", err)
	}
	defer store.Fermer()

	auth1 := NouvelAuthDepuisEnvAvecStore(store)
	token, _, ok := auth1.VerifierIdentifiants("127.0.0.1", "admin", "MotDePasseRobuste!2026")
	if !ok || token == "" {
		t.Fatal("connexion initiale refusée")
	}

	// Vérifier que le token brut n'est pas stocké en clair en base
	if _, existeEnClair, _ := store.LireSession(token, time.Now()); existeEnClair {
		t.Fatal("le token de session ne doit pas être stocké en clair dans SQLite")
	}

	// Simuler un redémarrage du serveur avec un nouveau GestionnaireAuth sur la même base
	auth2 := NouvelAuthDepuisEnvAvecStore(store)
	req := httptest.NewRequest(http.MethodGet, "/api/auth/moi", nil)
	req.AddCookie(&http.Cookie{Name: nomCookieSession, Value: token})

	user, valide := auth2.UtilisateurSession(req)
	if !valide || user != "admin" {
		t.Fatalf("session non persistée après redémarrage : valide=%v user=%q", valide, user)
	}

	// Révocation au logout
	rec := httptest.NewRecorder()
	auth2.EffacerCookie(rec, req)
	if _, encoreValide := auth2.UtilisateurSession(req); encoreValide {
		t.Fatal("session toujours active après déconnexion")
	}
}
