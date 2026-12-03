#!/usr/bin/env bash
set -euo pipefail

if [[ ! -f "docker-compose.yml" ]]; then
  echo "Erreur : lance ce script depuis la racine du dépôt loupe/." >&2
  exit 1
fi

rm -rf backend
mkdir -p cmd/loupe internal/{config,probe,storage,alert,engine,server} frontend

cat << 'EOF' > go.mod
module github.com/boris22100/loupe

go 1.23
EOF

cat << 'EOF' > internal/config/config.go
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
	ID          string `yaml:"-"`
	Nom         string `yaml:"nom"`
	Type        string `yaml:"type"` // http, tcp, dns, adguard, docker
	Cible       string `yaml:"cible"`
	URL         string `yaml:"url"`
	CodeAttendu int    `yaml:"code_attendu"`
	VerifierTLS bool   `yaml:"verifier_tls"`
	Serveur     string `yaml:"serveur"`
	Domaine     string `yaml:"domaine"`
	Socket      string `yaml:"socket"`
	Utilisateur string `yaml:"utilisateur"`
	MotDePasse  string `yaml:"mot_de_passe"`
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
EOF

cat << 'EOF' > internal/storage/sqlite.go
package storage

import (
	"database/sql"
	"fmt"
	"time"

	_ "modernc.org/sqlite"
)

type Store struct {
	db *sql.DB
}

type Releve struct {
	SondeID   string
	Statut    string
	LatenceMs int64
	Detail    string
	Valeur    string
	Date      time.Time
}

func Ouvrir(chemin string) (*Store, error) {
	db, err := sql.Open("sqlite", chemin)
	if err != nil {
		return nil, fmt.Errorf("ouverture sqlite : %w", err)
	}
	db.SetMaxOpenConns(1)

	pragmas := []string{
		"PRAGMA journal_mode=WAL;",
		"PRAGMA synchronous=NORMAL;",
		"PRAGMA busy_timeout=5000;",
		"PRAGMA temp_store=MEMORY;",
	}
	for _, p := range pragmas {
		if _, err := db.Exec(p); err != nil {
			db.Close()
			return nil, fmt.Errorf("pragma %s : %w", p, err)
		}
	}

	schema := `
	CREATE TABLE IF NOT EXISTS releves (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		sonde_id TEXT NOT NULL,
		statut TEXT NOT NULL,
		latence_ms INTEGER NOT NULL,
		detail TEXT NOT NULL,
		valeur TEXT NOT NULL,
		horodatage INTEGER NOT NULL
	);
	CREATE INDEX IF NOT EXISTS idx_releves_sonde_date ON releves(sonde_id, horodatage DESC);
	`
	if _, err := db.Exec(schema); err != nil {
		db.Close()
		return nil, fmt.Errorf("création schéma : %w", err)
	}

	return &Store{db: db}, nil
}

func (s *Store) Fermer() error {
	return s.db.Close()
}

func (s *Store) Enregistrer(r Releve) error {
	_, err := s.db.Exec(
		`INSERT INTO releves (sonde_id, statut, latence_ms, detail, valeur, horodatage) VALUES (?, ?, ?, ?, ?, ?)`,
		r.SondeID, r.Statut, r.LatenceMs, r.Detail, r.Valeur, r.Date.Unix(),
	)
	return err
}

func (s *Store) Historique(sondeID string, limite int) ([]string, error) {
	rows, err := s.db.Query(
		`SELECT statut FROM releves WHERE sonde_id = ? ORDER BY id DESC LIMIT ?`,
		sondeID, limite,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var inv []string
	for rows.Next() {
		var st string
		if err := rows.Scan(&st); err != nil {
			return nil, err
		}
		inv = append(inv, st)
	}

	// Inversion pour afficher du plus ancien (gauche) au plus récent (droite)
	for i, j := 0, len(inv)-1; i < j; i, j = i+1, j-1 {
		inv[i], inv[j] = inv[j], inv[i]
	}
	return inv, nil
}

func (s *Store) Purger(jours int) error {
	limite := time.Now().AddDate(0, 0, -jours).Unix()
	_, err := s.db.Exec(`DELETE FROM releves WHERE horodatage < ?`, limite)
	return err
}
EOF

cat << 'EOF' > internal/probe/probe.go
package probe

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/boris22100/loupe/internal/config"
)

