package probe

import (
	"github.com/boris22100/loupe/internal/version"
	"context"
	"crypto/tls"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"sync"
	"time"

	"gopkg.in/yaml.v3"

	"github.com/boris22100/loupe/internal/config"
)

type sousResultat struct {
	statut string
	ms     int64
	texte  string
}

func checkPangolin(ctx context.Context, s config.Sonde) Resultat {
	extURL := strings.TrimSpace(s.URL)
	intCible := strings.TrimSpace(s.CibleInterne)
	if extURL == "" && intCible == "" {
		return Resultat{Statut: "erreur", Detail: "URL externe et cible interne manquantes"}
	}

	extHost := ""
	if u, err := url.Parse(extURL); err == nil && u.Host != "" {
		extHost = u.Host
	}

	var extRes, intRes sousResultat
	var wg sync.WaitGroup

	if extURL != "" {
		wg.Add(1)
		go func() {
			defer wg.Done()
			extRes = verifierExternePangolin(ctx, extURL, s.VerifierTLS, s.SSOActif, s.CodeAttendu)
		}()
	}

	if intCible != "" {
		wg.Add(1)
		go func() {
			defer wg.Done()
			intRes = verifierInternePangolin(ctx, intCible, extHost)
		}()
	}

	wg.Wait()

	var statut string
	var latence int64
	var parties []string

	switch {
	case extURL != "" && intCible != "":
		latence = extRes.ms
		parties = append(parties, extRes.texte, intRes.texte)
		switch {
		case extRes.statut == "erreur":
			statut = "erreur"
		case intRes.statut == "erreur":
			if s.SSOActif {
				statut = "erreur"
			} else {
				statut = "degrade"
			}
		case extRes.statut == "degrade":
			statut = "degrade"
		default:
			statut = "ok"
		}
	case extURL != "":
		statut = extRes.statut
		latence = extRes.ms
		parties = append(parties, extRes.texte)
	default:
		statut = intRes.statut
		latence = intRes.ms
		parties = append(parties, intRes.texte)
	}

	return Resultat{
		Statut:    statut,
		LatenceMs: latence,
		Valeur:    fmt.Sprintf("%d ms", latence),
		Detail:    strings.Join(parties, " · "),
	}
}

func verifierExternePangolin(ctx context.Context, rawURL string, verifierTLS, ssoActif bool, codeAttendu int) sousResultat {
	debut := time.Now()
	if strings.HasPrefix(strings.ToLower(rawURL), "tcp://") {
		addr := strings.TrimPrefix(rawURL, "tcp://")
		d := net.Dialer{Timeout: 5 * time.Second}
		conn, err := d.DialContext(ctx, "tcp", addr)
		ms := time.Since(debut).Milliseconds()
		if err != nil {
			return sousResultat{statut: "erreur", ms: ms, texte: fmt.Sprintf("Ext %s injoignable", addr)}
		}
		conn.Close()
		return sousResultat{statut: "ok", ms: ms, texte: fmt.Sprintf("Ext TCP OK (%d ms)", ms)}
	}

	parsed, err := url.Parse(rawURL)
	if err != nil || parsed.Host == "" {
		return sousResultat{statut: "erreur", texte: "Ext URL invalide"}
	}
	origHost := parsed.Hostname()

	client := &http.Client{
		Timeout:   10 * time.Second,
		Transport: probeHTTPTransport,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 5 {
				return http.ErrUseLastResponse
			}
			// Ne pas suivre une redirection vers le portail SSO afin de conserver le statut et le TLS du domaine ciblé
			if !strings.EqualFold(req.URL.Hostname(), origHost) {
				return http.ErrUseLastResponse
			}
			return nil
		},
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return sousResultat{statut: "erreur", texte: "Ext requête invalide"}
	}
	req.Header.Set("User-Agent", "Loupe/" + version.Version)

	resp, err := client.Do(req)
	ms := time.Since(debut).Milliseconds()
	if err != nil {
		return sousResultat{statut: "erreur", ms: ms, texte: "Ext injoignable"}
	}
	defer resp.Body.Close()

	code := resp.StatusCode
	okCode := false
	if codeAttendu > 0 {
		okCode = code == codeAttendu
		if !okCode && ssoActif && ((code >= 300 && code < 400) || code == 401 || code == 403) {
			okCode = true
		}
	} else if ssoActif {
		okCode = (code >= 200 && code < 400) || code == 401 || code == 403
	} else {
		okCode = code >= 200 && code < 400
	}

	statut := "ok"
	if !okCode {
		statut = "erreur"
	}

	label := fmt.Sprintf("Ext HTTP %d", code)
	if ssoActif && (code >= 300 || code == 401 || code == 403) {
		label += " (SSO)"
	}

	if verifierTLS && resp.TLS != nil && len(resp.TLS.PeerCertificates) > 0 {
		cert := resp.TLS.PeerCertificates[0]
		jours := int(time.Until(cert.NotAfter).Hours() / 24)
		if time.Now().After(cert.NotAfter) {
			statut = "erreur"
			label += " · TLS expiré"
		} else if jours <= 3 {
			statut = "erreur"
			label += fmt.Sprintf(" · TLS %d j", jours)
		} else if jours <= 14 {
			if statut == "ok" {
				statut = "degrade"
			}
			label += fmt.Sprintf(" · TLS %d j", jours)
		} else {
			label += fmt.Sprintf(" · TLS %d j", jours)
		}
	}

	return sousResultat{statut: statut, ms: ms, texte: label}
}

