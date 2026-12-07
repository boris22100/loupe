package agent

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

func parseListeProcessus(raw string) []string {
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	var out []string
	vu := make(map[string]bool)
	for _, p := range strings.Split(raw, ",") {
		nom := strings.TrimSpace(p)
		if nom != "" && !vu[nom] {
			vu[nom] = true
			out = append(out, nom)
		}
	}
	return out
}

func listerProcessusActifs(procDir string) map[string]bool {
	actifs := make(map[string]bool)
	entrees, err := os.ReadDir(procDir)
	if err != nil {
		return actifs
	}
	for _, e := range entrees {
		if !e.IsDir() {
			continue
		}
		if _, err := strconv.Atoi(e.Name()); err != nil {
			continue
		}
		data, err := os.ReadFile(filepath.Join(procDir, e.Name(), "comm"))
		if err != nil {
			continue
		}
		nom := strings.TrimSpace(string(data))
		if nom != "" {
			actifs[nom] = true
		}
	}
	return actifs
}

func verifierProcessus(procDir string, noms []string) map[string]bool {
	if len(noms) == 0 {
		return nil
	}
	actifs := listerProcessusActifs(procDir)
	res := make(map[string]bool, len(noms))
	for _, nom := range noms {
		res[nom] = actifs[nom]
	}
	return res
}
