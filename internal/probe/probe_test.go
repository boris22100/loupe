package probe

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/boris22100/loupe/internal/config"
)

func TestExecuterSondeHTTP(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	}))
	defer srv.Close()

	res := Executer(context.Background(), config.Sonde{
		ID:   "test-http",
		Nom:  "Test HTTP",
		Type: "http",
		URL:  srv.URL,
	})
	if res.Statut != "ok" {
		t.Fatalf("statut attendu ok, reçu %q (%s)", res.Statut, res.Detail)
	}
}

func TestExecuterTypeInconnu(t *testing.T) {
	res := Executer(context.Background(), config.Sonde{
		ID:   "test-inconnu",
		Type: "type_inexistant",
	})
	if res.Statut != "erreur" {
		t.Fatalf("statut attendu erreur pour type inconnu, reçu %q", res.Statut)
	}
}
