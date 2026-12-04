package server

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/boris22100/loupe/frontend"
	"github.com/boris22100/loupe/internal/config"
	"github.com/boris22100/loupe/internal/engine"
	"github.com/boris22100/loupe/internal/probe"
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

func ecrireJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func NouveauHandler(moteur *engine.Moteur, broker *Broker, configPath string) http.Handler {
	mux := http.NewServeMux()
	auth := NouvelAuthDepuisEnv()
	if !auth.EstActif() {
		log.Println("Administration désactivée : définir LOUPE_ADMIN_PASS dans .env pour activer /admin")
	}

	mux.HandleFunc("/sante", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		_, _ = w.Write([]byte("ok"))
	})

	mux.HandleFunc("/api/etat", func(w http.ResponseWriter, r *http.Request) {
		ecrireJSON(w, http.StatusOK, moteur.Etat())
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

		ecrireJSON(w, http.StatusOK, detail)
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

	mux.HandleFunc("/api/auth/moi", func(w http.ResponseWriter, r *http.Request) {
		user, ok := auth.UtilisateurSession(r)
		ecrireJSON(w, http.StatusOK, map[string]any{
			"admin_actif": auth.EstActif(),
			"authentifie": ok,
			"utilisateur": user,
			"theme":       moteur.Etat().Theme,
		})
	})

	mux.HandleFunc("/api/auth/login", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "méthode non autorisée", http.StatusMethodNotAllowed)
			return
		}
		if !auth.EstActif() {
			ecrireJSON(w, http.StatusServiceUnavailable, map[string]string{
				"erreur": "Administration non configurée (définir LOUPE_ADMIN_PASS dans .env).",
			})
			return
		}

		ip := ipClient(r)
		if bloque, reste := auth.EstBloque(ip); bloque {
			ecrireJSON(w, http.StatusTooManyRequests, map[string]string{
				"erreur": fmt.Sprintf("Trop de tentatives. Réessayez dans %d s.", int(reste.Seconds())+1),
			})
			return
		}

		var body struct {
			Utilisateur string `json:"utilisateur"`
			MotDePasse  string `json:"mot_de_passe"`
		}
		if err := json.NewDecoder(io.LimitReader(r.Body, 4096)).Decode(&body); err != nil {
			ecrireJSON(w, http.StatusBadRequest, map[string]string{"erreur": "requête invalide"})
			return
		}

		token, ok := auth.VerifierIdentifiants(ip, body.Utilisateur, body.MotDePasse)
		if !ok {
			ecrireJSON(w, http.StatusUnauthorized, map[string]string{"erreur": "Identifiant ou mot de passe incorrect."})
			return
		}

		auth.PoserCookie(w, r, token)
		ecrireJSON(w, http.StatusOK, map[string]any{
			"authentifie": true,
			"utilisateur": strings.TrimSpace(body.Utilisateur),
		})
	})

	mux.HandleFunc("/api/auth/logout", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "méthode non autorisée", http.StatusMethodNotAllowed)
			return
		}
		auth.EffacerCookie(w, r)
		ecrireJSON(w, http.StatusOK, map[string]bool{"ok": true})
	})

	mux.HandleFunc("/api/admin/config", func(w http.ResponseWriter, r *http.Request) {
		if _, ok := auth.UtilisateurSession(r); !ok {
			ecrireJSON(w, http.StatusUnauthorized, map[string]string{"erreur": "Authentification requise."})
			return
		}

		switch r.Method {
		case http.MethodGet:
			cfgBrut, err := config.ChargerBrut(configPath)
			if err != nil {
				ecrireJSON(w, http.StatusInternalServerError, map[string]string{"erreur": err.Error()})
				return
			}
			ecrireJSON(w, http.StatusOK, cfgBrut)

		case http.MethodPut:
			var nouvelle config.Config
			if err := json.NewDecoder(io.LimitReader(r.Body, 2<<20)).Decode(&nouvelle); err != nil {
				ecrireJSON(w, http.StatusBadRequest, map[string]string{"erreur": fmt.Sprintf("JSON invalide : %v", err)})
				return
			}
			if err := config.Sauvegarder(configPath, &nouvelle); err != nil {
				ecrireJSON(w, http.StatusBadRequest, map[string]string{"erreur": err.Error()})
				return
			}
			cfgEtendue, err := config.Charger(configPath)
			if err != nil {
				ecrireJSON(w, http.StatusInternalServerError, map[string]string{"erreur": err.Error()})
				return
			}
			moteur.Recharger(cfgEtendue)
			log.Printf("Configuration mise à jour depuis /admin (%d groupe(s))", len(cfgEtendue.Groupes))
			ecrireJSON(w, http.StatusOK, map[string]any{
				"ok":      true,
				"groupes": len(cfgEtendue.Groupes),
			})

		default:
			http.Error(w, "méthode non autorisée", http.StatusMethodNotAllowed)
		}
	})

	mux.HandleFunc("/api/admin/config/yaml", func(w http.ResponseWriter, r *http.Request) {
		if _, ok := auth.UtilisateurSession(r); !ok {
			ecrireJSON(w, http.StatusUnauthorized, map[string]string{"erreur": "Authentification requise."})
			return
		}

		switch r.Method {
		case http.MethodGet:
			brut, err := os.ReadFile(configPath)
			if err != nil {
				ecrireJSON(w, http.StatusInternalServerError, map[string]string{"erreur": fmt.Sprintf("lecture YAML impossible : %v", err)})
				return
			}
			nomFichier := fmt.Sprintf("loupe-%s.yml", time.Now().Format("2006-01-02"))
			w.Header().Set("Content-Type", "application/x-yaml; charset=utf-8")
			w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", nomFichier))
			w.Header().Set("Cache-Control", "no-store")
			_, _ = w.Write(brut)

		case http.MethodPost:
			brut, err := io.ReadAll(io.LimitReader(r.Body, 2<<20))
			if err != nil {
				ecrireJSON(w, http.StatusBadRequest, map[string]string{"erreur": "lecture du fichier YAML impossible"})
				return
			}
			cfgEtendue, err := config.ValiderEtSauvegarderYAML(configPath, brut)
			if err != nil {
				ecrireJSON(w, http.StatusBadRequest, map[string]string{"erreur": err.Error()})
				return
			}
			moteur.Recharger(cfgEtendue)
			log.Printf("Configuration YAML importée depuis /admin (%d groupe(s))", len(cfgEtendue.Groupes))
			ecrireJSON(w, http.StatusOK, map[string]any{
				"ok":      true,
				"groupes": len(cfgEtendue.Groupes),
			})

		default:
			http.Error(w, "méthode non autorisée", http.StatusMethodNotAllowed)
		}
	})

	mux.HandleFunc("/api/admin/tester", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "méthode non autorisée", http.StatusMethodNotAllowed)
			return
		}
		if _, ok := auth.UtilisateurSession(r); !ok {
			ecrireJSON(w, http.StatusUnauthorized, map[string]string{"erreur": "Authentification requise."})
			return
		}

		var sonde config.Sonde
		if err := json.NewDecoder(io.LimitReader(r.Body, 64<<10)).Decode(&sonde); err != nil {
			ecrireJSON(w, http.StatusBadRequest, map[string]string{"erreur": fmt.Sprintf("sonde invalide : %v", err)})
			return
		}
		if strings.TrimSpace(sonde.Type) == "" {
			ecrireJSON(w, http.StatusBadRequest, map[string]string{"erreur": "type de sonde manquant"})
			return
		}

		pCtx, cancel := context.WithTimeout(r.Context(), 12*time.Second)
		defer cancel()

		res := probe.Executer(pCtx, config.EtendreSonde(sonde))
		ecrireJSON(w, http.StatusOK, res)
	})

	mux.HandleFunc("/api/admin/pangolin/parse", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "méthode non autorisée", http.StatusMethodNotAllowed)
			return
		}
		if _, ok := auth.UtilisateurSession(r); !ok {
			ecrireJSON(w, http.StatusUnauthorized, map[string]string{"erreur": "Authentification requise."})
			return
		}

		brut, err := io.ReadAll(io.LimitReader(r.Body, 4<<20))
		if err != nil {
			ecrireJSON(w, http.StatusBadRequest, map[string]string{"erreur": "lecture du blueprint impossible"})
			return
		}
		res, err := probe.AnalyserBlueprintPangolin(brut)
		if err != nil {
			ecrireJSON(w, http.StatusBadRequest, map[string]string{"erreur": err.Error()})
			return
		}
		ecrireJSON(w, http.StatusOK, res)
	})

	serveAdminHTML := func(w http.ResponseWriter, r *http.Request) {
		data, err := fs.ReadFile(frontend.Fichiers, "admin.html")
		if err != nil {
			http.Error(w, "page admin introuvable", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		_, _ = w.Write(data)
	}
	mux.HandleFunc("/admin", serveAdminHTML)
	mux.HandleFunc("/admin/", serveAdminHTML)

	mux.Handle("/", http.FileServer(http.FS(frontend.Fichiers)))
	return mux
}
