package engine

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/boris22100/loupe/internal/config"
	"github.com/boris22100/loupe/internal/storage"
)

func chargerConfigYAML(t *testing.T, contenu string) *config.Config {
	t.Helper()
	p := filepath.Join(t.TempDir(), "loupe.yml")
	if err := os.WriteFile(p, []byte(contenu), 0o600); err != nil {
		t.Fatalf("écriture config test: %v", err)
	}
	cfg, err := config.Charger(p)
	if err != nil {
		t.Fatalf("config.Charger: %v", err)
	}
	return cfg
}

func TestMoteurBalayageRechargementAgentEtPublic(t *testing.T) {
	srvOK := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer srvOK.Close()

	srvKO := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srvKO.Close()

	yamlInit := `
general:
  nom: "Loupe Test"
  intervalle_sec: 30
  statut_public: true
groupes:
  - nom: "Web"
    sondes:
      - id: "site-ok"
        nom: "Site OK"
        type: "http"
        url: "` + srvOK.URL + `"
        publique: true
      - id: "site-ko"
        nom: "Site KO"
        type: "http"
        url: "` + srvKO.URL + `"
        publique: false
  - nom: "Noeuds"
    sondes:
      - id: "agent-1"
        nom: "Agent 1"
        type: "agent"
        agent_id: "srv-test"
        agent_secret: "secret-ultra-test"
        publique: false
`
	cfg := chargerConfigYAML(t, yamlInit)
	store, err := storage.Ouvrir(filepath.Join(t.TempDir(), "loupe.db"))
	if err != nil {
		t.Fatalf("storage.Ouvrir: %v", err)
	}
	defer store.Fermer()

	var updates atomic.Int32
	m := Nouveau(cfg, store, func(e EtatGlobal) {
		updates.Add(1)
	})

	// 1. Balayage initial : 1 OK + 1 erreur + 1 agent non reçu -> statut global erreur
	m.BalayerMaintenant(context.Background())
	etat := m.Etat()
	if updates.Load() == 0 {
		t.Fatal("callback onUpdate non appelé")
	}
	if etat.TotalOk < 1 || etat.TotalErreur < 1 {
		t.Fatalf("compteurs inattendus : ok=%d degrade=%d erreur=%d", etat.TotalOk, etat.TotalDegrade, etat.TotalErreur)
	}
	if etat.StatutGlobal != "erreur" {
		t.Fatalf("StatutGlobal attendu erreur, reçu %q", etat.StatutGlobal)
	}

	// 2. Isolation EtatPublic : seule la sonde publique "site-ok" doit apparaître
	pub := m.EtatPublic()
	if len(pub.Groupes) != 1 || len(pub.Groupes[0].Sondes) != 1 || pub.Groupes[0].Sondes[0].Nom != "Site OK" {
		t.Fatalf("EtatPublic mal filtré : %+v", pub.Groupes)
	}

	// 3. Vérification agent en temps constant
	if !m.VerifierAgent("srv-test", "secret-ultra-test") {
		t.Fatal("VerifierAgent devrait accepter le bon secret")
	}
	if m.VerifierAgent("srv-test", "mauvais") || m.VerifierAgent("inconnu", "secret-ultra-test") || m.VerifierAgent("", "") {
		t.Fatal("VerifierAgent devrait refuser les mauvais identifiants")
	}

	// 4. DetailSonde sur 24h après balayage (récupérer l'ID généré par config.Charger)
	var siteOKID string
	for _, g := range etat.Groupes {
		for _, s := range g.Sondes {
			if s.Nom == "Site OK" {
				siteOKID = s.ID
			}
		}
	}
	if siteOKID == "" {
		t.Fatal("sonde Site OK introuvable dans Etat()")
	}
	det, trouve, err := m.DetailSonde(context.Background(), siteOKID, 24)
	if err != nil || !trouve || len(det.Points) == 0 {
		t.Fatalf("DetailSonde inattendu : trouve=%v points=%d err=%v", trouve, len(det.Points), err)
	}

	// 5. Recharger à chaud avec uniquement la sonde OK -> statut global ok
	yamlOK := `
general:
  nom: "Loupe Test"
  intervalle_sec: 30
  statut_public: true
groupes:
  - nom: "Web"
    sondes:
      - id: "site-ok"
        nom: "Site OK"
        type: "http"
        url: "` + srvOK.URL + `"
        publique: true
`
	m.Recharger(chargerConfigYAML(t, yamlOK))
	m.BalayerMaintenant(context.Background())
	etat2 := m.Etat()
	if etat2.StatutGlobal != "ok" || etat2.TotalOk != 1 || etat2.TotalErreur != 0 {
		t.Fatalf("état après Recharger inattendu : global=%q ok=%d err=%d", etat2.StatutGlobal, etat2.TotalOk, etat2.TotalErreur)
	}
}

func TestReduirePoints(t *testing.T) {
	now := time.Now().Unix()
	bruts := make([]storage.PointReleve, 0, 100)
	for i := 0; i < 100; i++ {
		st := "ok"
		if i == 50 {
			st = "erreur"
		}
		bruts = append(bruts, storage.PointReleve{
			DateUnix:  now + int64(i*60),
			Statut:    st,
			LatenceMs: int64(10 + i),
		})
	}
	red := reduirePoints(bruts, 20)
	if len(red) == 0 || len(red) > 20 {
		t.Fatalf("taille réduite inattendue : %d", len(red))
	}
	aErreur := false
	for _, p := range red {
		if p.Statut == "erreur" {
			aErreur = true
			break
		}
	}
	if !aErreur {
		t.Fatal("reduirePoints doit préserver le statut le plus grave d'un compartiment")
	}
}
