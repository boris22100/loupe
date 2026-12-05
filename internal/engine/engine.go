package engine

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"strings"
	"log"
	"math"
	"sync"
	"time"

	"github.com/boris22100/loupe/internal/agent"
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
	Publique   bool     `json:"publique"`
}

type EtatGroupe struct {
	Nom           string      `json:"nom"`
	Statut        string      `json:"statut"` // ok, degrade, erreur, vide
	EnMaintenance bool        `json:"en_maintenance"`
	Ok            int         `json:"ok"`
	Degrade       int         `json:"degrade"`
	Erreur        int         `json:"erreur"`
	Total         int         `json:"total"`
	Sondes        []EtatSonde `json:"sondes"`
}

type EtatGlobal struct {
	Nom             string                   `json:"nom"`
	SousTitre       string                   `json:"sous_titre"`
	Theme           string                   `json:"theme"`
	StatutPublicOn  bool                     `json:"statut_public_actif"`
	Maintenance     config.StatutMaintenance `json:"maintenance"`
	IntervalleSec   int                      `json:"intervalle_sec"`
	StatutGlobal    string                   `json:"statut_global"` // ok, degrade, erreur, vide
	TotalOk         int                      `json:"total_ok"`
	TotalDegrade    int                      `json:"total_degrade"`
	TotalErreur     int                      `json:"total_erreur"`
	DernierBalayage int64                    `json:"dernier_balayage_unix"`
	DureeBalayageMs int64                    `json:"duree_balayage_ms"`
	DemarrageUnix   int64                    `json:"demarrage_unix"`
	Groupes         []EtatGroupe             `json:"groupes"`
}

// Structures strictement expurgées pour /statut (aucune adresse interne, aucun détail technique sensible)
type SondePublique struct {
	Nom              string   `json:"nom"`
	Statut           string   `json:"statut"` // ok, degrade, erreur, maintenance
	LatenceMs        *int64   `json:"latence_ms,omitempty"`
	DisponibilitePct *float64 `json:"disponibilite_pct,omitempty"`
	Historique       []string `json:"historique,omitempty"`
}

type GroupePublic struct {
	Nom           string          `json:"nom"`
	Statut        string          `json:"statut"`
	EnMaintenance bool            `json:"en_maintenance"`
	Ok            int             `json:"ok"`
	Total         int             `json:"total"`
	Sondes        []SondePublique `json:"sondes"`
}

type EtatPublic struct {
	Titre           string                     `json:"titre"`
	SousTitre       string                     `json:"sous_titre"`
	Theme           string                     `json:"theme"`
	StatutGlobal    string                     `json:"statut_global"` // ok, degrade, erreur, maintenance, vide
	Maintenance     config.StatutMaintenance   `json:"maintenance"`
	Options         config.OptionsStatutPublic `json:"options"`
	TotalOk         int                        `json:"total_ok"`
	TotalDegrade    int                      `json:"total_degrade"`
	TotalErreur     int                      `json:"total_erreur"`
	DernierBalayage int64                    `json:"dernier_balayage_unix"`
	Groupes         []GroupePublic           `json:"groupes"`
}

type Moteur struct {
	cfgMu     sync.RWMutex
	cfg       *config.Config
	store     *storage.Store
	alertes   *alert.Gestionnaire
	demarrage time.Time
	mu        sync.RWMutex
	etat      EtatGlobal
	onUpdate  func(EtatGlobal)
	reloadCh  chan struct{}
}

func Nouveau(cfg *config.Config, store *storage.Store, onUpdate func(EtatGlobal)) *Moteur {
	m := &Moteur{
		cfg:       cfg,
		store:     store,
		alertes:   alert.Nouveau(cfg.Alertes),
		demarrage: time.Now(),
		onUpdate:  onUpdate,
		reloadCh:  make(chan struct{}, 1),
	}
	m.etat = EtatGlobal{
		Nom:            cfg.General.Nom,
		SousTitre:      cfg.General.SousTitre,
		Theme:          cfg.General.Theme,
		StatutPublicOn: cfg.StatutPublic.EstActif(),
		Maintenance:    cfg.Maintenance.Evaluer(time.Now(), cfg.General.Fuseau, ""),
		IntervalleSec:  int(cfg.IntervalleDuration().Seconds()),
		StatutGlobal:   "vide",
		DemarrageUnix:  m.demarrage.Unix(),
		Groupes:        []EtatGroupe{},
	}
	return m
}

