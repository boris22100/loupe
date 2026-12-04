package config

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

type Config struct {
	General General  `yaml:"general" json:"general"`
	Alertes Alertes  `yaml:"alertes" json:"alertes"`
	Groupes []Groupe `yaml:"groupes" json:"groupes"`
}

type General struct {
	Nom        string `yaml:"nom" json:"nom"`
	SousTitre  string `yaml:"sous_titre" json:"sous_titre"`
	Intervalle string `yaml:"intervalle" json:"intervalle"`
	Fuseau     string `yaml:"fuseau,omitempty" json:"fuseau"`
	Theme      string `yaml:"theme,omitempty" json:"theme"`
}

type Alertes struct {
	ConfirmationEchecs int           `yaml:"confirmation_echecs" json:"confirmation_echecs"`
	Canaux             []CanalAlerte `yaml:"canaux,omitempty" json:"canaux"`
}

type CanalAlerte struct {
	Nom  string `yaml:"nom" json:"nom"`
	Type string `yaml:"type" json:"type"` // webhook, mattermost, discord, ntfy
	URL  string `yaml:"url" json:"url"`
}

type Groupe struct {
	Nom    string  `yaml:"nom" json:"nom"`
	Sondes []Sonde `yaml:"sondes" json:"sondes"`
}

type Sonde struct {
	ID            string   `yaml:"-" json:"id,omitempty"`
	Nom           string   `yaml:"nom" json:"nom"`
	Type          string   `yaml:"type" json:"type"` // http, tcp, dns, adguard, docker, docker_conteneur, ping, tls, systeme, temperature, pangolin
	Cible         string   `yaml:"cible,omitempty" json:"cible,omitempty"`
	URL           string   `yaml:"url,omitempty" json:"url,omitempty"`
	CodeAttendu   int      `yaml:"code_attendu,omitempty" json:"code_attendu,omitempty"`
	VerifierTLS   bool     `yaml:"verifier_tls,omitempty" json:"verifier_tls,omitempty"`
	CibleInterne  string   `yaml:"cible_interne,omitempty" json:"cible_interne,omitempty"`
	SSOActif      bool     `yaml:"sso_actif,omitempty" json:"sso_actif,omitempty"`
	SitePangolin  string   `yaml:"site_pangolin,omitempty" json:"site_pangolin,omitempty"`
	NomServeur    string   `yaml:"nom_serveur,omitempty" json:"nom_serveur,omitempty"`
	JoursAlerte   int      `yaml:"jours_alerte,omitempty" json:"jours_alerte,omitempty"`
	JoursCritique int      `yaml:"jours_critique,omitempty" json:"jours_critique,omitempty"`
	Serveur       string   `yaml:"serveur,omitempty" json:"serveur,omitempty"`
	Domaine       string   `yaml:"domaine,omitempty" json:"domaine,omitempty"`
	Socket        string   `yaml:"socket,omitempty" json:"socket,omitempty"`
	Conteneur     string   `yaml:"conteneur,omitempty" json:"conteneur,omitempty"`
	Ignorer       []string `yaml:"ignorer,omitempty" json:"ignorer,omitempty"`
	Utilisateur   string   `yaml:"utilisateur,omitempty" json:"utilisateur,omitempty"`
	MotDePasse    string   `yaml:"mot_de_passe,omitempty" json:"mot_de_passe,omitempty"`
	CheminProc    string   `yaml:"chemin_proc,omitempty" json:"chemin_proc,omitempty"`
	CheminDisque  string   `yaml:"chemin_disque,omitempty" json:"chemin_disque,omitempty"`
	CheminSys     string   `yaml:"chemin_sys,omitempty" json:"chemin_sys,omitempty"`
	SeuilCPU      int      `yaml:"seuil_cpu,omitempty" json:"seuil_cpu,omitempty"`
	SeuilRAM      int      `yaml:"seuil_ram,omitempty" json:"seuil_ram,omitempty"`
	SeuilDisque   int      `yaml:"seuil_disque,omitempty" json:"seuil_disque,omitempty"`
	SeuilNVMe     int      `yaml:"seuil_nvme,omitempty" json:"seuil_nvme,omitempty"`
}

var nonSlug = regexp.MustCompile(`[^a-z0-9]+`)

func slug(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	s = nonSlug.ReplaceAllString(s, "-")
	return strings.Trim(s, "-")
}

func normaliserTheme(t string) string {
	switch strings.ToLower(strings.TrimSpace(t)) {
	case "sombre", "clair", "bowiz":
		return strings.ToLower(strings.TrimSpace(t))
	default:
		return "bowiz"
	}
}

func finaliser(cfg *Config) {
	if strings.TrimSpace(cfg.General.Nom) == "" {
		cfg.General.Nom = "Loupe"
	}
	if strings.TrimSpace(cfg.General.SousTitre) == "" {
		cfg.General.SousTitre = "Surveillance d'infrastructure"
	}
	if strings.TrimSpace(cfg.General.Intervalle) == "" {
		cfg.General.Intervalle = "30s"
	}
	if strings.TrimSpace(cfg.General.Fuseau) == "" {
		cfg.General.Fuseau = "Europe/Paris"
	}
	cfg.General.Theme = normaliserTheme(cfg.General.Theme)

	if cfg.Alertes.ConfirmationEchecs <= 0 {
		cfg.Alertes.ConfirmationEchecs = 2
	}
	if cfg.Alertes.Canaux == nil {
		cfg.Alertes.Canaux = []CanalAlerte{}
	}
	if cfg.Groupes == nil {
		cfg.Groupes = []Groupe{}
	}

	for gi := range cfg.Groupes {
		if cfg.Groupes[gi].Sondes == nil {
			cfg.Groupes[gi].Sondes = []Sonde{}
		}
		for si := range cfg.Groupes[gi].Sondes {
			s := &cfg.Groupes[gi].Sondes[si]
			s.ID = fmt.Sprintf("%s:%s:%d", slug(cfg.Groupes[gi].Nom), slug(s.Nom), si)
		}
	}
}

