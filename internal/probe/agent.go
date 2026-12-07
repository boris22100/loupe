package probe

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/boris22100/loupe/internal/agent"
	"github.com/boris22100/loupe/internal/config"
)

func fmtDureeCourte(sec int64) string {
	if sec < 60 {
		return fmt.Sprintf("%ds", sec)
	}
	min := sec / 60
	if min < 60 {
		return fmt.Sprintf("%dmin", min)
	}
	h := min / 60
	if h < 24 {
		return fmt.Sprintf("%dh%02d", h, min%60)
	}
	j := h / 24
	return fmt.Sprintf("%dj %dh", j, h%24)
}

func checkAgent(_ context.Context, s config.Sonde) Resultat {
	debut := time.Now()
	id := strings.TrimSpace(s.AgentID)
	if id == "" {
		return Resultat{Statut: "erreur", Valeur: "Config", Detail: "agent_id manquant"}
	}

	entree, ok := agent.RegistreGlobal.Dernier(id)
	if !ok {
		return Resultat{
			Statut:    "erreur",
			LatenceMs: time.Since(debut).Milliseconds(),
			Valeur:    "En attente",
			Detail:    fmt.Sprintf("Aucun relevé reçu de l'agent %s", id),
		}
	}

	delai := s.DelaiExpiration
	if delai <= 0 {
		delai = 90
	}
	age := time.Since(entree.RecuLe)
	r := entree.Rapport
	if age > time.Duration(delai)*time.Second {
		return Resultat{
			Statut:    "erreur",
			LatenceMs: time.Since(debut).Milliseconds(),
			Valeur:    "Hors ligne",
			Detail:    fmt.Sprintf("Dernier relevé de %s il y a %d s (seuil %d s)", id, int(age.Seconds()), delai),
		}
	}

	seuilCPU := s.SeuilCPU
	if seuilCPU <= 0 {
		seuilCPU = 90
	}
	seuilRAM := s.SeuilRAM
	if seuilRAM <= 0 {
		seuilRAM = 90
	}
	seuilDisque := s.SeuilDisque
	if seuilDisque <= 0 {
		seuilDisque = 85
	}
	seuilTempCPU := s.SeuilTempCPU
	if seuilTempCPU <= 0 {
		seuilTempCPU = 80
	}
	seuilNVMe := s.SeuilNVMe
	if seuilNVMe <= 0 {
		seuilNVMe = 65
	}

	statut := "ok"
	elever := func(niv string) {
		if niv == "erreur" {
			statut = "erreur"
		} else if niv == "degrade" && statut == "ok" {
			statut = "degrade"
		}
	}

	if r.CPUPct >= float64(seuilCPU) {
		elever("degrade")
	}
	if r.RAMPct >= float64(seuilRAM) {
		elever("degrade")
	}
	if r.DisquePct >= 95 {
		elever("erreur")
	} else if r.DisquePct >= float64(seuilDisque) {
		elever("degrade")
	}
	if r.TempCPU > 0 {
		if r.TempCPU >= float64(seuilTempCPU+10) {
			elever("erreur")
		} else if r.TempCPU >= float64(seuilTempCPU) {
			elever("degrade")
		}
	}
	if r.TempNVMe > 0 {
		if r.TempNVMe >= float64(seuilNVMe+10) {
			elever("erreur")
		} else if r.TempNVMe >= float64(seuilNVMe) {
			elever("degrade")
		}
	}
	if r.DockerPresent && r.DockerActifs < r.DockerTotal {
		elever("degrade")
	}
	var procManquants []string
	procTotal := len(r.Processus)
	procActifs := 0
	if procTotal > 0 {
		for nom, actif := range r.Processus {
			if actif {
				procActifs++
			} else {
				procManquants = append(procManquants, nom)
			}
		}
		sort.Strings(procManquants)
		if len(procManquants) > 0 {
			elever("erreur")
		}
	}

	parties := make([]string, 0, 7)
	if r.Hostname != "" {
		parties = append(parties, r.Hostname)
	}
	parties = append(parties,
		fmt.Sprintf("CPU %.0f%%", r.CPUPct),
		fmt.Sprintf("RAM %.0f%%", r.RAMPct),
		fmt.Sprintf("Disque %.0f%%", r.DisquePct),
	)
	if r.TempCPU > 0 {
		parties = append(parties, fmt.Sprintf("CPU %.0f°C", r.TempCPU))
	}
	if r.TempNVMe > 0 {
		parties = append(parties, fmt.Sprintf("NVMe %.0f°C", r.TempNVMe))
	}
	if r.DockerPresent {
		parties = append(parties, fmt.Sprintf("Docker %d/%d", r.DockerActifs, r.DockerTotal))
	}
	if r.NetRxBps > 0 || r.NetTxBps > 0 {
		parties = append(parties, formaterDebitPaire(r.NetRxBps, r.NetTxBps))
	}
	if procTotal > 0 {
		if len(procManquants) > 0 {
			parties = append(parties, fmt.Sprintf("Proc %d/%d (KO: %s)", procActifs, procTotal, strings.Join(procManquants, ",")))
		} else {
			parties = append(parties, fmt.Sprintf("Proc %d/%d", procActifs, procTotal))
		}
	}
	if r.UptimeSec > 0 {
		parties = append(parties, "up "+fmtDureeCourte(r.UptimeSec))
	}

	valeur := fmt.Sprintf("CPU %.0f%%", r.CPUPct)
	if r.TempCPU > 0 {
		valeur = fmt.Sprintf("%.0f%% · %.0f°C", r.CPUPct, r.TempCPU)
	}

	return Resultat{
		Statut:    statut,
		LatenceMs: time.Since(debut).Milliseconds(),
		Valeur:    valeur,
		Detail:    strings.Join(parties, " · "),
	}
}
