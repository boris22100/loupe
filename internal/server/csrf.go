package server

import (
	"net/http"
	"strings"
)

// exigerMutationLegitime applique les contrôles CSRF (audit L1) à toute requête
// mutative authentifiée par cookie. SameSite=Strict ne suffit pas : une page
// hébergée sur un sous-domaine voisin peut toujours émettre des requêtes
// same-site. Trois barrières indépendantes :
//  1. Sec-Fetch-Site : refus de toute requête dont le site d'origine n'est pas
//     same-origin (ou "none" pour les requêtes sans contexte d'origine).
//  2. Origin : si présent, doit correspondre à l'hôte effectivement servi.
//  3. Content-Type : application/json exigé sur les endpoints JSON mutatifs
//     (les formulaires cross-site ne peuvent pas forger ce Content-Type).
//
// Renvoie true si la requête est acceptée ; sinon une réponse 403/415 est
// déjà écrite.
func exigerMutationLegitime(w http.ResponseWriter, r *http.Request, exigerJSON bool) bool {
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
	if exigerJSON {
		ct := strings.ToLower(strings.TrimSpace(r.Header.Get("Content-Type")))
		if !strings.HasPrefix(ct, "application/json") {
			ecrireJSON(w, http.StatusUnsupportedMediaType, map[string]string{"erreur": "Content-Type application/json requis."})
			return false
		}
	}
	return true
}

// origineAutorisee vérifie que l'Origin correspond à l'hôte servi (Host, ou
// X-Forwarded-Host uniquement derrière un proxy de confiance).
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
	// Une requête servie en HTTPS ne peut pas provenir d'une origine http.
	if estHTTPS(r) && schema != "https" {
		return false
	}
	return true
}
