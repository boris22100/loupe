package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestChargerSondesMailStartTLS(t *testing.T) {
	cfgPath := filepath.Join(t.TempDir(), "loupe.yml")
	yamlData := `general:
  nom: Loupe Mail
  intervalle: 30s
groupes:
  - nom: Messagerie
    sondes:
      - id: smtp-587
        nom: SMTP Submission
        type: smtp
        cible: mail.mallach.fr:587
        starttls: true
      - id: imaps-993
        nom: IMAPS
        type: imaps
        cible: mail.mallach.fr:993
`
	if err := os.WriteFile(cfgPath, []byte(yamlData), 0o600); err != nil {
		t.Fatalf("write: %v", err)
	}
	cfg, err := Charger(cfgPath)
	if err != nil {
		t.Fatalf("Charger: %v", err)
	}
	sondes := cfg.Groupes[0].Sondes
	if len(sondes) != 2 || sondes[0].Type != "smtp" || !sondes[0].StartTLS || sondes[1].Type != "imaps" {
		t.Fatalf("sondes mail inattendues: %+v", sondes)
	}
}