type Resultat struct {
	Statut    string `json:"statut"` // ok, degrade, erreur
	LatenceMs int64  `json:"latence_ms"`
	Detail    string `json:"detail"`
	Valeur    string `json:"valeur"`
}

func Executer(ctx context.Context, s config.Sonde) Resultat {
	switch strings.ToLower(s.Type) {
	case "http", "https":
		return checkHTTP(ctx, s)
	case "tcp":
		return checkTCP(ctx, s)
	case "dns":
		return checkDNS(ctx, s)
	case "adguard":
		return checkAdGuard(ctx, s)
	case "docker":
		return checkDocker(ctx, s)
	default:
		return Resultat{
			Statut: "erreur",
			Detail: fmt.Sprintf("type de sonde inconnu : %s", s.Type),
		}
	}
}

func checkHTTP(ctx context.Context, s config.Sonde) Resultat {
	debut := time.Now()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, s.URL, nil)
	if err != nil {
		return Resultat{Statut: "erreur", Detail: "URL invalide"}
	}
	req.Header.Set("User-Agent", "Loupe/0.1")

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	ms := time.Since(debut).Milliseconds()
	if err != nil {
		return Resultat{Statut: "erreur", LatenceMs: ms, Detail: "injoignable"}
	}
	defer resp.Body.Close()

	attendu := s.CodeAttendu
	if attendu == 0 {
		attendu = http.StatusOK
	}

	if resp.StatusCode != attendu {
		return Resultat{
			Statut:    "erreur",
			LatenceMs: ms,
			Valeur:    fmt.Sprintf("%d ms", ms),
			Detail:    fmt.Sprintf("HTTP %d (attendu %d)", resp.StatusCode, attendu),
		}
	}

	detail := fmt.Sprintf("HTTP %d", resp.StatusCode)
	statut := "ok"
	if s.VerifierTLS && resp.TLS != nil && len(resp.TLS.PeerCertificates) > 0 {
		jours := int(time.Until(resp.TLS.PeerCertificates[0].NotAfter).Hours() / 24)
		if jours <= 14 {
			statut = "degrade"
			detail = fmt.Sprintf("HTTP %d · TLS expire dans %d j", resp.StatusCode, jours)
		} else {
			detail = fmt.Sprintf("HTTP %d · TLS valide (%d j)", resp.StatusCode, jours)
		}
	}

	return Resultat{
		Statut:    statut,
		LatenceMs: ms,
		Valeur:    fmt.Sprintf("%d ms", ms),
		Detail:    detail,
	}
}

func checkTCP(ctx context.Context, s config.Sonde) Resultat {
	debut := time.Now()
	d := net.Dialer{Timeout: 5 * time.Second}
	conn, err := d.DialContext(ctx, "tcp", s.Cible)
	ms := time.Since(debut).Milliseconds()
	if err != nil {
		return Resultat{Statut: "erreur", LatenceMs: ms, Detail: fmt.Sprintf("%s ne répond pas", s.Cible)}
	}
	conn.Close()

	return Resultat{
		Statut:    "ok",
		LatenceMs: ms,
		Valeur:    fmt.Sprintf("%d ms", ms),
		Detail:    fmt.Sprintf("%s répond", s.Cible),
	}
}

func checkDNS(ctx context.Context, s config.Sonde) Resultat {
	serveur := s.Serveur
	if _, _, err := net.SplitHostPort(serveur); err != nil {
		serveur = net.JoinHostPort(serveur, "53")
	}

	r := &net.Resolver{
		PreferGo: true,
		Dial: func(ctx context.Context, network, _ string) (net.Conn, error) {
			d := net.Dialer{Timeout: 5 * time.Second}
			return d.DialContext(ctx, network, serveur)
		},
	}

	debut := time.Now()
	ips, err := r.LookupHost(ctx, s.Domaine)
	ms := time.Since(debut).Milliseconds()
	if err != nil || len(ips) == 0 {
		return Resultat{Statut: "erreur", LatenceMs: ms, Detail: fmt.Sprintf("échec résolution %s", s.Domaine)}
	}

	return Resultat{
		Statut:    "ok",
		LatenceMs: ms,
		Valeur:    fmt.Sprintf("%d ms", ms),
		Detail:    fmt.Sprintf("%s → %s", s.Domaine, ips[0]),
	}
}

