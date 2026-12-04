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
	canaux := append([]config.CanalAlerte(nil), g.cfg.Canaux...)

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

	for _, canal := range canaux {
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
