package config

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestValidationEtRoundTripYAML(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "loupe.yml")
	t.Setenv("TEST_SECRET_LOUPE", "super-secret-42")

	yamlValide := []byte(`general:
  nom: Loupe Test
  intervalle: 15s
  retention_jours: 14
groupes:
  - nom: Web
    sondes:
      - id: web-1
        nom: Site
        type: http
        url: https://example.org/${TEST_SECRET_LOUPE}
`)
	cfg, err := ValiderEtSauvegarderYAML(cfgPath, yamlValide)
	if err != nil {
		t.Fatalf("ValiderEtSauvegarderYAML valide: %v", err)
	}
	if cfg.General.RetentionEffective() != 14 {
		t.Fatalf("RetentionEffective attendu 14, reçu %d", cfg.General.RetentionEffective())
	}
	if cfg.IntervalleDuration() != 15*time.Second {
		t.Fatalf("IntervalleDuration attendu 15s, reçu %v", cfg.IntervalleDuration())
	}

	// Charger étend les variables d'environnement, ChargerBrut les préserve
	cfgEtendu, err := Charger(cfgPath)
	if err != nil {
		t.Fatalf("Charger: %v", err)
	}
	if cfgEtendu.Groupes[0].Sondes[0].URL != "https://example.org/super-secret-42" {
		t.Fatalf("URL étendue inattendue: %q", cfgEtendu.Groupes[0].Sondes[0].URL)
	}
	cfgBrut, err := ChargerBrut(cfgPath)
	if err != nil {
		t.Fatalf("ChargerBrut: %v", err)
	}
	if cfgBrut.Groupes[0].Sondes[0].URL != "https://example.org/${TEST_SECRET_LOUPE}" {
		t.Fatalf("URL brute altérée: %q", cfgBrut.Groupes[0].Sondes[0].URL)
	}

	// Round-trip Sauvegarder
	cfgPath2 := filepath.Join(dir, "loupe2.yml")
	if err := Sauvegarder(cfgPath2, cfgBrut); err != nil {
		t.Fatalf("Sauvegarder: %v", err)
	}
	if _, err := os.Stat(cfgPath2); err != nil {
		t.Fatalf("fichier sauvegardé absent: %v", err)
	}

	// YAML invalide -> erreur
	if _, err := ValiderEtSauvegarderYAML(cfgPath, []byte(":::yaml_casse")); err == nil {
		t.Fatalf("YAML invalide aurait dû échouer")
	}

	// Bornes RetentionEffective
	if (General{RetentionJours: 0}).RetentionEffective() != 30 {
		t.Fatalf("défaut rétention attendu 30")
	}
	if (General{RetentionJours: 999}).RetentionEffective() != 365 {
		t.Fatalf("plafond rétention attendu 365")
	}
}
