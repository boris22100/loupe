package main

import (
	"github.com/boris22100/loupe/internal/version"
	"context"
	"flag"
	"strings"
	"crypto/sha256"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"
	_ "time/tzdata"

	"github.com/boris22100/loupe/internal/agent"
	"github.com/boris22100/loupe/internal/config"
	"github.com/boris22100/loupe/internal/engine"
	"github.com/boris22100/loupe/internal/server"
	"github.com/boris22100/loupe/internal/storage"
)

func envOuDefaut(cle, defaut string) string {
	if v := os.Getenv(cle); v != "" {
		return v
	}
	return defaut
}

func hashFichier(chemin string) ([32]byte, error) {
	data, err := os.ReadFile(chemin)
	if err != nil {
		return [32]byte{}, err
	}
	return sha256.Sum256(data), nil
}

func appliquerRechargement(chemin string, moteur *engine.Moteur) {
	nouvelleCfg, err := config.Charger(chemin)
	if err != nil {
		log.Printf("Rechargement ignoré (erreur dans %s) : %v", chemin, err)
		return
	}
	moteur.Recharger(nouvelleCfg)
	log.Printf("Configuration rechargée à chaud (%d groupe(s), intervalle %s)", len(nouvelleCfg.Groupes), nouvelleCfg.IntervalleDuration())
}

func surveillerConfig(ctx context.Context, chemin string, moteur *engine.Moteur) {
	dernierHash, _ := hashFichier(chemin)

	sighup := make(chan os.Signal, 1)
	signal.Notify(sighup, syscall.SIGHUP)
	defer signal.Stop(sighup)

	ticker := time.NewTicker(3 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-sighup:
			if h, err := hashFichier(chemin); err == nil {
				dernierHash = h
			}
			appliquerRechargement(chemin, moteur)
		case <-ticker.C:
			h, err := hashFichier(chemin)
			if err != nil || h == dernierHash {
				continue
			}
			time.Sleep(150 * time.Millisecond)
			if h2, err := hashFichier(chemin); err == nil {
				h = h2
			}
			dernierHash = h
			appliquerRechargement(chemin, moteur)
		}
	}
}

func main() {
	modeAgent := flag.Bool("agent", false, "Démarrer Loupe en mode agent Push")
	flag.Parse()

	if *modeAgent || strings.EqualFold(strings.TrimSpace(os.Getenv("LOUPE_MODE")), "agent") {
		ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
		defer stop()
		if err := agent.Demarrer(ctx); err != nil {
			log.Fatalf("Erreur agent : %v", err)
		}
		return
	}

	configPath := envOuDefaut("LOUPE_CONFIG", "config/loupe.yml")
	dbPath := envOuDefaut("LOUPE_DB", "data/loupe.db")
	addr := envOuDefaut("LOUPE_ADDR", ":8080")

	cfg, err := config.Charger(configPath)
	if err != nil {
		log.Fatalf("Erreur configuration : %v", err)
	}

	// Audit L3 : refuser de démarrer avec un dashboard privé sans
	// authentification configurée (sinon toutes les routes protégées
	// répondraient 503 et le tableau de bord serait vide).
	if cfg.General.EstAccesPrive() && strings.TrimSpace(os.Getenv("LOUPE_ADMIN_PASS")) == "" {
		log.Fatalf("Refus de démarrer : acces_prive est activé (défaut) mais LOUPE_ADMIN_PASS est vide. Définissez LOUPE_ADMIN_PASS dans .env, ou mettez explicitement acces_prive: false dans %s si vous acceptez un tableau de bord public.", configPath)
	}

	if err := os.MkdirAll(filepath.Dir(dbPath), 0o755); err != nil {
		log.Fatalf("Erreur création dossier data : %v", err)
	}

	store, err := storage.Ouvrir(dbPath)
	if err != nil {
		log.Fatalf("Erreur base de données : %v", err)
	}
	defer store.Fermer()

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	broker := server.NouveauBroker()
	brokerPublic := server.NouveauBroker()
	var moteur *engine.Moteur
	moteur = engine.Nouveau(cfg, store, func(etat engine.EtatGlobal) {
		broker.Diffuser(etat)
		if moteur != nil {
			brokerPublic.Diffuser(moteur.EtatPublic())
		}
	})
	go moteur.Demarrer(ctx)
	go surveillerConfig(ctx, configPath, moteur)

	srv := &http.Server{
		Addr:              addr,
		Handler:           server.NouveauHandler(moteur, broker, brokerPublic, configPath),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	go func() {
		log.Printf("Loupe v" + version.Version + " démarré sur %s (rechargement à chaud actif sur %s)", addr, configPath)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Erreur serveur HTTP : %v", err)
		}
	}()

	<-ctx.Done()
	log.Println("Arrêt de Loupe en cours...")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = srv.Shutdown(shutdownCtx)
}
