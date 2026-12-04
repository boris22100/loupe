package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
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
	return &Broker{
		clients: make(map[chan []byte]struct{}),
	}
}

func (b *Broker) abonner() (chan []byte, func()) {
	ch := make(chan []byte, 4)
	b.mu.Lock()
	b.clients[ch] = struct{}{}
	b.mu.Unlock()

	desabonner := func() {
		b.mu.Lock()
		if _, ok := b.clients[ch]; ok {
			delete(b.clients, ch)
			close(ch)
		}
		b.mu.Unlock()
	}
	return ch, desabonner
}

func (b *Broker) Diffuser(etat engine.EtatGlobal) {
	data, err := json.Marshal(etat)
	if err != nil {
		return
	}
	b.mu.RLock()
	for ch := range b.clients {
		select {
		case ch <- data:
		default:
		}
	}
	b.mu.RUnlock()
}

func NouveauHandler(moteur *engine.Moteur, broker *Broker) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("/sante", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		_, _ = w.Write([]byte("ok"))
	})

	mux.HandleFunc("/api/etat", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		_ = json.NewEncoder(w).Encode(moteur.Etat())
	})

	mux.HandleFunc("/api/sonde", func(w http.ResponseWriter, r *http.Request) {
		id := strings.TrimSpace(r.URL.Query().Get("id"))
		if id == "" {
			http.Error(w, "paramètre id manquant", http.StatusBadRequest)
			return
		}
		heures := 24
		if raw := strings.TrimSpace(r.URL.Query().Get("heures")); raw != "" {
			if v, err := strconv.Atoi(raw); err == nil {
				heures = v
			}
		}

		detail, trouve, err := moteur.DetailSonde(r.Context(), id, heures)
		if err != nil {
			http.Error(w, fmt.Sprintf("erreur lecture historique : %v", err), http.StatusInternalServerError)
			return
		}
		if !trouve {
			http.Error(w, "sonde introuvable", http.StatusNotFound)
			return
		}

		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		_ = json.NewEncoder(w).Encode(detail)
	})

	mux.HandleFunc("/api/flux", func(w http.ResponseWriter, r *http.Request) {
		flusher, ok := w.(http.Flusher)
		if !ok {
			http.Error(w, "streaming SSE non pris en charge", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Cache-Control", "no-cache")
		w.Header().Set("Connection", "keep-alive")
		w.Header().Set("X-Accel-Buffering", "no")

		if initData, err := json.Marshal(moteur.Etat()); err == nil {
			_, _ = fmt.Fprintf(w, "data: %s\n\n", initData)
			flusher.Flush()
		}

		ch, desabonner := broker.abonner()
		defer desabonner()

		keepAlive := time.NewTicker(25 * time.Second)
		defer keepAlive.Stop()

		for {
			select {
			case <-r.Context().Done():
				return
			case payload, ouvert := <-ch:
				if !ouvert {
					return
				}
				_, _ = fmt.Fprintf(w, "data: %s\n\n", payload)
				flusher.Flush()
			case <-keepAlive.C:
				_, _ = fmt.Fprint(w, ": ping\n\n")
				flusher.Flush()
			}
		}
	})

	mux.Handle("/", http.FileServer(http.FS(frontend.Fichiers)))
	return mux
}