func (m *Moteur) ConfigCourante() *config.Config {
	return m.configActuelle()
}

func (m *Moteur) configActuelle() *config.Config {
	m.cfgMu.RLock()
	defer m.cfgMu.RUnlock()
	return m.cfg
}


func (m *Moteur) VerifierAgent(agentID, secret string) bool {
	agentID = strings.TrimSpace(agentID)
	if agentID == "" || secret == "" {
		return false
	}
	cfg := m.configActuelle()
	sHash := sha256.Sum256([]byte(secret))
	for _, g := range cfg.Groupes {
		for _, s := range g.Sondes {
			if s.Type != "agent" {
				continue
			}
			if strings.TrimSpace(s.AgentID) != agentID || s.AgentSecret == "" {
				continue
			}
			refHash := sha256.Sum256([]byte(s.AgentSecret))
			if subtle.ConstantTimeCompare(sHash[:], refHash[:]) == 1 {
				return true
			}
		}
	}
	return false
}

func (m *Moteur) VerifierAgentHMAC(agentID, tsHeader, sigHeader string, body []byte, now time.Time) bool {
	agentID = strings.TrimSpace(agentID)
	if agentID == "" {
		return false
	}
	cfg := m.configActuelle()
	for _, g := range cfg.Groupes {
		for _, s := range g.Sondes {
			if s.Type != "agent" {
				continue
			}
			if strings.TrimSpace(s.AgentID) != agentID || s.AgentSecret == "" {
				continue
			}
			if agent.VerifierSignature(s.AgentSecret, tsHeader, sigHeader, body, now) {
				return true
			}
		}
	}
	return false
}

func (m *Moteur) StatutPublicActif() bool {
	return m.configActuelle().StatutPublic.EstActif()
}

func (m *Moteur) Etat() EtatGlobal {
	cfg := m.configActuelle()
	m.mu.RLock()
	e := m.etat
	m.mu.RUnlock()
	e.Maintenance = cfg.Maintenance.Evaluer(time.Now(), cfg.General.Fuseau, "")
	e.StatutPublicOn = cfg.StatutPublic.EstActif()
	return e
}