func cibleCourte(raw string) string {
	s := strings.TrimSpace(raw)
	s = strings.TrimPrefix(s, "https://")
	s = strings.TrimPrefix(s, "http://")
	s = strings.TrimPrefix(s, "tcp://")
	return s
}

func verifierInternePangolin(ctx context.Context, cible, extHost string) sousResultat {
	debut := time.Now()
	low := strings.ToLower(cible)
	court := cibleCourte(cible)

	if strings.HasPrefix(low, "http://") || strings.HasPrefix(low, "https://") {
		tr := &http.Transport{
			DisableKeepAlives: true,
			TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
		}
		defer tr.CloseIdleConnections()

		client := &http.Client{
			Timeout:   5 * time.Second,
			Transport: tr,
			CheckRedirect: func(req *http.Request, via []*http.Request) error {
				return http.ErrUseLastResponse
			},
		}

		req, err := http.NewRequestWithContext(ctx, http.MethodGet, cible, nil)
		if err != nil {
			return sousResultat{statut: "erreur", texte: fmt.Sprintf("Int %s invalide", court)}
		}
		if extHost != "" {
			req.Host = extHost
		}
		req.Header.Set("X-Forwarded-Proto", "https")
		req.Header.Set("User-Agent", "Loupe/" + version.Version)

		resp, err := client.Do(req)
		ms := time.Since(debut).Milliseconds()
		if err != nil {
			return sousResultat{statut: "erreur", ms: ms, texte: fmt.Sprintf("Int %s injoignable", court)}
		}
		resp.Body.Close()

		if resp.StatusCode >= 500 {
			return sousResultat{statut: "erreur", ms: ms, texte: fmt.Sprintf("Int %s HTTP %d", court, resp.StatusCode)}
		}
		return sousResultat{statut: "ok", ms: ms, texte: fmt.Sprintf("Int %s OK (%d ms)", court, ms)}
	}

	addr := strings.TrimPrefix(cible, "tcp://")
	d := net.Dialer{Timeout: 5 * time.Second}
	conn, err := d.DialContext(ctx, "tcp", addr)
	ms := time.Since(debut).Milliseconds()
	if err != nil {
		return sousResultat{statut: "erreur", ms: ms, texte: fmt.Sprintf("Int %s injoignable", court)}
	}
	conn.Close()
	return sousResultat{statut: "ok", ms: ms, texte: fmt.Sprintf("Int %s TCP OK (%d ms)", court, ms)}
}

// --- Analyseur de blueprints.yaml Pangolin ---

type bpDocument struct {
	ProxyResources map[string]bpProxyResource `yaml:"proxy-resources"`
}

type bpProxyResource struct {
	Name       string     `yaml:"name"`
	Mode       string     `yaml:"mode"`
	Enabled    *bool      `yaml:"enabled"`
	FullDomain string     `yaml:"full-domain"`
	SSL        *bool      `yaml:"ssl"`
	Auth       bpAuth     `yaml:"auth"`
	Targets    []bpTarget `yaml:"targets"`
}

type bpAuth struct {
	SSOEnabled bool `yaml:"sso-enabled"`
}

type bpTarget struct {
	Site     string `yaml:"site"`
	Method   string `yaml:"method"`
	Hostname string `yaml:"hostname"`
	Port     int    `yaml:"port"`
	Enabled  *bool  `yaml:"enabled"`
	Path     string `yaml:"path"`
	Priority int    `yaml:"priority"`
}

type RessourceBlueprint struct {
	Slug         string `json:"slug"`
	Nom          string `json:"nom"`
	Mode         string `json:"mode"`
	Actif        bool   `json:"actif"`
	URL          string `json:"url"`
	VerifierTLS  bool   `json:"verifier_tls"`
	SSOActif     bool   `json:"sso_actif"`
	CibleInterne string `json:"cible_interne"`
	Site         string `json:"site"`
}

