package config

import (
	"bytes"
	"fmt"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

type Config struct {
	General      General      `yaml:"general" json:"general"`
	StatutPublic StatutPublic `yaml:"statut_public,omitempty" json:"statut_public"`
	Maintenance  Maintenance  `yaml:"maintenance,omitempty" json:"maintenance"`
	Alertes      Alertes      `yaml:"alertes" json:"alertes"`
	Groupes      []Groupe     `yaml:"groupes" json:"groupes"`
}

type General struct {
	Nom        string `yaml:"nom" json:"nom"`
	SousTitre  string `yaml:"sous_titre" json:"sous_titre"`
	Intervalle string `yaml:"intervalle" json:"intervalle"`
	Fuseau     string `yaml:"fuseau,omitempty" json:"fuseau"`
	Theme      string `yaml:"theme,omitempty" json:"theme"`
	// AccesPrive protège le tableau de bord (/api/etat, /api/sonde, /api/flux,
	// /api/incidents) derrière la session /admin. Défaut : true (audit L3 —
	// les routes ne divulguent plus la topologie interne par défaut). La page
	// publique /statut n'est pas impactée. Mettre explicitement false pour un
	// dashboard public.
	AccesPrive     *bool `yaml:"acces_prive,omitempty" json:"acces_prive,omitempty"`
	RetentionJours int   `yaml:"retention_jours,omitempty" json:"retention_jours"`
}

// EstAccesPrive : le mode privé est activé par défaut.
func (g General) EstAccesPrive() bool {
	return boolVal(g.AccesPrive, true)
}

func (g General) RetentionEffective() int {
	if g.RetentionJours <= 0 {
		return 30
	}
	if g.RetentionJours > 365 {
		return 365
	}
	return g.RetentionJours
}

type OptionsStatutPublic struct {
	AfficherLatence        bool `json:"afficher_latence"`
	AfficherDisponibilite  bool `json:"afficher_disponibilite"`
	AfficherHistorique     bool `json:"afficher_historique"`
	AfficherBandeauGlobal  bool `json:"afficher_bandeau_global"`
	AfficherMaintenance    bool `json:"afficher_maintenance"`
	AfficherGroupes        bool `json:"afficher_groupes"`
	AfficherSelecteurTheme bool `json:"afficher_selecteur_theme"`
	AfficherCompteurs      bool `json:"afficher_compteurs"`
}

type StatutPublic struct {
	Actif                  *bool  `yaml:"actif,omitempty" json:"actif"`
	Titre                  string `yaml:"titre,omitempty" json:"titre"`
	SousTitre              string `yaml:"sous_titre,omitempty" json:"sous_titre"`
	AfficherLatence        bool   `yaml:"afficher_latence,omitempty" json:"afficher_latence"`
	AfficherDisponibilite  *bool  `yaml:"afficher_disponibilite,omitempty" json:"afficher_disponibilite"`
	AfficherHistorique     *bool  `yaml:"afficher_historique,omitempty" json:"afficher_historique"`
	AfficherBandeauGlobal  *bool  `yaml:"afficher_bandeau_global,omitempty" json:"afficher_bandeau_global"`
	AfficherMaintenance    *bool  `yaml:"afficher_maintenance,omitempty" json:"afficher_maintenance"`
	AfficherGroupes        *bool  `yaml:"afficher_groupes,omitempty" json:"afficher_groupes"`
	AfficherSelecteurTheme *bool  `yaml:"afficher_selecteur_theme,omitempty" json:"afficher_selecteur_theme"`
	AfficherCompteurs      *bool  `yaml:"afficher_compteurs,omitempty" json:"afficher_compteurs"`
}

type Maintenance struct {
	Active   bool                 `yaml:"active" json:"active"`
	Motif    string               `yaml:"motif,omitempty" json:"motif,omitempty"`
	FinUnix  int64                `yaml:"fin_unix,omitempty" json:"fin_unix,omitempty"`
	Fenetres []FenetreMaintenance `yaml:"fenetres,omitempty" json:"fenetres,omitempty"`
}

type FenetreMaintenance struct {
	Nom     string   `yaml:"nom" json:"nom"`
	Jours   []string `yaml:"jours,omitempty" json:"jours,omitempty"`
	Debut   string   `yaml:"debut" json:"debut"`
	Fin     string   `yaml:"fin" json:"fin"`
	Actif   bool     `yaml:"actif" json:"actif"`
	Groupes []string `yaml:"groupes,omitempty" json:"groupes,omitempty"`
}

type Alertes struct {
	ConfirmationEchecs int           `yaml:"confirmation_echecs" json:"confirmation_echecs"`
	Canaux             []CanalAlerte `yaml:"canaux,omitempty" json:"canaux"`
}

type CanalAlerte struct {
	Nom  string `yaml:"nom" json:"nom"`
	Type string `yaml:"type" json:"type"`
	URL  string `yaml:"url" json:"url"`
}

type Groupe struct {
	Nom    string  `yaml:"nom" json:"nom"`
	Sondes []Sonde `yaml:"sondes" json:"sondes"`
}

type Sonde struct {
	StartTLS bool `yaml:"starttls,omitempty" json:"starttls,omitempty"`
	ID            string   `yaml:"-" json:"id,omitempty"`
	Nom           string   `yaml:"nom" json:"nom"`
	Type          string   `yaml:"type" json:"type"`
	Publique      *bool    `yaml:"publique,omitempty" json:"publique,omitempty"`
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
	SeuilNVMe       int      `yaml:"seuil_nvme,omitempty" json:"seuil_nvme,omitempty"`
	SeuilTempCPU    int      `yaml:"seuil_temp_cpu,omitempty" json:"seuil_temp_cpu,omitempty"`
	AgentID         string   `yaml:"agent_id,omitempty" json:"agent_id,omitempty"`
	AgentSecret     string   `yaml:"agent_secret,omitempty" json:"agent_secret,omitempty"`
	DelaiExpiration int      `yaml:"delai_expiration,omitempty" json:"delai_expiration,omitempty"`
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

func boolPtr(v bool) *bool { return &v }

func boolVal(b *bool, defaut bool) bool {
	if b == nil {
		return defaut
	}
	return *b
}

func (sp StatutPublic) EstActif() bool {
	return boolVal(sp.Actif, true)
}

func (sp StatutPublic) Options() OptionsStatutPublic {
	return OptionsStatutPublic{
		AfficherLatence:        sp.AfficherLatence,
		AfficherDisponibilite:  boolVal(sp.AfficherDisponibilite, true),
		AfficherHistorique:     boolVal(sp.AfficherHistorique, true),
		AfficherBandeauGlobal:  boolVal(sp.AfficherBandeauGlobal, true),
		AfficherMaintenance:    boolVal(sp.AfficherMaintenance, true),
		AfficherGroupes:        boolVal(sp.AfficherGroupes, true),
		AfficherSelecteurTheme: boolVal(sp.AfficherSelecteurTheme, true),
		AfficherCompteurs:      boolVal(sp.AfficherCompteurs, true),
	}
}

func estHotePrive(host string) bool {
	h := strings.ToLower(strings.TrimSpace(host))
	if h == "" || h == "localhost" || strings.HasSuffix(h, ".local") || strings.HasSuffix(h, ".arpa") || strings.HasSuffix(h, ".internal") {
		return true
	}
	if !strings.Contains(h, ".") {
		return true
	}
	if ip := net.ParseIP(h); ip != nil {
		return ip.IsPrivate() || ip.IsLoopback() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast()
	}
	return false
}

func EstSondePublique(s Sonde) bool {
	if s.Publique != nil {
		return *s.Publique
	}
	t := strings.ToLower(strings.TrimSpace(s.Type))
	if t != "http" && t != "https" && t != "pangolin" {
		return false
	}
	raw := strings.TrimSpace(s.URL)
	if raw == "" {
		return false
	}
	u, err := url.Parse(raw)
	if err != nil || u.Hostname() == "" {
		return false
	}
	return !estHotePrive(u.Hostname())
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

	if cfg.StatutPublic.Actif == nil {
		cfg.StatutPublic.Actif = boolPtr(true)
	}
	if cfg.StatutPublic.AfficherDisponibilite == nil {
		cfg.StatutPublic.AfficherDisponibilite = boolPtr(true)
	}
	if cfg.StatutPublic.AfficherHistorique == nil {
		cfg.StatutPublic.AfficherHistorique = boolPtr(true)
	}
	if cfg.StatutPublic.AfficherBandeauGlobal == nil {
		cfg.StatutPublic.AfficherBandeauGlobal = boolPtr(true)
	}
	if cfg.StatutPublic.AfficherMaintenance == nil {
		cfg.StatutPublic.AfficherMaintenance = boolPtr(true)
	}
	if cfg.StatutPublic.AfficherGroupes == nil {
		cfg.StatutPublic.AfficherGroupes = boolPtr(true)
	}
	if cfg.StatutPublic.AfficherSelecteurTheme == nil {
		cfg.StatutPublic.AfficherSelecteurTheme = boolPtr(true)
	}
	if cfg.StatutPublic.AfficherCompteurs == nil {
		cfg.StatutPublic.AfficherCompteurs = boolPtr(true)
	}
	if strings.TrimSpace(cfg.StatutPublic.Titre) == "" {
		cfg.StatutPublic.Titre = "Statut des services"
	}
	if strings.TrimSpace(cfg.StatutPublic.SousTitre) == "" {
		cfg.StatutPublic.SousTitre = "Disponibilité en temps réel"
	}

	if cfg.Maintenance.Fenetres == nil {
		cfg.Maintenance.Fenetres = []FenetreMaintenance{}
	}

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
	for fi, f := range cfg.Maintenance.Fenetres {
		if _, err := parseHeureMinute(f.Debut); err != nil {
			return fmt.Errorf("fenêtre de maintenance #%d : heure de début invalide (%w)", fi+1, err)
		}
		if _, err := parseHeureMinute(f.Fin); err != nil {
			return fmt.Errorf("fenêtre de maintenance #%d : heure de fin invalide (%w)", fi+1, err)
		}
	}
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
		return fmt.Errorf("création fichier temporaire dans %s impossible (vérifier montage sans :ro et droits UID 1000) : %w", dir, err)
	}
	tmpName := tmp.Name()
	if err := tmp.Chmod(0o600); err != nil {
		tmp.Close()
		_ = os.Remove(tmpName)
		return fmt.Errorf("permissions 0600 temporaire : %w", err)
	}
	if _, err := tmp.Write(contenu); err != nil {
		tmp.Close()
		_ = os.Remove(tmpName)
		return fmt.Errorf("écriture temporaire : %w", err)
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmpName)
		return fmt.Errorf("fermeture temporaire : %w", err)
	}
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
		contenu = etendreEnvSecurise(contenu)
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

// variablesInterditesExpansion : clés sensibles jamais injectables dans
// loupe.yml via ${VAR} (audit L1 : empêcher qu'un motif de sonde malveillant
// exfiltre un secret d'administration ou d'agent).
var variablesInterditesExpansion = []string{
	"LOUPE_ADMIN_PASS", "LOUPE_ADMIN_USER", "LOUPE_TRUST_PROXY",
	"LOUPE_STATUT_HOST", "AGENT_SECRET", "AGENT_ID",
}

func getenvSecurise(cle string) string {
	k := strings.TrimSpace(cle)
	for _, interdite := range variablesInterditesExpansion {
		if k == interdite {
			return ""
		}
	}
	return os.Getenv(k)
}

func etendreEnvSecurise(s string) string {
	const marqueur = "\x00LOUPE_DOLLAR\x00"
	protege := strings.ReplaceAll(s, "$$", marqueur)
	etendu := os.Expand(protege, getenvSecurise)
	return strings.ReplaceAll(etendu, marqueur, "$")
}

func EtendreSonde(s Sonde) Sonde {
	s.Cible = etendreEnvSecurise(s.Cible)
	s.URL = etendreEnvSecurise(s.URL)
	s.CibleInterne = etendreEnvSecurise(s.CibleInterne)
	s.SitePangolin = etendreEnvSecurise(s.SitePangolin)
	s.NomServeur = etendreEnvSecurise(s.NomServeur)
	s.Serveur = etendreEnvSecurise(s.Serveur)
	s.Domaine = etendreEnvSecurise(s.Domaine)
	s.Socket = etendreEnvSecurise(s.Socket)
	s.Conteneur = etendreEnvSecurise(s.Conteneur)
	s.Utilisateur = etendreEnvSecurise(s.Utilisateur)
	s.MotDePasse = etendreEnvSecurise(s.MotDePasse)
	s.CheminProc = etendreEnvSecurise(s.CheminProc)
	s.CheminDisque = etendreEnvSecurise(s.CheminDisque)
	s.CheminSys = etendreEnvSecurise(s.CheminSys)
	s.AgentID = etendreEnvSecurise(s.AgentID)
	s.AgentSecret = etendreEnvSecurise(s.AgentSecret)
	return s
}

func (c *Config) IntervalleDuration() time.Duration {
	d, err := time.ParseDuration(c.General.Intervalle)
	if err != nil || d < 5*time.Second {
		return 30 * time.Second
	}
	return d
}
