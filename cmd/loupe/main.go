package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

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

func main() {
	configPath := envOuDefaut("LOUPE_CONFIG", "config/loupe.yml")
	dbPath := envOuDefaut("LOUPE_DB", "data/loupe.db")
	addr := envOuDefaut("LOUPE_ADDR", ":8080")

	cfg, err := config.Charger(configPath)
	if err != nil {
		log.Fatalf("Erreur configuration : %v", err)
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
	moteur := engine.Nouveau(cfg, store, broker.Diffuser)
	go moteur.Demarrer(ctx)

	srv := &http.Server{
		Addr:              addr,
		Handler:           server.NouveauHandler(moteur, broker),
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		log.Printf("Loupe démarré sur %s", addr)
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