type ResultatBlueprint struct {
	Org        string               `json:"org"`
	Sites      []string             `json:"sites"`
	Ressources []RessourceBlueprint `json:"ressources"`
}

func boolOuVrai(b *bool) bool {
	if b == nil {
		return true
	}
	return *b
}

func choisirCiblePrincipale(targets []bpTarget) (bpTarget, bool) {
	if len(targets) == 0 {
		return bpTarget{}, false
	}
	copie := append([]bpTarget(nil), targets...)
	sort.SliceStable(copie, func(i, j int) bool {
		ei, ej := boolOuVrai(copie[i].Enabled), boolOuVrai(copie[j].Enabled)
		if ei != ej {
			return ei
		}
		pi, pj := strings.TrimSpace(copie[i].Path) == "", strings.TrimSpace(copie[j].Path) == ""
		if pi != pj {
			return pi
		}
		return copie[i].Priority < copie[j].Priority
	})
	return copie[0], true
}

func AnalyserBlueprintPangolin(brut []byte) (*ResultatBlueprint, error) {
	if len(strings.TrimSpace(string(brut))) == 0 {
		return nil, fmt.Errorf("blueprint YAML vide")
	}

	org := ""
	for _, ligne := range strings.Split(string(brut), "\n") {
		l := strings.TrimSpace(ligne)
		if strings.HasPrefix(l, "#") {
			clean := strings.TrimSpace(strings.TrimPrefix(l, "#"))
			if strings.HasPrefix(strings.ToLower(clean), "org:") {
				org = strings.TrimSpace(clean[4:])
				break
			}
		} else if l != "" {
			break
		}
	}

	var doc bpDocument
	if err := yaml.Unmarshal(brut, &doc); err != nil {
		return nil, fmt.Errorf("analyse YAML du blueprint : %w", err)
	}
	if len(doc.ProxyResources) == 0 {
		return nil, fmt.Errorf("aucune section proxy-resources détectée dans ce fichier")
	}

	sitesMap := make(map[string]struct{})
	ressources := make([]RessourceBlueprint, 0, len(doc.ProxyResources))

	for slug, r := range doc.ProxyResources {
		nom := strings.TrimSpace(r.Name)
		if nom == "" {
			nom = slug
		}
		mode := strings.ToLower(strings.TrimSpace(r.Mode))
		if mode == "" {
			mode = "http"
		}
		actif := boolOuVrai(r.Enabled)
		ssl := boolOuVrai(r.SSL)
		domaine := strings.TrimSpace(r.FullDomain)

		extURL := ""
		verifierTLS := false
		if mode == "http" && domaine != "" {
			if ssl {
				extURL = "https://" + domaine
				verifierTLS = true
			} else {
				extURL = "http://" + domaine
			}
		}

		cibleInterne := ""
		site := ""
		if tgt, ok := choisirCiblePrincipale(r.Targets); ok && strings.TrimSpace(tgt.Hostname) != "" {
			site = strings.TrimSpace(tgt.Site)
			if site != "" {
				sitesMap[site] = struct{}{}
			}
			hostPort := strings.TrimSpace(tgt.Hostname)
			if tgt.Port > 0 {
				hostPort = fmt.Sprintf("%s:%d", hostPort, tgt.Port)
			}
			meth := strings.ToLower(strings.TrimSpace(tgt.Method))
			if mode == "http" && (meth == "http" || meth == "https") {
				cibleInterne = meth + "://" + hostPort
			} else if mode == "http" && tgt.Port == 443 {
				cibleInterne = "https://" + hostPort
			} else if mode == "http" {
				cibleInterne = "http://" + hostPort
			} else {
				cibleInterne = "tcp://" + hostPort
			}
		}

		ressources = append(ressources, RessourceBlueprint{
			Slug:         slug,
			Nom:          nom,
			Mode:         mode,
			Actif:        actif,
			URL:          extURL,
			VerifierTLS:  verifierTLS,
			SSOActif:     r.Auth.SSOEnabled,
			CibleInterne: cibleInterne,
			Site:         site,
		})
	}

	sort.Slice(ressources, func(i, j int) bool {
		return strings.ToLower(ressources[i].Nom) < strings.ToLower(ressources[j].Nom)
	})

	sites := make([]string, 0, len(sitesMap))
	for s := range sitesMap {
		sites = append(sites, s)
	}
	sort.Strings(sites)

	return &ResultatBlueprint{
		Org:        org,
		Sites:      sites,
		Ressources: ressources,
	}, nil
}
