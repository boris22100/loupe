package config

import (
	"fmt"
	"os"
	"regexp"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

type Config struct {
	General General  `yaml:"general"`
	Alertes Alertes  `yaml:"alertes"`
	Groupes []Groupe `yaml:"groupes"`
}

type General struct {
	Nom        string `yaml:"nom"`
	SousTitre  string `yaml:"sous_titre"`
	Intervalle string `yaml:"intervalle"`
	Fuseau     string `yaml:"fuseau"`
}

type Alertes struct {
	ConfirmationEchecs int           `yaml:"confirmation_echecs"`
	Canaux             []CanalAlerte `yaml:"canaux"`
}

type CanalAlerte struct {
	Nom  string `yaml:"nom"`
	Type string `yaml:"type"` // webhook, mattermost, discord, ntfy
	URL  string `yaml:"url"`
}

type Groupe struct {
	Nom    string  `yaml:"nom"`
	Sondes []Sonde `yaml:"sondes"`
}

type Sonde struct {
	ID            string   `yaml:"-"`
	Nom           string   `yaml:"nom"`
	Type          string   `yaml:"type"` // http, tcp, dns, adguard, docker, docker_conteneur, ping, tls, systeme, temperature
	Cible         string   `yaml:"cible"`
	URL           string   `yaml:"url"`
	CodeAttendu   int      `yaml:"code_attendu"`
	VerifierTLS   bool     `yaml:"verifier_tls"`
	NomServeur    string   `yaml:"nom_serveur"`
	JoursAlerte   int      `yaml:"jours_alerte"`
	JoursCritique int      `yaml:"jours_critique"`
	Serveur       string   `yaml:"serveur"`
	Domaine       string   `yaml:"domaine"`
	Socket        string   `yaml:"socket"`
	Conteneur     string   `yaml:"conteneur"`
	Ignorer       []string `yaml:"ignorer"`
	Utilisateur   string   `yaml:"utilisateur"`
	MotDePasse    string   `yaml:"mot_de_passe"`
	CheminProc    string   `yaml:"chemin_proc"`
	CheminDisque  string   `yaml:"chemin_disque"`
	CheminSys     string   `yaml:"chemin_sys"`
	SeuilCPU      int      `yaml:"seuil_cpu"`
	SeuilRAM      int      `yaml:"seuil_ram"`
	SeuilDisque   int      `yaml:"seuil_disque"`
	SeuilNVMe     int      `yaml:"seuil_nvme"`
}

var nonSlug = regexp.MustCompile(`[^a-z0-9]+`)

func slug(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	s = nonSlug.ReplaceAllString(s, "-")
	return strings.Trim(s, "-")
}

func Charger(chemin string) (*Config, error) {
	brut, err := os.ReadFile(chemin)
	if err != nil {
		return nil, fmt.Errorf("lecture configuration %s : %w", chemin, err)
	}
	etendu := os.ExpandEnv(string(brut))

	var cfg Config
	if err := yaml.Unmarshal([]byte(etendu), &cfg); err != nil {
		return nil, fmt.Errorf("analyse YAML : %w", err)
	}

	if cfg.General.Nom == "" {
		cfg.General.Nom = "Loupe"
	}
	if cfg.General.SousTitre == "" {
		cfg.General.SousTitre = "Surveillance d'infrastructure"
	}
	if cfg.General.Intervalle == "" {
		cfg.General.Intervalle = "30s"
	}
	if cfg.Alertes.ConfirmationEchecs <= 0 {
		cfg.Alertes.ConfirmationEchecs = 2
	}

	for gi := range cfg.Groupes {
		for si := range cfg.Groupes[gi].Sondes {
			s := &cfg.Groupes[gi].Sondes[si]
			s.ID = fmt.Sprintf("%s:%s:%d", slug(cfg.Groupes[gi].Nom), slug(s.Nom), si)
		}
	}

	return &cfg, nil
}

func (c *Config) IntervalleDuration() time.Duration {
	d, err := time.ParseDuration(c.General.Intervalle)
	if err != nil || d < 5*time.Second {
		return 30 * time.Second
	}
	return d
}
