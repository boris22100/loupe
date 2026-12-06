package alert

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/boris22100/loupe/internal/config"
)

func TestWebhooksEtMettreAJour(t *testing.T) {
	var recus atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("méthode attendue POST, reçu %s", r.Method)
		}
		body, _ := io.ReadAll(r.Body)
		if len(body) == 0 {
			t.Errorf("corps webhook vide")
		}
		recus.Add(1)
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	g := Nouveau(config.Alertes{ConfirmationEchecs: 1})
	ctx := context.Background()

	for _, typ := range []string{"discord", "mattermost", "ntfy", "webhook"} {
		g.envoyer(ctx, config.CanalAlerte{
			Type: typ,
			URL:  srv.URL,
		}, "Alerte test", "Service KO")
	}

	if got := recus.Load(); got != 4 {
		t.Fatalf("4 requêtes webhook attendues, reçu %d", got)
	}

	// Vérifie MettreAJour + cycle alerte -> rétablissement
	g.MettreAJour(config.Alertes{
		ConfirmationEchecs: 1,
		Canaux: []config.CanalAlerte{
			{Type: "webhook", URL: srv.URL},
		},
	})
	g.Evaluer(ctx, "INFRA", "s1", "Sonde 1", "erreur", "timeout")
	g.Evaluer(ctx, "INFRA", "s1", "Sonde 1", "ok", "HTTP 200")
	deadline := time.Now().Add(2 * time.Second)
	for recus.Load() < 6 && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if recus.Load() < 6 {
		t.Fatalf("envoi alerte + rétablissement attendu (>=6), reçu %d", recus.Load())
	}
}