func checkAdGuard(ctx context.Context, s config.Sonde) Resultat {
	debut := time.Now()
	endpoint := strings.TrimRight(s.URL, "/") + "/control/stats"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return Resultat{Statut: "erreur", Detail: "URL AdGuard invalide"}
	}
	if s.Utilisateur != "" {
		req.SetBasicAuth(s.Utilisateur, s.MotDePasse)
	}

	client := &http.Client{Timeout: 6 * time.Second}
	resp, err := client.Do(req)
	ms := time.Since(debut).Milliseconds()
	if err != nil {
		return Resultat{Statut: "erreur", LatenceMs: ms, Detail: "API AdGuard injoignable"}
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return Resultat{Statut: "erreur", LatenceMs: ms, Detail: fmt.Sprintf("API AdGuard HTTP %d", resp.StatusCode)}
	}

	var stats struct {
		Queries int     `json:"num_dns_queries"`
		Blocked int     `json:"num_blocked_filtering"`
		AvgTime float64 `json:"avg_processing_time"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&stats); err != nil {
		return Resultat{Statut: "erreur", LatenceMs: ms, Detail: "réponse AdGuard illisible"}
	}

	var pct float64
	if stats.Queries > 0 {
		pct = (float64(stats.Blocked) / float64(stats.Queries)) * 100
	}
	pctStr := strings.ReplaceAll(fmt.Sprintf("%.1f %% bloqués", pct), ".", ",")
	moyStr := strings.ReplaceAll(fmt.Sprintf("%.1f ms", stats.AvgTime*1000), ".", ",")

	return Resultat{
		Statut:    "ok",
		LatenceMs: ms,
		Valeur:    pctStr,
		Detail:    fmt.Sprintf("%d requêtes · %s moy.", stats.Queries, moyStr),
	}
}

func checkDocker(ctx context.Context, s config.Sonde) Resultat {
	socket := s.Socket
	if socket == "" {
		socket = "/var/run/docker.sock"
	}

	client := &http.Client{
		Timeout: 5 * time.Second,
		Transport: &http.Transport{
			DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
				var d net.Dialer
				return d.DialContext(ctx, "unix", socket)
			},
		},
	}

	debut := time.Now()
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, "http://docker/containers/json?all=1", nil)
	resp, err := client.Do(req)
	ms := time.Since(debut).Milliseconds()
	if err != nil {
		return Resultat{Statut: "erreur", LatenceMs: ms, Detail: "socket Docker inaccessible"}
	}
	defer resp.Body.Close()

	var conteneurs []struct {
		State string `json:"State"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&conteneurs); err != nil {
		return Resultat{Statut: "erreur", LatenceMs: ms, Detail: "lecture Docker impossible"}
	}

	actifs := 0
	for _, c := range conteneurs {
		if c.State == "running" {
			actifs++
		}
	}
	total := len(conteneurs)
	statut := "ok"
	if total == 0 || actifs < total {
		statut = "degrade"
	}

	return Resultat{
		Statut:    statut,
		LatenceMs: ms,
		Valeur:    fmt.Sprintf("%d/%d", actifs, total),
		Detail:    fmt.Sprintf("%d actifs sur %d conteneurs", actifs, total),
	}
}
EOF

cat << 'EOF' > internal/alert/alert.go
package alert

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/boris22100/loupe/internal/config"
)

type Gestionnaire struct {
	cfg     config.Alertes
	mu      sync.Mutex
	echecs  map[string]int
	enAlerte map[string]bool
	client  *http.Client
}

func Nouveau(cfg config.Alertes) *Gestionnaire {
	return &Gestionnaire{
		cfg:      cfg,
		echecs:   make(map[string]int),
		enAlerte: make(map[string]bool),
		client:   &http.Client{Timeout: 8 * time.Second},
	}
}

func (g *Gestionnaire) Evaluer(ctx context.Context, groupe, sondeID, nomSonde, statut, detail string) {
	g.mu.Lock()
	var message string
	var titre string

	if statut == "erreur" {
		g.echecs[sondeID]++
		if g.echecs[sondeID] == g.cfg.ConfirmationEchecs && !g.enAlerte[sondeID] {
			g.enAlerte[sondeID] = true
			titre = "Loupe · Incident détecté"
			message = fmt.Sprintf("[HORS LIGNE] %s / %s — %s", groupe, nomSonde, detail)
		}
	} else {
		g.echecs[sondeID] = 0
		if g.enAlerte[sondeID] {
			g.enAlerte[sondeID] = false
			titre = "Loupe · Retour à la normale"
			message = fmt.Sprintf("[RÉTABLI] %s / %s — %s", groupe, nomSonde, detail)
		}
	}
	g.mu.Unlock()

	if message == "" {
		return
	}

	for _, canal := range g.cfg.Canaux {
		if strings.TrimSpace(canal.URL) == "" {
			continue
		}
		go g.envoyer(ctx, canal, titre, message)
	}
}

