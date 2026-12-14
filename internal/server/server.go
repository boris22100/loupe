package server

import (
	"bytes"
	"github.com/boris22100/loupe/internal/version"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/boris22100/loupe/frontend"
	"github.com/boris22100/loupe/internal/agent"
	"github.com/boris22100/loupe/internal/config"
	"github.com/boris22100/loupe/internal/engine"
	"github.com/boris22100/loupe/internal/storage"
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

func (b *Broker) Diffuser(payload any) {
	if b == nil {
		return
	}
	data, err := json.Marshal(payload)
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


func normaliserHote(raw string) string {
	h := strings.TrimSpace(strings.ToLower(raw))
	if idx := strings.Index(h, ","); idx >= 0 {
		h = strings.TrimSpace(h[:idx])
	}
	if h == "" {
		return ""
	}
	if host, _, err := net.SplitHostPort(h); err == nil {
		return host
	}
	return strings.Trim(h, "[]")
}

func chargerHotesStatut() map[string]struct{} {
	res := make(map[string]struct{})
	raw := strings.TrimSpace(os.Getenv("LOUPE_STATUT_HOST"))
	if raw == "" {
		return res
	}
	for _, part := range strings.Split(raw, ",") {
		if h := normaliserHote(part); h != "" {
			res[h] = struct{}{}
		}
	}
	return res
}

func trustProxyActif() bool {
	v := strings.ToLower(strings.TrimSpace(os.Getenv("LOUPE_TRUST_PROXY")))
	return v == "1" || v == "true" || v == "oui" || v == "yes"
}


func verifierRequeteAdminMutante(w http.ResponseWriter, r *http.Request) bool {
	if r.Method == http.MethodGet || r.Method == http.MethodHead || r.Method == http.MethodOptions {
		return true
	}
	if sfs := strings.ToLower(strings.TrimSpace(r.Header.Get("Sec-Fetch-Site"))); sfs != "" {
		if sfs != "same-origin" && sfs != "none" {
			ecrireJSON(w, http.StatusForbidden, map[string]string{"erreur": "Origine de requête refusée (CSRF)."})
			return false
		}
	}
	if origin := strings.TrimSpace(r.Header.Get("Origin")); origin != "" {
		if !origineAutorisee(r, origin) {
			ecrireJSON(w, http.StatusForbidden, map[string]string{"erreur": "En-tête Origin invalide."})
			return false
		}
	}
	if r.ContentLength != 0 {
		ct := strings.ToLower(strings.TrimSpace(r.Header.Get("Content-Type")))
		if semi := strings.Index(ct, ";"); semi >= 0 {
			ct = strings.TrimSpace(ct[:semi])
		}
		if ct != "application/json" {
			ecrireJSON(w, http.StatusUnsupportedMediaType, map[string]string{"erreur": "Content-Type application/json requis."})
			return false
		}
	}
	return true
}

func origineAutorisee(r *http.Request, origin string) bool {
	hoteReq := normaliserHote(r.Host)
	if hoteReq == "" && trustProxyActif() {
		hoteReq = normaliserHote(r.Header.Get("X-Forwarded-Host"))
	}
	if hoteReq == "" {
		return false
	}
	idx := strings.Index(origin, "://")
	if idx < 0 {
		return false
	}
	schema := strings.ToLower(origin[:idx])
	if schema != "http" && schema != "https" {
		return false
	}
	reste := origin[idx+3:]
	if slash := strings.IndexAny(reste, "/?#"); slash >= 0 {
		reste = reste[:slash]
	}
	hoteOrig := normaliserHote(reste)
	if hoteOrig == "" || hoteOrig != hoteReq {
		return false
	}
	if estHTTPS(r) && schema != "https" {
		return false
	}
	return true
}

func estRequeteHoteStatut(r *http.Request, hotes map[string]struct{}) bool {
	if len(hotes) == 0 {
		return false
	}
	if _, ok := hotes[normaliserHote(r.Host)]; ok {
		return true
	}
	if trustProxyActif() {
		if xfh := r.Header.Get("X-Forwarded-Host"); xfh != "" {
			if _, ok := hotes[normaliserHote(xfh)]; ok {
				return true
			}
		}
	}
	return false
}

func avecIsolationHoteStatut(hotes map[string]struct{}, serveStatut http.HandlerFunc, next http.Handler) http.Handler {
	if len(hotes) == 0 {
		return next
	}
	autorises := map[string]bool{
		"/statut":          true,
		"/statut/":         true,
		"/api/statut":      true,
		"/api/statut/flux": true,
		"/style.css":       true,
		"/statut.js":       true,
		"/favicon.svg":     true,
		"/logo.svg":        true,
		"/sante":           true,
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !estRequeteHoteStatut(r, hotes) {
			next.ServeHTTP(w, r)
			return
		}
		if r.URL.Path == "/" {
			serveStatut(w, r)
			return
		}
		if !autorises[r.URL.Path] {
			http.NotFound(w, r)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func avecEntetesSecurite(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
		h.Set("Content-Security-Policy", "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; connect-src 'self'; frame-ancestors 'none'; base-uri 'self'")
		next.ServeHTTP(w, r)
	})
}

func servirFluxSSE(w http.ResponseWriter, r *http.Request, broker *Broker, initial any) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming SSE non pris en charge", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")

	if initData, err := json.Marshal(initial); err == nil {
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
}

func servirHTMLVersionne(w http.ResponseWriter, nomFichier, msgErreur string) {
	data, err := fs.ReadFile(frontend.Fichiers, nomFichier)
	if err != nil {
		http.Error(w, msgErreur, http.StatusInternalServerError)
		return
	}
	data = bytes.ReplaceAll(data, []byte("{{VERSION}}"), []byte(version.Version))
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write(data)
}

func NouveauHandler(moteur *engine.Moteur, broker *Broker, brokerPublic *Broker, configPath string) http.Handler {
	mux := http.NewServeMux()
	auth := NouvelAuthDepuisEnvAvecStore(moteur.Store())
	if !auth.EstActif() {
		log.Println("Administration désactivée : définir LOUPE_ADMIN_PASS dans .env pour activer /admin")
	}

	mux.HandleFunc("/sante", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		_, _ = w.Write([]byte("ok"))
	})

	exigerAccesPrive := func(w http.ResponseWriter, r *http.Request) bool {
		if !moteur.ConfigCourante().General.AccesPrive {
			return true
		}
		if !auth.EstActif() {
			ecrireJSON(w, http.StatusServiceUnavailable, map[string]string{"erreur": "Accès privé activé mais authentification /admin inactive."})
			return false
		}
		if _, ok := auth.UtilisateurSession(r); !ok {
			ecrireJSON(w, http.StatusUnauthorized, map[string]string{"erreur": "Accès privé activé : authentification requise."})
			return false
		}
		return true
	}

	mux.HandleFunc("/api/etat", func(w http.ResponseWriter, r *http.Request) {
		if !exigerAccesPrive(w, r) {
			return
		}
		ecrireJSON(w, http.StatusOK, moteur.Etat())
	})

	mux.HandleFunc("/api/sonde", func(w http.ResponseWriter, r *http.Request) {
		if !exigerAccesPrive(w, r) {
			return
		}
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
			http.Error(w, "erreur interne lors de la lecture de l'historique", http.StatusInternalServerError)
			return
		}
		if !trouve {
			http.Error(w, "sonde introuvable", http.StatusNotFound)
			return
		}

		ecrireJSON(w, http.StatusOK, detail)
	})

	mux.HandleFunc("/api/flux", func(w http.ResponseWriter, r *http.Request) {
		if !exigerAccesPrive(w, r) {
			return
		}
		servirFluxSSE(w, r, broker, moteur.Etat())
	})


	// --- Remontée Push des agents distants ---
	limAgent := nouveauLimiteurAgent(10, 5*time.Minute)
	mux.HandleFunc("/api/agent/push", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "méthode non autorisée", http.StatusMethodNotAllowed)
			return
		}
		ipClient := ipDepuisRequete(r)
		if limAgent.estBloquee(ipClient, time.Now()) {
			w.Header().Set("Retry-After", "300")
			ecrireJSON(w, http.StatusTooManyRequests, map[string]string{"erreur": "Trop de tentatives invalides. Réessayez plus tard."})
			return
		}
		rawBody, err := io.ReadAll(io.LimitReader(r.Body, 32<<10))
		if err != nil {
			ecrireJSON(w, http.StatusBadRequest, map[string]string{"erreur": "lecture payload agent impossible"})
			return
		}
		var rep agent.RapportAgent
		if err := json.Unmarshal(rawBody, &rep); err != nil {
			ecrireJSON(w, http.StatusBadRequest, map[string]string{"erreur": "payload agent invalide"})
			return
		}
		agentID := strings.TrimSpace(r.Header.Get("X-Agent-Id"))
		if agentID == "" {
			agentID = strings.TrimSpace(rep.AgentID)
		}
		tsHdr := strings.TrimSpace(r.Header.Get("X-Agent-Timestamp"))
		sigHdr := strings.TrimSpace(r.Header.Get("X-Agent-Signature"))
		autorise := tsHdr != "" && sigHdr != "" && moteur.VerifierAgentHMAC(agentID, tsHdr, sigHdr, rawBody, time.Now())
		if !autorise {
			limAgent.enregistrerEchec(ipClient, time.Now())
			ecrireJSON(w, http.StatusUnauthorized, map[string]string{"erreur": "Agent non autorisé."})
			return
		}
		limAgent.reinitialiser(ipClient)
		rep.AgentID = agentID
		agent.RegistreGlobal.Enregistrer(rep)
		ecrireJSON(w, http.StatusOK, map[string]bool{"ok": true})
	})

	// --- Page de statut publique (lecture seule, expurgée) ---
	mux.HandleFunc("/api/statut", func(w http.ResponseWriter, r *http.Request) {
		if !moteur.StatutPublicActif() {
			http.NotFound(w, r)
			return
		}
		ecrireJSON(w, http.StatusOK, moteur.EtatPublic())
	})

	mux.HandleFunc("/api/statut/flux", func(w http.ResponseWriter, r *http.Request) {
		if !moteur.StatutPublicActif() {
			http.NotFound(w, r)
			return
		}
		b := brokerPublic
		if b == nil {
			b = NouveauBroker()
		}
		servirFluxSSE(w, r, b, moteur.EtatPublic())
	})

	serveStatutHTML := func(w http.ResponseWriter, r *http.Request) {
		if !moteur.StatutPublicActif() {
			http.NotFound(w, r)
			return
		}
		servirHTMLVersionne(w, "statut.html", "page statut introuvable")
	}
	mux.HandleFunc("/statut", serveStatutHTML)
	mux.HandleFunc("/statut/", serveStatutHTML)

	// --- Authentification administration ---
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

	// --- API Administration protégée ---
	mux.HandleFunc("/api/admin/agents", func(w http.ResponseWriter, r *http.Request) {
		if _, ok := auth.UtilisateurSession(r); !ok {
			ecrireJSON(w, http.StatusUnauthorized, map[string]string{"erreur": "Authentification requise."})
			return
		}
		if r.Method != http.MethodGet {
			http.Error(w, "méthode non autorisée", http.StatusMethodNotAllowed)
			return
		}
		agents := agent.RegistreGlobal.Lister()
		ecrireJSON(w, http.StatusOK, map[string]any{
			"version_serveur": version.Version,
			"agents":          agents,
		})
	})

	mux.HandleFunc("/api/admin/config", func(w http.ResponseWriter, r *http.Request) {
		if _, ok := auth.UtilisateurSession(r); !ok {
			ecrireJSON(w, http.StatusUnauthorized, map[string]string{"erreur": "Authentification requise."}
		if !verifierRequeteAdminMutante(w, r) {
			return
		})
			return
		}

		switch r.Method {
		case http.MethodGet:
			cfgBrut, err := config.ChargerBrut(configPath)
			if err != nil {
				ecrireJSON(w, http.StatusInternalServerError, map[string]string{"erreur": "Erreur interne du serveur."})
				return
			}
			ecrireJSON(w, http.StatusOK, cfgBrut)

		case http.MethodPut:
			var nouvelle config.Config
			if err := json.NewDecoder(io.LimitReader(r.Body, 2<<20)).Decode(&nouvelle); err != nil {
				ecrireJSON(w, http.StatusBadRequest, map[string]string{"erreur": "Requête JSON invalide."})
				return
			}
			if err := config.Sauvegarder(configPath, &nouvelle); err != nil {
				ecrireJSON(w, http.StatusBadRequest, map[string]string{"erreur": err.Error()})
				return
			}
			cfgEtendue, err := config.Charger(configPath)
			if err != nil {
				ecrireJSON(w, http.StatusInternalServerError, map[string]string{"erreur": "Erreur interne du serveur."})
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

	mux.HandleFunc("/api/admin/maintenance", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "méthode non autorisée", http.StatusMethodNotAllowed)
			return
		}
		if _, ok := auth.UtilisateurSession(r); !ok {
			ecrireJSON(w, http.StatusUnauthorized, map[string]string{"erreur": "Authentification requise."}
		if !verifierRequeteAdminMutante(w, r) {
			return
		})
			return
		}

		var body struct {
			Active   bool   `json:"active"`
			Motif    string `json:"motif"`
			DureeMin int    `json:"duree_min"`
		}
		if err := json.NewDecoder(io.LimitReader(r.Body, 8192)).Decode(&body); err != nil {
			ecrireJSON(w, http.StatusBadRequest, map[string]string{"erreur": "requête maintenance invalide"})
			return
		}

		cfgBrut, err := config.ChargerBrut(configPath)
		if err != nil {
			ecrireJSON(w, http.StatusInternalServerError, map[string]string{"erreur": "Erreur interne du serveur."})
			return
		}

		cfgBrut.Maintenance.Active = body.Active
		if body.Active {
			cfgBrut.Maintenance.Motif = strings.TrimSpace(body.Motif)
			if body.DureeMin > 0 {
				cfgBrut.Maintenance.FinUnix = time.Now().Add(time.Duration(body.DureeMin) * time.Minute).Unix()
			} else {
				cfgBrut.Maintenance.FinUnix = 0
			}
		} else {
			cfgBrut.Maintenance.FinUnix = 0
		}

		if err := config.Sauvegarder(configPath, cfgBrut); err != nil {
			ecrireJSON(w, http.StatusBadRequest, map[string]string{"erreur": err.Error()})
			return
		}
		cfgEtendue, err := config.Charger(configPath)
		if err != nil {
			ecrireJSON(w, http.StatusInternalServerError, map[string]string{"erreur": "Erreur interne du serveur."})
			return
		}
		moteur.Recharger(cfgEtendue)
		log.Printf("Mode maintenance basculé : active=%v", body.Active)

		ecrireJSON(w, http.StatusOK, map[string]any{
			"ok":          true,
			"maintenance": cfgEtendue.Maintenance,
		})
	})

	mux.HandleFunc("/api/admin/config/yaml", func(w http.ResponseWriter, r *http.Request) {
		if _, ok := auth.UtilisateurSession(r); !ok {
			ecrireJSON(w, http.StatusUnauthorized, map[string]string{"erreur": "Authentification requise."}
		if !verifierRequeteAdminMutante(w, r) {
			return
		})
			return
		}

		switch r.Method {
		case http.MethodGet:
			brut, err := os.ReadFile(configPath)
			if err != nil {
				log.Printf("erreur interne /api/sonde : %v", err)
			ecrireJSON(w, http.StatusInternalServerError, map[string]string{"erreur": "Erreur interne lors de la lecture de l'historique."})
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
			ecrireJSON(w, http.StatusUnauthorized, map[string]string{"erreur": "Authentification requise."}
		if !verifierRequeteAdminMutante(w, r) {
			return
		})
			return
		}

		var sonde config.Sonde
		if err := json.NewDecoder(io.LimitReader(r.Body, 64<<10)).Decode(&sonde); err != nil {
			ecrireJSON(w, http.StatusBadRequest, map[string]string{"erreur": "Paramètres de sonde invalides."})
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
			ecrireJSON(w, http.StatusUnauthorized, map[string]string{"erreur": "Authentification requise."}
		if !verifierRequeteAdminMutante(w, r) {
			return
		})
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

	mux.HandleFunc("/logo.svg", func(w http.ResponseWriter, r *http.Request) {
		data, err := frontend.Fichiers.ReadFile("favicon.svg")
		if err != nil {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "image/svg+xml; charset=utf-8")
		w.Header().Set("Cache-Control", "public, max-age=86400")
		_, _ = w.Write(data)
	})

	mux.HandleFunc("/api/incidents", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "méthode non autorisée", http.StatusMethodNotAllowed)
			return
		}
		if !exigerAccesPrive(w, r) {
			return
		}
		limite := 50
		if raw := strings.TrimSpace(r.URL.Query().Get("limite")); raw != "" {
			if n, err := strconv.Atoi(raw); err == nil && n > 0 {
				limite = n
			}
		}
		sondeID := strings.TrimSpace(r.URL.Query().Get("sonde_id"))
		var liste []storage.Incident
		var err error
		if sondeID != "" {
			jours := 7
			if rawJ := strings.TrimSpace(r.URL.Query().Get("jours")); rawJ != "" {
				if j, errJ := strconv.Atoi(rawJ); errJ == nil && j > 0 && j <= 365 {
					jours = j
				}
			}
			liste, err = moteur.Store().ListerIncidentsSonde(r.Context(), sondeID, jours, limite)
		} else {
			liste, err = moteur.Store().ListerIncidents(r.Context(), limite)
		}
		if err != nil {
			ecrireJSON(w, http.StatusInternalServerError, map[string]string{"erreur": "lecture incidents impossible"})
			return
		}
		_, estAdmin := auth.UtilisateurSession(r)
		ecrireJSON(w, http.StatusOK, map[string]any{
			"incidents": liste,
			"peut_ack":  auth.EstActif() && estAdmin,
		})
	})

	mux.HandleFunc("/api/incidents/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost && r.Method != http.MethodDelete {
			http.Error(w, "méthode non autorisée", http.StatusMethodNotAllowed)
			return
		}
		utilisateur, ok := auth.UtilisateurSession(r)
		if !auth.EstActif() || !ok {
			ecrireJSON(w, http.StatusUnauthorized, map[string]string{"erreur": "Authentification administrateur requise."})
			return
		}

		chemin := strings.TrimPrefix(r.URL.Path, "/api/incidents/")
		parties := strings.Split(strings.Trim(chemin, "/"), "/")
		if len(parties) != 2 || parties[1] != "ack" {
			http.NotFound(w, r)
			return
		}
		id, err := strconv.ParseInt(parties[0], 10, 64)
		if err != nil || id <= 0 {
			ecrireJSON(w, http.StatusBadRequest, map[string]string{"erreur": "identifiant d'incident invalide"})
			return
		}

		if r.Method == http.MethodDelete {
			trouve, err := moteur.Store().DesacquitterIncident(r.Context(), id)
			if err != nil {
				ecrireJSON(w, http.StatusInternalServerError, map[string]string{"erreur": "désacquittement impossible"})
				return
			}
			if !trouve {
				ecrireJSON(w, http.StatusNotFound, map[string]string{"erreur": "incident introuvable"})
				return
			}
			ecrireJSON(w, http.StatusOK, map[string]any{"acquitte": false})
			return
		}

		var req struct {
			Note string `json:"note"`
		}
		if r.Body != nil {
			_ = json.NewDecoder(io.LimitReader(r.Body, 4096)).Decode(&req)
		}
		note := strings.TrimSpace(req.Note)
		if len(note) > 240 {
			note = note[:240]
		}
		now := time.Now()
		trouve, err := moteur.Store().AcquitterIncident(r.Context(), id, utilisateur, note, now)
		if err != nil {
			ecrireJSON(w, http.StatusInternalServerError, map[string]string{"erreur": "acquittement impossible"})
			return
		}
		if !trouve {
			ecrireJSON(w, http.StatusNotFound, map[string]string{"erreur": "incident introuvable"})
			return
		}
		ecrireJSON(w, http.StatusOK, map[string]any{
			"acquitte": true,
			"ack_par":  utilisateur,
			"ack_unix": now.Unix(),
			"ack_note": note,
		})
	})

	mux.HandleFunc("/api/admin/backup", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "méthode non autorisée", http.StatusMethodNotAllowed)
			return
		}
		if _, ok := auth.UtilisateurSession(r); !auth.EstActif() || !ok {
			ecrireJSON(w, http.StatusUnauthorized, map[string]string{"erreur": "Authentification administrateur requise."})
			return
		}
		servirArchiveBackup(w, r, configPath, moteur.Store())
	})

	serveAdminHTML := func(w http.ResponseWriter, r *http.Request) {
		servirHTMLVersionne(w, "admin.html", "page admin introuvable")
	}
	mux.HandleFunc("/admin", serveAdminHTML)
	mux.HandleFunc("/admin/", serveAdminHTML)

	fileServer := http.FileServer(http.FS(frontend.Fichiers))
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" || r.URL.Path == "/index.html" {
			servirHTMLVersionne(w, "index.html", "page d'accueil introuvable")
			return
		}
		fileServer.ServeHTTP(w, r)
	})
	statutHosts := chargerHotesStatut()
	if len(statutHosts) > 0 {
		log.Printf("Domaine(s) dédié(s) page publique (/statut) : %s", strings.TrimSpace(os.Getenv("LOUPE_STATUT_HOST")))
	}
	return avecCompressionEtCache(avecEntetesSecurite(avecIsolationHoteStatut(statutHosts, serveStatutHTML, mux)))
}
