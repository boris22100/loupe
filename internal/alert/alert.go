package alert

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/boris22100/loupe/internal/config"
)

const maxReprisesCanal = 3

type Gestionnaire struct {
	cfg      config.Alertes
	mu       sync.Mutex
	echecs   map[string]int
	enAlerte map[string]bool
	client   *http.Client
}

func Nouveau(cfg config.Alertes) *Gestionnaire {
	return &Gestionnaire{
		cfg:      cfg,
		echecs:   make(map[string]int),
		enAlerte: make(map[string]bool),
		client:   &http.Client{Timeout: 8 * time.Second},
	}
}

func (g *Gestionnaire) PurgerSondes(actives map[string]struct{}) {
	g.mu.Lock()
	defer g.mu.Unlock()
	for id := range g.echecs {
		if _, ok := actives[id]; !ok {
			delete(g.echecs, id)
		}
	}
	for id := range g.enAlerte {
		if _, ok := actives[id]; !ok {
			delete(g.enAlerte, id)
		}
	}
}

func (g *Gestionnaire) MettreAJour(cfg config.Alertes) {
	g.mu.Lock()
	g.cfg = cfg
	g.mu.Unlock()
}

func (g *Gestionnaire) Evaluer(ctx context.Context, groupe, sondeID, nomSonde, statut, detail string) {
	g.mu.Lock()
	var message string
	var titre string
	seuil := g.cfg.ConfirmationEchecs
	if seuil <= 0 {
		seuil = 1
	}
	canaux := append([]config.CanalAlerte(nil), g.cfg.Canaux...)

	if statut == "erreur" {
		g.echecs[sondeID]++
		if g.echecs[sondeID] >= seuil && !g.enAlerte[sondeID] {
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

	for _, canal := range canaux {
		if strings.TrimSpace(canal.URL) == "" {
			continue
		}
		go g.envoyerAvecReprises(ctx, canal, titre, message)
	}
}

func (g *Gestionnaire) envoyerAvecReprises(ctx context.Context, canal config.CanalAlerte, titre, message string) {
	for tentative := 0; tentative <= maxReprisesCanal; tentative++ {
		if err := g.envoyerUneFois(ctx, canal, titre, message); err == nil {
			return
		} else {
			log.Printf("alerte %s (essai %d/%d) : %v", canal.Nom, tentative+1, maxReprisesCanal+1, err)
		}
		if tentative < maxReprisesCanal {
			delai := time.Duration(tentative+1) * 500 * time.Millisecond
			timer := time.NewTimer(delai)
			select {
			case <-ctx.Done():
				timer.Stop()
				return
			case <-timer.C:
			}
		}
	}
}

func (g *Gestionnaire) envoyer(ctx context.Context, canal config.CanalAlerte, titre, message string) {
	_ = g.envoyerUneFois(ctx, canal, titre, message)
}

func (g *Gestionnaire) envoyerUneFois(ctx context.Context, canal config.CanalAlerte, titre, message string) error {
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
		return err
	}
	req.Header.Set("Content-Type", contentType)
	if strings.ToLower(canal.Type) == "ntfy" {
		req.Header.Set("Title", titre)
	}

	resp, err := g.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))

	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return fmt.Errorf("statut HTTP %d", resp.StatusCode)
	}
	return nil
}