func (g *Gestionnaire) envoyer(ctx context.Context, canal config.CanalAlerte, titre, message string) {
	var body []byte
	contentType := "application/json"

	switch strings.ToLower(canal.Type) {
	case "discord":
		body, _ = json.Marshal(map[string]string{"content": message})
	case "mattermost":
		body, _ = json.Marshal(map[string]string{"text": message})
	case "ntfy":
		body = []byte(message)
		contentType = "text/plain; charset=utf-8"
	default:
		body, _ = json.Marshal(map[string]string{
			"source":  "loupe",
			"titre":   titre,
			"message": message,
			"date":    time.Now().Format(time.RFC3339),
		})
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, canal.URL, bytes.NewReader(body))
	if err != nil {
		log.Printf("alerte %s : %v", canal.Nom, err)
		return
	}
	req.Header.Set("Content-Type", contentType)
	if strings.ToLower(canal.Type) == "ntfy" {
		req.Header.Set("Title", titre)
	}

	resp, err := g.client.Do(req)
	if err != nil {
		log.Printf("envoi alerte %s : %v", canal.Nom, err)
		return
	}
	resp.Body.Close()
}
EOF

cat << 'EOF' > internal/engine/engine.go
package engine

import (
	"context"
	"log"
	"sync"
	"time"

	"github.com/boris22100/loupe/internal/alert"
	"github.com/boris22100/loupe/internal/config"
	"github.com/boris22100/loupe/internal/probe"
	"github.com/boris22100/loupe/internal/storage"
)

type EtatSonde struct {
	ID         string   `json:"id"`
	Nom        string   `json:"nom"`
	Type       string   `json:"type"`
	Statut     string   `json:"statut"`
	Detail     string   `json:"detail"`
	Valeur     string   `json:"valeur"`
	LatenceMs  int64    `json:"latence_ms"`
	Historique []string `json:"historique"`
}

type EtatGroupe struct {
	Nom    string      `json:"nom"`
	Ok     int         `json:"ok"`
	Total  int         `json:"total"`
	Sondes []EtatSonde `json:"sondes"`
}

type EtatGlobal struct {
	Nom              string       `json:"nom"`
	SousTitre        string       `json:"sous_titre"`
	IntervalleSec    int          `json:"intervalle_sec"`
	StatutGlobal     string       `json:"statut_global"` // ok, degrade, erreur
	TotalOk          int          `json:"total_ok"`
	TotalDegrade     int          `json:"total_degrade"`
	TotalErreur      int          `json:"total_erreur"`
	DernierBalayage  int64        `json:"dernier_balayage_unix"`
	DureeBalayageMs  int64        `json:"duree_balayage_ms"`
	DemarrageUnix    int64        `json:"demarrage_unix"`
	Groupes          []EtatGroupe `json:"groupes"`
}

type Moteur struct {
	cfg       *config.Config
	store     *storage.Store
	alertes   *alert.Gestionnaire
	demarrage time.Time
	mu        sync.RWMutex
	etat      EtatGlobal
	onUpdate  func(EtatGlobal)
}

func Nouveau(cfg *config.Config, store *storage.Store, onUpdate func(EtatGlobal)) *Moteur {
	return &Moteur{
		cfg:       cfg,
		store:     store,
		alertes:   alert.Nouveau(cfg.Alertes),
		demarrage: time.Now(),
		onUpdate:  onUpdate,
	}
}

func (m *Moteur) Etat() EtatGlobal {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.etat
}

func (m *Moteur) Demarrer(ctx context.Context) {
	m.balayer(ctx)

	ticker := time.NewTicker(m.cfg.IntervalleDuration())
	purgeTicker := time.NewTicker(6 * time.Hour)
	defer ticker.Stop()
	defer purgeTicker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			m.balayer(ctx)
		case <-purgeTicker.C:
			if err := m.store.Purger(7); err != nil {
				log.Printf("purge sqlite : %v", err)
			}
		}
	}
}

