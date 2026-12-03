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
