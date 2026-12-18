package frontend

import (
	"bytes"
	"compress/gzip"
	"io/fs"
	"math"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

func TestGreenITBudgetPoidsEtZeroCDN(t *testing.T) {
	const budgetMaxBytes = 150 * 1024 // 150 Ko non compressés pour toute l'interface embarquée
	const maxSVGBytes = 5 * 1024

	var totalBytes int64
	reExterne := regexp.MustCompile(`(?i)(src|href)\s*=\s*["']https?://|@import\s+url\(["']?https?://`)

	err := fs.WalkDir(Fichiers, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		data, err := fs.ReadFile(Fichiers, path)
		if err != nil {
			return err
		}
		totalBytes += int64(len(data))

		if strings.HasSuffix(path, ".svg") && len(data) > maxSVGBytes {
			t.Errorf("Green IT : %s dépasse %d octets (%d octets)", path, maxSVGBytes, len(data))
		}
		if strings.HasSuffix(path, ".html") || strings.HasSuffix(path, ".css") {
			if match := reExterne.FindString(string(data)); match != "" {
				t.Errorf("Green IT / Souveraineté : ressource externe détectée dans %s (%s)", path, match)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("parcours frontend embed : %v", err)
	}

	if totalBytes > budgetMaxBytes {
		t.Errorf("Green IT : poids total non compressé = %d octets (budget max %d octets)", totalBytes, budgetMaxBytes)
	}

	var gzBuf bytes.Buffer
	gw, _ := gzip.NewWriterLevel(&gzBuf, gzip.DefaultCompression)
	_ = fs.WalkDir(Fichiers, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		if data, err := fs.ReadFile(Fichiers, path); err == nil {
			_, _ = gw.Write(data)
		}
		return nil
	})
	_ = gw.Close()
	if gzBuf.Len() > 50*1024 {
		t.Errorf("Green IT : poids gzip des assets = %.1f Ko (budget max 50 Ko)", float64(gzBuf.Len())/1024.0)
	}
	t.Logf("Green IT OK : brut = %.1f Ko, gzip = %.1f Ko (budget 50 Ko), 0 requête tierce", float64(totalBytes)/1024.0, float64(gzBuf.Len())/1024.0)
}

func TestAccessibiliteStructureHTML(t *testing.T) {
	pages := []string{"index.html", "admin.html", "statut.html"}
	reSVG := regexp.MustCompile(`(?s)<svg\b([^>]*)>`)
	reBtn := regexp.MustCompile(`(?s)<button\b([^>]*)>(.*?)</button>`)

	for _, page := range pages {
		rawBytes, err := fs.ReadFile(Fichiers, page)
		if err != nil {
			t.Fatalf("lecture %s : %v", page, err)
		}
		html := string(rawBytes)

		requis := []string{
			`<html lang="fr"`,
			`name="viewport"`,
			`<title>`,
			`class="skip-link"`,
			`<header`,
			`<main`,
			`<footer`,
		}
		for _, tok := range requis {
			if !strings.Contains(html, tok) {
				t.Errorf("Accessibilité %s : élément requis absent (%s)", page, tok)
			}
		}

		for _, m := range reSVG.FindAllStringSubmatch(html, -1) {
			attrs := m[1]
			if !strings.Contains(attrs, `aria-hidden="true"`) && !strings.Contains(attrs, `aria-label=`) {
				t.Errorf("Accessibilité %s : <svg> sans aria-hidden ou aria-label", page)
			}
		}

		for _, m := range reBtn.FindAllStringSubmatch(html, -1) {
			attrs, contenu := m[1], strings.TrimSpace(m[2])
			if contenu == "" && !strings.Contains(attrs, "aria-label=") {
				t.Errorf("Accessibilité %s : <button> sans libellé ni aria-label", page)
			}
		}
	}
}

func hexToLuminance(hex string) (float64, bool) {
	h := strings.TrimPrefix(strings.TrimSpace(hex), "#")
	if len(h) != 6 {
		return 0, false
	}
	r, err1 := strconv.ParseUint(h[0:2], 16, 8)
	g, err2 := strconv.ParseUint(h[2:4], 16, 8)
	b, err3 := strconv.ParseUint(h[4:6], 16, 8)
	if err1 != nil || err2 != nil || err3 != nil {
		return 0, false
	}
	lin := func(v uint64) float64 {
		c := float64(v) / 255.0
		if c <= 0.03928 {
			return c / 12.92
		}
		return math.Pow((c+0.055)/1.055, 2.4)
	}
	return 0.2126*lin(r) + 0.7152*lin(g) + 0.0722*lin(b), true
}

func ratioContraste(c1, c2 string) (float64, bool) {
	l1, ok1 := hexToLuminance(c1)
	l2, ok2 := hexToLuminance(c2)
	if !ok1 || !ok2 {
		return 0, false
	}
	if l1 < l2 {
		l1, l2 = l2, l1
	}
	return (l1 + 0.05) / (l2 + 0.05), true
}

func TestAccessibiliteContrasteWCAG(t *testing.T) {
	cssBytes, err := fs.ReadFile(Fichiers, "style.css")
	if err != nil {
		t.Fatalf("lecture style.css : %v", err)
	}
	css := string(cssBytes)

	reVar := regexp.MustCompile(`(--[a-z-]+)\s*:\s*(#[0-9a-fA-F]{6})\s*;`)
	paires := [][2]string{
		{"--text", "--bg"},
		{"--text", "--surface"},
		{"--muted", "--bg"},
		{"--muted", "--surface"},
		{"--accent-text", "--accent"},
	}

	for _, theme := range []string{"bowiz", "sombre", "clair"} {
		reBlock := regexp.MustCompile(`:root\[data-theme="` + theme + `"\]\s*\{([^}]+)\}`)
		match := reBlock.FindStringSubmatch(css)
		if len(match) < 2 {
			t.Fatalf("bloc thème %q introuvable dans style.css", theme)
		}
		vars := map[string]string{}
		for _, vm := range reVar.FindAllStringSubmatch(match[1], -1) {
			vars[vm[1]] = vm[2]
		}
		for _, p := range paires {
			c1, c2 := vars[p[0]], vars[p[1]]
			ratio, ok := ratioContraste(c1, c2)
			if !ok {
				t.Errorf("thème %s : couleur manquante pour %s (%q) / %s (%q)", theme, p[0], c1, p[1], c2)
				continue
			}
			if ratio < 4.5 {
				t.Errorf("WCAG AA échoué (%s) : %s (%s) sur %s (%s) = %.2f:1 (minimum 4.50:1)", theme, p[0], c1, p[1], c2, ratio)
			}
		}
	}
}

func TestAucuneVersionEnDurDansFrontend(t *testing.T) {
	reVersion := regexp.MustCompile(`(?i)\b(?:loupe\s+)?v[0-9]+\.[0-9]+\.[0-9]+\b`)
	fichiers := []string{"index.html", "statut.html", "admin.html", "app.js", "statut.js", "admin.js", "style.css"}
	for _, nom := range fichiers {
		data, err := Fichiers.ReadFile(nom)
		if err != nil {
			continue
		}
		if match := reVersion.FindString(string(data)); match != "" {
			t.Errorf("version en dur détectée dans frontend/%s : %q (utiliser {{VERSION}} injecté côté Go)", nom, match)
		}
	}
}

func TestAriaOnglets(t *testing.T) {
	checks := []struct {
		fichier string
		requis  []string
	}{
		{"index.html", []string{`id="main-content"`, `role="tabpanel"`}},
		{"app.js", []string{`aria-controls="main-content"`, `setAttribute("aria-labelledby"`}},
		{"admin.html", []string{`role="tab"`, `aria-controls="ag-panel"`, `id="ag-panel"`, `role="tabpanel"`, `aria-labelledby="ag-tab-compose"`}},
		{"admin.js", []string{`setAttribute("aria-selected"`, `setAttribute("aria-labelledby"`}},
	}
	for _, c := range checks {
		data, err := Fichiers.ReadFile(c.fichier)
		if err != nil {
			t.Fatalf("lecture frontend/%s : %v", c.fichier, err)
		}
		contenu := string(data)
		for _, r := range c.requis {
			if !strings.Contains(contenu, r) {
				t.Errorf("attribut ARIA manquant dans frontend/%s : %s", c.fichier, r)
			}
		}
	}
}

func TestAccesPriveGestion401Dashboard(t *testing.T) {
	// Depuis l'accès privé par défaut (1.1.0), le dashboard anonyme reçoit
	// 401 sur /api/etat et /api/flux. Le frontend doit afficher un message
	// clair et stopper la reconnexion SSE (pas de boucle infinie).
	appJS, err := Fichiers.ReadFile("app.js")
	if err != nil {
		t.Fatalf("lecture frontend/app.js : %v", err)
	}
	contenu := string(appJS)
	requis := []string{
		"afficherAccesPrive",       // bandeau dédié accès privé
		"r.status===401",           // détection 401 sur /api/etat
		"sseSource.close()",        // arrêt propre de l'EventSource
		"Tableau de bord privé",    // message explicite
		`href="/admin"`,            // lien vers l'administration
		"Connexion admin requise.", // journal incidents en 401
	}
	for _, r := range requis {
		if !strings.Contains(contenu, r) {
			t.Errorf("frontend/app.js : gestion 401 incomplète, séquence manquante : %q", r)
		}
	}
	indexHTML, err := Fichiers.ReadFile("index.html")
	if err != nil {
		t.Fatalf("lecture frontend/index.html : %v", err)
	}
	for _, r := range []string{`id="dash-prive"`, `aria-live="polite"`} {
		if !strings.Contains(string(indexHTML), r) {
			t.Errorf("frontend/index.html : élément manquant pour le bandeau accès privé : %q", r)
		}
	}
}