func (m *Moteur) balayer(ctx context.Context) {
	debut := time.Now()
	groupes := make([]EtatGroupe, len(m.cfg.Groupes))
	var wg sync.WaitGroup

	for gi, grp := range m.cfg.Groupes {
		groupes[gi] = EtatGroupe{
			Nom:    grp.Nom,
			Total:  len(grp.Sondes),
			Sondes: make([]EtatSonde, len(grp.Sondes)),
		}
		for si, sonde := range grp.Sondes {
			wg.Add(1)
			go func(gi, si int, nomGroupe string, s config.Sonde) {
				defer wg.Done()
				pCtx, cancel := context.WithTimeout(ctx, 12*time.Second)
				defer cancel()

				res := probe.Executer(pCtx, s)
				_ = m.store.Enregistrer(storage.Releve{
					SondeID:   s.ID,
					Statut:    res.Statut,
					LatenceMs: res.LatenceMs,
					Detail:    res.Detail,
					Valeur:    res.Valeur,
					Date:      time.Now(),
				})
				hist, _ := m.store.Historique(s.ID, 16)
				m.alertes.Evaluer(ctx, nomGroupe, s.ID, s.Nom, res.Statut, res.Detail)

				groupes[gi].Sondes[si] = EtatSonde{
					ID:         s.ID,
					Nom:        s.Nom,
					Type:       s.Type,
					Statut:     res.Statut,
					Detail:     res.Detail,
					Valeur:     res.Valeur,
					LatenceMs:  res.LatenceMs,
					Historique: hist,
				}
			}(gi, si, grp.Nom, sonde)
		}
	}
	wg.Wait()

	totalOk, totalDegrade, totalErreur := 0, 0, 0
	for gi := range groupes {
		okGrp := 0
		for _, s := range groupes[gi].Sondes {
			switch s.Statut {
			case "ok":
				okGrp++
				totalOk++
			case "degrade":
				totalDegrade++
			default:
				totalErreur++
			}
		}
		groupes[gi].Ok = okGrp
	}

	statutGlobal := "ok"
	if totalErreur > 0 {
		statutGlobal = "erreur"
	} else if totalDegrade > 0 {
		statutGlobal = "degrade"
	}

	nouvelEtat := EtatGlobal{
		Nom:             m.cfg.General.Nom,
		SousTitre:       m.cfg.General.SousTitre,
		IntervalleSec:   int(m.cfg.IntervalleDuration().Seconds()),
		StatutGlobal:    statutGlobal,
		TotalOk:         totalOk,
		TotalDegrade:    totalDegrade,
		TotalErreur:     totalErreur,
		DernierBalayage: time.Now().Unix(),
		DureeBalayageMs: time.Since(debut).Milliseconds(),
		DemarrageUnix:   m.demarrage.Unix(),
		Groupes:         groupes,
	}

	m.mu.Lock()
	m.etat = nouvelEtat
	m.mu.Unlock()

	if m.onUpdate != nil {
		m.onUpdate(nouvelEtat)
	}
}
EOF

cat << 'EOF' > frontend/embed.go
package frontend

import "embed"

//go:embed index.html style.css app.js
var Assets embed.FS
EOF

cat << 'EOF' > internal/server/server.go
package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/boris22100/loupe/frontend"
	"github.com/boris22100/loupe/internal/engine"
)

type Broker struct {
	mu      sync.RWMutex
	clients map[chan []byte]struct{}
}

func NouveauBroker() *Broker {
	return &Broker{clients: make(map[chan []byte]struct{})}
}

func (b *Broker) Diffuser(etat engine.EtatGlobal) {
	data, err := json.Marshal(etat)
	if err != nil {
		return
	}
	b.mu.RLock()
	defer b.mu.RUnlock()
	for ch := range b.clients {
		select {
		case ch <- data:
		default:
		}
	}
}

func (b *Broker) abonner() chan []byte {
	ch := make(chan []byte, 4)
	b.mu.Lock()
	b.clients[ch] = struct{}{}
	b.mu.Unlock()
	return ch
}

func (b *Broker) desabonner(ch chan []byte) {
	b.mu.Lock()
	delete(b.clients, ch)
	close(ch)
	b.mu.Unlock()
}