func (m *Moteur) EtatPublic() EtatPublic {
	cfg := m.configActuelle()
	etat := m.Etat()
	now := time.Now()
	opts := cfg.StatutPublic.Options()
	maintGlobale := cfg.Maintenance.Evaluer(now, cfg.General.Fuseau, "")

	groupes := make([]GroupePublic, 0, len(etat.Groupes))
	totalOk, totalDegrade, totalErreur := 0, 0, 0

	for _, g := range etat.Groupes {
		maintGrp := cfg.Maintenance.Evaluer(now, cfg.General.Fuseau, g.Nom)
		enMaint := maintGlobale.Active || maintGrp.Active

		sondesPub := make([]SondePublique, 0, len(g.Sondes))
		okGrp, degGrp, errGrp := 0, 0, 0

		for _, s := range g.Sondes {
			if !s.Publique {
				continue
			}

			st := s.Statut
			if enMaint && st != "ok" {
				st = "maintenance"
			}

			switch st {
			case "ok":
				okGrp++
				totalOk++
			case "degrade", "maintenance":
				degGrp++
				totalDegrade++
			default:
				errGrp++
				totalErreur++
			}

			dispo := 100.0
			if len(s.Historique) > 0 {
				bon := 0
				for _, h := range s.Historique {
					if h == "ok" || h == "degrade" {
						bon++
					}
				}
				dispo = math.Round((float64(bon)/float64(len(s.Historique)))*1000) / 10
			} else if st == "erreur" {
				dispo = 0
			}

			var latPtr *int64
			if opts.AfficherLatence {
				v := s.LatenceMs
				latPtr = &v
			}
			var dispoPtr *float64
			if opts.AfficherDisponibilite {
				v := dispo
				dispoPtr = &v
			}
			var histCopie []string
			if opts.AfficherHistorique {
				histCopie = append([]string(nil), s.Historique...)
			}
			sondesPub = append(sondesPub, SondePublique{
				Nom:              s.Nom,
				Statut:           st,
				LatenceMs:        latPtr,
				DisponibilitePct: dispoPtr,
				Historique:       histCopie,
			})
		}

		if len(sondesPub) == 0 {
			continue
		}

		stGrp := "ok"
		switch {
		case errGrp > 0:
			stGrp = "erreur"
		case enMaint:
			stGrp = "maintenance"
		case degGrp > 0:
			stGrp = "degrade"
		}

		groupes = append(groupes, GroupePublic{
			Nom:           g.Nom,
			Statut:        stGrp,
			EnMaintenance: enMaint,
			Ok:            okGrp,
			Total:         len(sondesPub),
			Sondes:        sondesPub,
		})
	}

	stGlobal := "ok"
	switch {
	case totalOk == 0 && totalDegrade == 0 && totalErreur == 0:
		stGlobal = "vide"
	case totalErreur > 0:
		stGlobal = "erreur"
	case maintGlobale.Active:
		stGlobal = "maintenance"
	case totalDegrade > 0:
		stGlobal = "degrade"
	}

	maintPub := maintGlobale
	if !opts.AfficherMaintenance {
		maintPub = config.StatutMaintenance{}
	}

	return EtatPublic{
		Titre:           cfg.StatutPublic.Titre,
		SousTitre:       cfg.StatutPublic.SousTitre,
		Theme:           cfg.General.Theme,
		StatutGlobal:    stGlobal,
		Maintenance:     maintPub,
		Options:         opts,
		TotalOk:         totalOk,
		TotalDegrade:    totalDegrade,
		TotalErreur:     totalErreur,
		DernierBalayage: etat.DernierBalayage,
		Groupes:         groupes,
	}
}

func (m *Moteur) Recharger(nouvelleCfg *config.Config) {
	m.cfgMu.Lock()
	m.cfg = nouvelleCfg
	m.cfgMu.Unlock()

	m.alertes.MettreAJour(nouvelleCfg.Alertes)

	select {
	case m.reloadCh <- struct{}{}:
	default:
	}
}

func (m *Moteur) BalayerMaintenant(ctx context.Context) {
	m.balayer(ctx)
}

func (m *Moteur) Demarrer(ctx context.Context) {
	m.balayer(ctx)

	intervalle := m.configActuelle().IntervalleDuration()
	ticker := time.NewTicker(intervalle)
	purgeTicker := time.NewTicker(6 * time.Hour)
	defer ticker.Stop()
	defer purgeTicker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-m.reloadCh:
			nouvelIntervalle := m.configActuelle().IntervalleDuration()
			if nouvelIntervalle != intervalle {
				intervalle = nouvelIntervalle
				ticker.Reset(intervalle)
			}
			m.balayer(ctx)
		case <-ticker.C:
			m.balayer(ctx)
		case <-purgeTicker.C:
			if m.store != nil {
				if err := m.store.PurgerAvecRetention(m.ConfigCourante().General.RetentionEffective()); err != nil {
					log.Printf("purge sqlite : %v", err)
				}
			}
		}
	}
}

