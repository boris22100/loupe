package probe

import (
	"github.com/boris22100/loupe/internal/version"
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"golang.org/x/net/icmp"
	"golang.org/x/net/ipv4"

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
	case "docker_conteneur", "conteneur":
		return checkDockerConteneur(ctx, s)
	case "ping", "icmp":
		return checkPing(ctx, s)
	case "tls":
		return checkTLS(ctx, s)
	case "systeme", "hote":
		return checkSysteme(ctx, s)
	case "temperature", "temperatures", "materiel":
		return checkTemperature(ctx, s)
	case "pangolin":
		return checkPangolin(ctx, s)
	case "agent":
		return checkAgent(ctx, s)
	case "smtp", "smtps":
		return checkMail(ctx, s, strings.ToLower(s.Type))
	case "imap", "imaps":
		return checkMail(ctx, s, strings.ToLower(s.Type))
	default:
		return Resultat{
			Statut: "erreur",
			Detail: fmt.Sprintf("type de sonde inconnu : %s", s.Type),
		}
	}
}


var probeHTTPTransport = &http.Transport{
	DisableKeepAlives:     true,
	TLSHandshakeTimeout:   5 * time.Second,
	ResponseHeaderTimeout: 10 * time.Second,
}

func checkHTTP(ctx context.Context, s config.Sonde) Resultat {
	debut := time.Now()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, s.URL, nil)
	if err != nil {
		return Resultat{Statut: "erreur", Detail: "URL invalide"}
	}
	req.Header.Set("User-Agent", "Loupe/" + version.Version)

	client := &http.Client{Timeout: 10 * time.Second, Transport: probeHTTPTransport}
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

func checkPing(ctx context.Context, s config.Sonde) Resultat {
	cible := strings.TrimSpace(s.Cible)
	if cible == "" {
		return Resultat{Statut: "erreur", Detail: "cible ping manquante"}
	}

	ips, err := net.DefaultResolver.LookupIP(ctx, "ip4", cible)
	if err != nil || len(ips) == 0 {
		return Resultat{Statut: "erreur", Detail: fmt.Sprintf("hôte %s introuvable", cible)}
	}
	ip := ips[0]

	conn, err := icmp.ListenPacket("udp4", "0.0.0.0")
	if err != nil {
		return Resultat{Statut: "erreur", Detail: "socket ICMP refusé (vérifier ping_group_range)"}
	}
	defer conn.Close()

	seq := int(time.Now().UnixNano() & 0xffff)
	msg := icmp.Message{
		Type: ipv4.ICMPTypeEcho,
		Code: 0,
		Body: &icmp.Echo{
			ID:   os.Getpid() & 0xffff,
			Seq:  seq,
			Data: []byte("loupe"),
		},
	}
	payload, err := msg.Marshal(nil)
	if err != nil {
		return Resultat{Statut: "erreur", Detail: "erreur encodage ICMP"}
	}

	deadline := time.Now().Add(3 * time.Second)
	if dl, ok := ctx.Deadline(); ok && dl.Before(deadline) {
		deadline = dl
	}
	_ = conn.SetDeadline(deadline)

	debut := time.Now()
	if _, err := conn.WriteTo(payload, &net.UDPAddr{IP: ip}); err != nil {
		return Resultat{Statut: "erreur", Detail: fmt.Sprintf("envoi ICMP impossible vers %s", ip)}
	}

	buf := make([]byte, 1500)
	for {
		n, peer, err := conn.ReadFrom(buf)
		if err != nil {
			ms := time.Since(debut).Milliseconds()
			return Resultat{Statut: "erreur", LatenceMs: ms, Detail: fmt.Sprintf("%s ne répond pas au ping", cible)}
		}
		rm, err := icmp.ParseMessage(1, buf[:n])
		if err != nil || rm.Type != ipv4.ICMPTypeEchoReply {
			continue
		}
		if udpPeer, ok := peer.(*net.UDPAddr); ok && !udpPeer.IP.Equal(ip) {
			continue
		}
		if echo, ok := rm.Body.(*icmp.Echo); ok && echo.Seq != seq {
			continue
		}

		duree := time.Since(debut)
		ms := duree.Milliseconds()
		val := fmt.Sprintf("%d ms", ms)
		if ms == 0 {
			val = strings.ReplaceAll(fmt.Sprintf("%.1f ms", float64(duree.Microseconds())/1000.0), ".", ",")
		}
		return Resultat{
			Statut:    "ok",
			LatenceMs: ms,
			Valeur:    val,
			Detail:    fmt.Sprintf("ICMP %s OK", ip.String()),
		}
	}
}