func NouveauHandler(moteur *engine.Moteur, broker *Broker) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("/sante", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	mux.HandleFunc("/api/etat", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		_ = json.NewEncoder(w).Encode(moteur.Etat())
	})

	mux.HandleFunc("/api/flux", func(w http.ResponseWriter, r *http.Request) {
		flusher, ok := w.(http.Flusher)
		if !ok {
			http.Error(w, "SSE non pris en charge", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Cache-Control", "no-cache")
		w.Header().Set("Connection", "keep-alive")
		w.Header().Set("X-Accel-Buffering", "no")

		if initial, err := json.Marshal(moteur.Etat()); err == nil {
			fmt.Fprintf(w, "data: %s\n\n", initial)
			flusher.Flush()
		}

		ch := broker.abonner()
		defer broker.desabonner(ch)

		ping := time.NewTicker(25 * time.Second)
		defer ping.Stop()

		for {
			select {
			case <-r.Context().Done():
				return
			case msg := <-ch:
				fmt.Fprintf(w, "data: %s\n\n", msg)
				flusher.Flush()
			case <-ping.C:
				fmt.Fprint(w, ": ping\n\n")
				flusher.Flush()
			}
		}
	})

	mux.Handle("/", http.FileServer(http.FS(frontend.Assets)))
	return mux
}
EOF

cat << 'EOF' > cmd/loupe/main.go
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
EOF

cat << 'EOF' > frontend/index.html
<!DOCTYPE html>
<html lang="fr">
<head>
  <meta charset="UTF-8">
  <meta name="viewport" content="width=device-width, initial-scale=1.0">
  <title>Loupe — Observabilité</title>
  <link rel="stylesheet" href="/style.css">
</head>
<body>
  <main class="container">
    <header class="topbar">
      <div class="brand">
        <div class="logo" aria-hidden="true">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2">
            <circle cx="11" cy="11" r="7"></circle>
            <line x1="20" y1="20" x2="16.2" y2="16.2" stroke-linecap="round"></line>
          </svg>
        </div>
        <div>
          <h1 id="app-nom">Loupe</h1>
          <p id="app-sous-titre" class="subtitle">Chargement...</p>
        </div>
      </div>
      <div id="pill-verif" class="pill">Connexion...</div>
    </header>

    <section id="bandeau" class="banner banner-ok">
      <div class="banner-icon">
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
          <circle cx="11" cy="11" r="7"></circle>
          <line x1="20" y1="20" x2="16.2" y2="16.2" stroke-linecap="round"></line>
        </svg>
      </div>
      <div>
        <h2 id="bandeau-titre">Initialisation du balayage...</h2>
        <p id="bandeau-detail" class="banner-sub"><span class="dot dot-ok"></span> Collecteur actif</p>
      </div>
    </section>

    <section id="grille" class="grid"></section>

    <footer id="pied" class="footer">En veille...</footer>
  </main>

  <script src="/app.js"></script>
</body>
</html>
EOF

cat << 'EOF' > frontend/style.css
:root {
  --bg: #121210;
  --surface: #1b1a17;
  --border: #2a2823;
  --text: #eceae4;
  --muted: #8f8c82;
  --ok: #22c55e;
  --degrade: #f59e0b;
  --erreur: #ef4444;
  --empty: #2c2a25;
}

* { box-sizing: border-box; margin: 0; padding: 0; }

body {
  background: var(--bg);
  color: var(--text);
  font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, Inter, sans-serif;
  line-height: 1.45;
  padding: 24px 16px 40px;
}

.container {
  max-width: 1120px;
  margin: 0 auto;
}

.topbar {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 18px;
  gap: 12px;
}

.brand {
  display: flex;
  align-items: center;
  gap: 12px;
}

.logo {
  width: 38px;
  height: 38px;
  border-radius: 10px;
  background: #23211b;
  border: 1px solid var(--border);
  color: #eab308;
  display: grid;
  place-items: center;
}

.logo svg { width: 22px; height: 22px; }

h1 { font-size: 1.25rem; font-weight: 700; letter-spacing: -0.01em; }

.subtitle { font-size: 0.82rem; color: var(--muted); }

.pill {
  font-size: 0.8rem;
  color: var(--muted);
  background: var(--surface);
  border: 1px solid var(--border);
  padding: 6px 12px;
  border-radius: 999px;
  white-space: nowrap;
}

.banner {
  display: flex;
  align-items: center;
  gap: 16px;
  padding: 18px 20px;
  border-radius: 14px;
  margin-bottom: 20px;
  border: 1px solid transparent;
}

.banner-ok { background: rgba(34, 197, 94, 0.12); border-color: rgba(34, 197, 94, 0.28); }
.banner-degrade { background: rgba(245, 158, 11, 0.12); border-color: rgba(245, 158, 11, 0.32); }
.banner-erreur { background: rgba(239, 68, 68, 0.14); border-color: rgba(239, 68, 68, 0.35); }

.banner-icon {
  width: 42px;
  height: 42px;
  border-radius: 12px;
  background: rgba(255, 255, 255, 0.06);
  display: grid;
  place-items: center;
  color: #eab308;
  flex-shrink: 0;
}

.banner-icon svg { width: 24px; height: 24px; }
.banner h2 { font-size: 1.08rem; font-weight: 600; margin-bottom: 2px; }
.banner-sub { font-size: 0.85rem; color: #b7c2b9; display: flex; align-items: center; gap: 7px; }

.grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(440px, 1fr));
  gap: 16px;
}