func (m *Moteur) balayer(ctx context.Context) {
	cfg := m.configActuelle()
	debut := time.Now()
	maintGlobale := cfg.Maintenance.Evaluer(debut, cfg.General.Fuseau, "")

	groupes := make([]EtatGroupe, len(cfg.Groupes))
	var wg sync.WaitGroup
	sem := make(chan struct{}, 32)
	actives := make(map[string]struct{})

	for gi, grp := range cfg.Groupes {
		maintGrp := cfg.Maintenance.Evaluer(debut, cfg.General.Fuseau, grp.Nom)
		enMaint := maintGlobale.Active || maintGrp.Active

		groupes[gi] = EtatGroupe{
			Nom:           grp.Nom,
			EnMaintenance: enMaint,
			Total:         len(grp.Sondes),
			Sondes:        make([]EtatSonde, len(grp.Sondes)),
		}
		for si, sonde := range grp.Sondes {
			actives[sonde.ID] = struct{}{}
			wg.Add(1)
			go func(gi, si int, nomGroupe string, s config.Sonde, silencieux bool) {
				defer wg.Done()
				select {
				case sem <- struct{}{}:
					defer func() { <-sem }()
				case <-ctx.Done():
					return
				}
				pCtx, cancel := context.WithTimeout(ctx, 12*time.Second)
				defer cancel()

				res := probe.Executer(pCtx, s)
				var hist []string
				if m.store != nil {
					now := time.Now()
					_ = m.store.Enregistrer(storage.Releve{
						SondeID:   s.ID,
						Statut:    res.Statut,
						LatenceMs: res.LatenceMs,
						Detail:    res.Detail,
						Valeur:    res.Valeur,
						Date:      now,
					})
					_ = m.store.SuivreIncident(s.ID, s.Nom, nomGroupe, res.Statut, res.Detail, now)
					hist, _ = m.store.Historique(s.ID, 16)
				}
				if !silencieux {
					m.alertes.Evaluer(ctx, nomGroupe, s.ID, s.Nom, res.Statut, res.Detail)
				}

				groupes[gi].Sondes[si] = EtatSonde{
					ID:         s.ID,
					Nom:        s.Nom,
					Type:       s.Type,
					Statut:     res.Statut,
					Detail:     res.Detail,
					Valeur:     res.Valeur,
					LatenceMs:  res.LatenceMs,
					Historique: hist,
					Publique:   config.EstSondePublique(s),
				}
			}(gi, si, grp.Nom, sonde, enMaint)
		}
	}
	wg.Wait()
	if m.alertes != nil {
		m.alertes.PurgerSondes(actives)
	}

	totalOk, totalDegrade, totalErreur := 0, 0, 0
	for gi := range groupes {
		okGrp, degGrp, errGrp := 0, 0, 0
		for _, s := range groupes[gi].Sondes {
			switch s.Statut {
			case "ok":
				okGrp++
				totalOk++
			case "degrade":
				degGrp++
				totalDegrade++
			default:
				errGrp++
				totalErreur++
			}
		}
		groupes[gi].Ok = okGrp
		groupes[gi].Degrade = degGrp
		groupes[gi].Erreur = errGrp

		switch {
		case len(groupes[gi].Sondes) == 0:
			groupes[gi].Statut = "vide"
		case errGrp > 0:
			groupes[gi].Statut = "erreur"
		case degGrp > 0:
			groupes[gi].Statut = "degrade"
		default:
			groupes[gi].Statut = "ok"
		}
	}

	statutGlobal := "ok"
	switch {
	case totalOk == 0 && totalDegrade == 0 && totalErreur == 0:
		statutGlobal = "vide"
	case totalErreur > 0:
		statutGlobal = "erreur"
	case totalDegrade > 0:
		statutGlobal = "degrade"
	}

	nouvelEtat := EtatGlobal{
		Nom:             cfg.General.Nom,
		SousTitre:       cfg.General.SousTitre,
		Theme:           cfg.General.Theme,
		StatutPublicOn:  cfg.StatutPublic.EstActif(),
		Maintenance:     maintGlobale,
		IntervalleSec:   int(cfg.IntervalleDuration().Seconds()),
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

func (m *Moteur) Store() *storage.Store {
	if m == nil {
		return nil
	}
	return m.store
}
