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
	Nom     string      `json:"nom"`
	Statut  string      `json:"statut"` // ok, degrade, erreur, vide
	Ok      int         `json:"ok"`
	Degrade int         `json:"degrade"`
	Erreur  int         `json:"erreur"`
	Total   int         `json:"total"`
	Sondes  []EtatSonde `json:"sondes"`
}

type EtatGlobal struct {
	Nom             string       `json:"nom"`
	SousTitre       string       `json:"sous_titre"`
	Theme           string       `json:"theme"`
	IntervalleSec   int          `json:"intervalle_sec"`
	StatutGlobal    string       `json:"statut_global"` // ok, degrade, erreur, vide
	TotalOk         int          `json:"total_ok"`
	TotalDegrade    int          `json:"total_degrade"`
	TotalErreur     int          `json:"total_erreur"`
	DernierBalayage int64        `json:"dernier_balayage_unix"`
	DureeBalayageMs int64        `json:"duree_balayage_ms"`
	DemarrageUnix   int64        `json:"demarrage_unix"`
	Groupes         []EtatGroupe `json:"groupes"`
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
	return &Moteur{
		cfg:       cfg,
		store:     store,
		alertes:   alert.Nouveau(cfg.Alertes),
		demarrage: time.Now(),
		onUpdate:  onUpdate,
		reloadCh:  make(chan struct{}, 1),
	}
}

func (m *Moteur) Etat() EtatGlobal {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.etat
}

func (m *Moteur) configActuelle() *config.Config {
	m.cfgMu.RLock()
	defer m.cfgMu.RUnlock()
	return m.cfg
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
			if err := m.store.Purger(7); err != nil {
				log.Printf("purge sqlite : %v", err)
			}
		}
	}
}

func (m *Moteur) balayer(ctx context.Context) {
	cfg := m.configActuelle()
	debut := time.Now()
	groupes := make([]EtatGroupe, len(cfg.Groupes))
	var wg sync.WaitGroup

	for gi, grp := range cfg.Groupes {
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