@media (max-width: 520px) {
  .grid { grid-template-columns: 1fr; }
}

.card {
  background: var(--surface);
  border: 1px solid var(--border);
  border-radius: 14px;
  overflow: hidden;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 12px 16px;
  border-bottom: 1px solid var(--border);
  font-size: 0.76rem;
  font-weight: 600;
  letter-spacing: 0.06em;
  text-transform: uppercase;
  color: var(--muted);
}

.row {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 12px;
  padding: 12px 16px;
  border-bottom: 1px solid rgba(255, 255, 255, 0.04);
}

.row:last-child { border-bottom: none; }

.row-left { min-width: 0; }

.row-title {
  display: flex;
  align-items: center;
  gap: 9px;
  font-size: 0.92rem;
  font-weight: 500;
}

.row-detail {
  font-size: 0.78rem;
  color: var(--muted);
  margin-left: 18px;
  margin-top: 2px;
  overflow: hidden;
  text-overflow: ellipsis;
}

.row-right {
  display: flex;
  flex-direction: column;
  align-items: flex-end;
  gap: 5px;
  flex-shrink: 0;
}

.metric {
  font-size: 0.82rem;
  font-weight: 600;
  color: var(--text);
  font-variant-numeric: tabular-nums;
}

.bars {
  display: flex;
  gap: 2px;
  height: 14px;
  align-items: flex-end;
}

.bar {
  width: 3px;
  height: 100%;
  border-radius: 1.5px;
  background: var(--empty);
}

.bar-ok { background: var(--ok); }
.bar-degrade { background: var(--degrade); }
.bar-erreur { background: var(--erreur); }

.dot {
  width: 9px;
  height: 9px;
  border-radius: 50%;
  display: inline-block;
  flex-shrink: 0;
}

.dot-ok { background: var(--ok); box-shadow: 0 0 8px rgba(34, 197, 94, 0.45); }
.dot-degrade { background: var(--degrade); box-shadow: 0 0 8px rgba(245, 158, 11, 0.45); }
.dot-erreur { background: var(--erreur); box-shadow: 0 0 8px rgba(239, 68, 68, 0.5); }

.footer {
  text-align: center;
  margin-top: 24px;
  font-size: 0.78rem;
  color: var(--muted);
}
EOF

cat << 'EOF' > frontend/app.js
let dernierEtat = null;

function formaterDuree(secondes) {
  const s = Math.max(0, Math.floor(secondes));
  if (s < 60) return `${s} s`; const m = Math.floor(s / 60); if (m < 60) return `${m} min`;
  const h = Math.floor(m / 60);
  if (h < 24) return `${h} h${m % 60} min`;
  const j = Math.floor(h / 24);
  return `${j} j${h % 24} h`;
}

function echapper(str) {
  const d = document.createElement("div");
  d.textContent = str ?? "";
  return d.innerHTML;
}