func checkTLS(ctx context.Context, s config.Sonde) Resultat {
	cible := strings.TrimSpace(s.Cible)
	if cible == "" {
		return Resultat{Statut: "erreur", Detail: "cible TLS manquante"}
	}
	host, _, err := net.SplitHostPort(cible)
	if err != nil {
		host = cible
		cible = net.JoinHostPort(host, "443")
	}
	sni := strings.TrimSpace(s.NomServeur)
	if sni == "" {
		sni = host
	}

	debut := time.Now()
	dialer := &tls.Dialer{
		NetDialer: &net.Dialer{Timeout: 6 * time.Second},
		Config:    &tls.Config{ServerName: sni},
	}
	conn, err := dialer.DialContext(ctx, "tcp", cible)
	ms := time.Since(debut).Milliseconds()
	if err != nil {
		return Resultat{Statut: "erreur", LatenceMs: ms, Detail: fmt.Sprintf("échec TLS sur %s", cible)}
	}
	defer conn.Close()

	tlsConn, ok := conn.(*tls.Conn)
	if !ok || len(tlsConn.ConnectionState().PeerCertificates) == 0 {
		return Resultat{Statut: "erreur", LatenceMs: ms, Detail: "aucun certificat présenté"}
	}

	cert := tlsConn.ConnectionState().PeerCertificates[0]
	jours := int(time.Until(cert.NotAfter).Hours() / 24)
	emetteur := cert.Issuer.CommonName
	if emetteur == "" && len(cert.Issuer.Organization) > 0 {
		emetteur = cert.Issuer.Organization[0]
	}

	alerte := s.JoursAlerte
	if alerte <= 0 {
		alerte = 14
	}
	critique := s.JoursCritique
	if critique <= 0 {
		critique = 3
	}

	statut := "ok"
	valeur := fmt.Sprintf("%d j", jours)
	if time.Now().After(cert.NotAfter) {
		statut = "erreur"
		valeur = "expiré"
	} else if jours <= critique {
		statut = "erreur"
	} else if jours <= alerte {
		statut = "degrade"
	}

	detail := fmt.Sprintf("expire le %s", cert.NotAfter.Format("02/01/2006"))
	if emetteur != "" {
		detail += " · " + emetteur
	}

	return Resultat{
		Statut:    statut,
		LatenceMs: ms,
		Valeur:    valeur,
		Detail:    detail,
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

	client := &http.Client{Timeout: 6 * time.Second, Transport: probeHTTPTransport}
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

func dockerClient(socket string) *http.Client {
	if socket == "" {
		socket = "/var/run/docker.sock"
	}
	return &http.Client{
		Timeout: 5 * time.Second,
		Transport: &http.Transport{
			DisableKeepAlives: true,
			DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
				var d net.Dialer
				return d.DialContext(ctx, "unix", socket)
			},
		},
	}
}

func checkDocker(ctx context.Context, s config.Sonde) Resultat {
	client := dockerClient(s.Socket)

	debut := time.Now()
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, "http://docker/containers/json?all=1", nil)
	resp, err := client.Do(req)
	ms := time.Since(debut).Milliseconds()
	if err != nil {
		return Resultat{Statut: "erreur", LatenceMs: ms, Detail: "socket Docker inaccessible"}
	}
	defer resp.Body.Close()

	var conteneurs []struct {
		Names []string `json:"Names"`
		State string   `json:"State"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&conteneurs); err != nil {
		return Resultat{Statut: "erreur", LatenceMs: ms, Detail: "lecture Docker impossible"}
	}

	ignores := make(map[string]bool, len(s.Ignorer))
	for _, n := range s.Ignorer {
		ignores[strings.TrimPrefix(strings.TrimSpace(n), "/")] = true
	}

	actifs, total := 0, 0
	for _, c := range conteneurs {
		ignore := false
		for _, n := range c.Names {
			if ignores[strings.TrimPrefix(n, "/")] {
				ignore = true
				break
			}
		}
		if ignore {
			continue
		}
		total++
		if c.State == "running" {
			actifs++
		}
	}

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

func formaterUptime(d time.Duration) string {
	if d < 0 {
		d = 0
	}
	sec := int(d.Seconds())
	if sec < 60 {
		return fmt.Sprintf("%d s", sec)
	}
	min := sec / 60
	if min < 60 {
		return fmt.Sprintf("%d min", min)
	}
	h := min / 60
	if h < 24 {
		return fmt.Sprintf("%d h %d min", h, min%60)
	}
	j := h / 24
	return fmt.Sprintf("%d j %d h", j, h%24)
}

func checkDockerConteneur(ctx context.Context, s config.Sonde) Resultat {
	nom := strings.TrimSpace(s.Conteneur)
	if nom == "" {
		nom = strings.TrimSpace(s.Cible)
	}
	if nom == "" {
		return Resultat{Statut: "erreur", Detail: "nom de conteneur manquant"}
	}

	client := dockerClient(s.Socket)
	debut := time.Now()
	endpoint := "http://docker/containers/" + url.PathEscape(nom) + "/json"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return Resultat{Statut: "erreur", Detail: "requête Docker invalide"}
	}
	resp, err := client.Do(req)
	ms := time.Since(debut).Milliseconds()
	if err != nil {
		return Resultat{Statut: "erreur", LatenceMs: ms, Detail: "socket Docker inaccessible"}
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return Resultat{Statut: "erreur", LatenceMs: ms, Detail: fmt.Sprintf("conteneur %s introuvable", nom)}
	}
	if resp.StatusCode != http.StatusOK {
		return Resultat{Statut: "erreur", LatenceMs: ms, Detail: fmt.Sprintf("API Docker HTTP %d", resp.StatusCode)}
	}

	var info struct {
		RestartCount int `json:"RestartCount"`
		State        struct {
			Status    string `json:"Status"`
			Running   bool   `json:"Running"`
			ExitCode  int    `json:"ExitCode"`
			StartedAt string `json:"StartedAt"`
			Health    *struct {
				Status string `json:"Status"`
			} `json:"Health"`
		} `json:"State"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&info); err != nil {
		return Resultat{Statut: "erreur", LatenceMs: ms, Detail: "réponse Docker illisible"}
	}

	if !info.State.Running {
		return Resultat{
			Statut:    "erreur",
			LatenceMs: ms,
			Valeur:    info.State.Status,
			Detail:    fmt.Sprintf("arrêté (code %d)", info.State.ExitCode),
		}
	}

	uptime := "actif"
	if t, err := time.Parse(time.RFC3339Nano, info.State.StartedAt); err == nil {
		uptime = formaterUptime(time.Since(t))
	}

	statut := "ok"
	parties := []string{"en ligne"}
	if info.State.Health != nil {
		switch info.State.Health.Status {
		case "healthy":
			parties = append(parties, "sain")
		case "starting":
			statut = "degrade"
			parties = append(parties, "démarrage healthcheck")
		case "unhealthy":
			statut = "erreur"
			parties = append(parties, "healthcheck en échec")
		}
	}
	if info.RestartCount > 0 {
		pluriel := ""
		if info.RestartCount > 1 {
			pluriel = "s"
		}
		parties = append(parties, fmt.Sprintf("%d redémarrage%s", info.RestartCount, pluriel))
	}

	return Resultat{
		Statut:    statut,
		LatenceMs: ms,
		Valeur:    uptime,
		Detail:    strings.Join(parties, " · "),
	}
}