func validerConfig(cfg *Config) error {
	for gi, g := range cfg.Groupes {
		if strings.TrimSpace(g.Nom) == "" {
			return fmt.Errorf("le groupe #%d n'a pas de nom", gi+1)
		}
		for si, s := range g.Sondes {
			if strings.TrimSpace(s.Nom) == "" {
				return fmt.Errorf("une sonde du groupe %q (#%d) n'a pas de nom", g.Nom, si+1)
			}
			if strings.TrimSpace(s.Type) == "" {
				return fmt.Errorf("la sonde %q n'a pas de type", s.Nom)
			}
		}
	}
	return nil
}

func ecrireAtomique(chemin string, contenu []byte) error {
	dir := filepath.Dir(chemin)
	tmp, err := os.CreateTemp(dir, ".loupe-*.yml.tmp")
	if err != nil {
		if writeErr := os.WriteFile(chemin, contenu, 0o644); writeErr != nil {
			return fmt.Errorf("écriture %s impossible (vérifier montage sans :ro et droits UID 1000) : %w", chemin, writeErr)
		}
		return nil
	}
	tmpName := tmp.Name()
	if _, err := tmp.Write(contenu); err != nil {
		tmp.Close()
		_ = os.Remove(tmpName)
		return fmt.Errorf("écriture temporaire : %w", err)
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmpName)
		return fmt.Errorf("fermeture temporaire : %w", err)
	}
	_ = os.Chmod(tmpName, 0o644)

	if err := os.Rename(tmpName, chemin); err != nil {
		_ = os.Remove(tmpName)
		return fmt.Errorf("remplacement atomique %s : %w", chemin, err)
	}
	return nil
}

func chargerFichier(chemin string, expandEnv bool) (*Config, error) {
	brut, err := os.ReadFile(chemin)
	if err != nil {
		return nil, fmt.Errorf("lecture configuration %s : %w", chemin, err)
	}
	contenu := string(brut)
	if expandEnv {
		contenu = os.ExpandEnv(contenu)
	}

	var cfg Config
	if err := yaml.Unmarshal([]byte(contenu), &cfg); err != nil {
		return nil, fmt.Errorf("analyse YAML : %w", err)
	}
	finaliser(&cfg)
	return &cfg, nil
}

func Charger(chemin string) (*Config, error) {
	return chargerFichier(chemin, true)
}

func ChargerBrut(chemin string) (*Config, error) {
	return chargerFichier(chemin, false)
}

func Sauvegarder(chemin string, cfg *Config) error {
	if cfg == nil {
		return fmt.Errorf("configuration vide")
	}
	finaliser(cfg)
	if err := validerConfig(cfg); err != nil {
		return err
	}

	var buf bytes.Buffer
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	if err := enc.Encode(cfg); err != nil {
		return fmt.Errorf("encodage YAML : %w", err)
	}
	_ = enc.Close()

	return ecrireAtomique(chemin, buf.Bytes())
}

func ValiderEtSauvegarderYAML(chemin string, brut []byte) (*Config, error) {
	if len(bytes.TrimSpace(brut)) == 0 {
		return nil, fmt.Errorf("fichier YAML vide")
	}
	var cfgTest Config
	if err := yaml.Unmarshal(brut, &cfgTest); err != nil {
		return nil, fmt.Errorf("syntaxe YAML invalide : %w", err)
	}
	finaliser(&cfgTest)
	if err := validerConfig(&cfgTest); err != nil {
		return nil, err
	}
	if err := ecrireAtomique(chemin, brut); err != nil {
		return nil, err
	}
	return Charger(chemin)
}

func EtendreSonde(s Sonde) Sonde {
	s.Cible = os.ExpandEnv(s.Cible)
	s.URL = os.ExpandEnv(s.URL)
	s.CibleInterne = os.ExpandEnv(s.CibleInterne)
	s.SitePangolin = os.ExpandEnv(s.SitePangolin)
	s.NomServeur = os.ExpandEnv(s.NomServeur)
	s.Serveur = os.ExpandEnv(s.Serveur)
	s.Domaine = os.ExpandEnv(s.Domaine)
	s.Socket = os.ExpandEnv(s.Socket)
	s.Conteneur = os.ExpandEnv(s.Conteneur)
	s.Utilisateur = os.ExpandEnv(s.Utilisateur)
	s.MotDePasse = os.ExpandEnv(s.MotDePasse)
	s.CheminProc = os.ExpandEnv(s.CheminProc)
	s.CheminDisque = os.ExpandEnv(s.CheminDisque)
	s.CheminSys = os.ExpandEnv(s.CheminSys)
	return s
}

func (c *Config) IntervalleDuration() time.Duration {
	d, err := time.ParseDuration(c.General.Intervalle)
	if err != nil || d < 5*time.Second {
		return 30 * time.Second
	}
	return d
}