function rendreBarres(historique) {
  const max = 16;
  const list = Array.isArray(historique) ? historique.slice(-max) : [];
  const vides = Math.max(0, max - list.length);
  let html = "";
  for (let i = 0; i < vides; i++) html += `<span class="bar"></span>`;
  for (const st of list) {
    const cls = st === "ok" ? "bar-ok" : st === "degrade" ? "bar-degrade" : "bar-erreur";
    html += `<span class="bar ${cls}"></span>`; } return html; }  function mettreAJourCompteurs() { if (!dernierEtat) return; const maintenant = Math.floor(Date.now() / 1000); const delta = Math.max(0, maintenant - dernierEtat.dernier_balayage_unix); document.getElementById("pill-verif").textContent = `Vérifié il y a ${delta} s`;

  const uptime = formaterDuree(maintenant - dernierEtat.demarrage_unix);
  document.getElementById("pied").textContent =
    `En veille depuis ${uptime} · dernier balayage en ${dernierEtat.duree_balayage_ms} ms · Loupe v0.1`;
}

function rendre(etat) {
  dernierEtat = etat;
  document.title = `${etat.nom} — Observabilité`; document.getElementById("app-nom").textContent = etat.nom; document.getElementById("app-sous-titre").textContent = `${etat.sous_titre} · Toutes les ${etat.intervalle_sec} s`;

  const bandeau = document.getElementById("bandeau");
  const titre = document.getElementById("bandeau-titre");
  const detail = document.getElementById("bandeau-detail");

  bandeau.className = `banner banner-${etat.statut_global}`;
  if (etat.statut_global === "ok") {
    titre.textContent = "Tout est net, rien à signaler.";
    detail.innerHTML = `<span class="dot dot-ok"></span> ${etat.total_ok} sondes opérationnelles`;
  } else if (etat.statut_global === "degrade") {
    const pluriel = etat.total_degrade > 1 ? "points" : "point";
    titre.textContent = `${etat.total_degrade}${pluriel} à inspecter.`;
    detail.innerHTML = `<span class="dot dot-degrade"></span> ${etat.total_ok} ok · ${etat.total_degrade} dégradé(s)`;
  } else {
    const pluriel = etat.total_erreur > 1 ? "services hors ligne" : "service hors ligne";
    titre.textContent = `${etat.total_erreur}${pluriel}.`;
    detail.innerHTML = `<span class="dot dot-erreur"></span> ${etat.total_ok} ok · ${etat.total_erreur} en erreur`;
  }

  const grille = document.getElementById("grille");
  grille.innerHTML = (etat.groupes || []).map((g) => {
    const badge = g.ok === g.total ? `${g.ok} ok` : `${g.ok}/${g.total} ok`;
    const lignes = (g.sondes || []).map((s) => `
      <div class="row">
        <div class="row-left">
          <div class="row-title">
            <span class="dot dot-${echapper(s.statut)}"></span>
            <span>${echapper(s.nom)}</span>
          </div>
          <div class="row-detail">${echapper(s.detail)}</div>
        </div>
        <div class="row-right">
          <div class="metric">${echapper(s.valeur)}</div>
          <div class="bars">${rendreBarres(s.historique)}</div>
        </div>
      </div>
    `).join("");

    return `
      <article class="card">
        <div class="card-header">
          <span>${echapper(g.nom)}</span>
          <span>${badge}</span>
        </div>
        <div>${lignes}</div>
      </article>
    `;
  }).join("");

  mettreAJourCompteurs();
}

function connecterFlux() {
  const source = new EventSource("/api/flux");
  source.onmessage = (event) => {
    try {
      rendre(JSON.parse(event.data));
    } catch (e) {
      console.error("Erreur JSON SSE :", e);
    }
  };
  source.onerror = () => {
    document.getElementById("pill-verif").textContent = "Reconnexion...";
  };
}

connecterFlux();
setInterval(mettreAJourCompteurs, 1000);
EOF

cat << 'EOF' > Dockerfile
FROM golang:1.23-alpine AS builder
WORKDIR /src
COPY go.mod ./
COPY . .
RUN go mod tidy && CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /loupe ./cmd/loupe

FROM alpine:3.21
RUN apk add --no-cache ca-certificates tzdata && adduser -D -H -u 1000 loupe
WORKDIR /app
COPY --from=builder /loupe /usr/local/bin/loupe
RUN mkdir -p /app/data && chown -R loupe:loupe /app
USER loupe
EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/loupe"]
EOF

echo "V0.1 générée avec succès."
echo "Étapes suivantes :"
echo "  cp .env.example .env"
echo "  cp config/loupe.example.yml config/loupe.yml"
echo "  docker compose up -d --build"
