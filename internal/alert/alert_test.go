package alert

import (
	"context"
	"testing"

	"github.com/boris22100/loupe/internal/config"
)

func TestEvaluerEtPurgerSondes(t *testing.T) {
	g := Nouveau(config.Alertes{ConfirmationEchecs: 2})
	ctx := context.Background()

	g.Evaluer(ctx, "INFRA", "s1", "Sonde 1", "erreur", "timeout")
	if g.enAlerte["s1"] {
		t.Fatalf("s1 ne devrait pas encore être en alerte après 1 échec")
	}
	g.Evaluer(ctx, "INFRA", "s1", "Sonde 1", "erreur", "timeout")
	if !g.enAlerte["s1"] {
		t.Fatalf("s1 devrait être en alerte après 2 échecs")
	}

	g.Evaluer(ctx, "INFRA", "s2", "Sonde 2", "erreur", "ko")
	g.PurgerSondes(map[string]struct{}{"s1": {}})
	if _, ok := g.echecs["s2"]; ok {
		t.Fatalf("s2 aurait dû être purgée de g.echecs")
	}
	if _, ok := g.echecs["s1"]; !ok {
		t.Fatalf("s1 active ne devrait pas être purgée")
	}
}
