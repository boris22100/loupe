package probe

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/boris22100/loupe/internal/config"
)

func checkSysteme(ctx context.Context, s config.Sonde) Resultat {
	debut := time.Now()

	procDir := strings.TrimSpace(s.CheminProc)
	if procDir == "" {
		if _, err := os.Stat("/host/proc/stat"); err == nil {
			procDir = "/host/proc"
		} else {
			procDir = "/proc"
		}
	}

	diskPath := strings.TrimSpace(s.CheminDisque)
	if diskPath == "" {
		if _, err := os.Stat("/host/rootfs"); err == nil {
			diskPath = "/host/rootfs"
		} else {
			diskPath = "/"
		}
	}

	cpuPct, err := lireCPU(ctx, filepath.Join(procDir, "stat"))
	if err != nil {
		return Resultat{Statut: "erreur", LatenceMs: time.Since(debut).Milliseconds(), Detail: fmt.Sprintf("lecture CPU : %v", err)}
	}

	ramPct, ramUtilisee, ramTotal, err := lireRAM(filepath.Join(procDir, "meminfo"))
	if err != nil {
		return Resultat{Statut: "erreur", LatenceMs: time.Since(debut).Milliseconds(), Detail: fmt.Sprintf("lecture RAM : %v", err)}
	}

	uptimeStr, err := lireUptime(filepath.Join(procDir, "uptime"))
	if err != nil {
		return Resultat{Statut: "erreur", LatenceMs: time.Since(debut).Milliseconds(), Detail: fmt.Sprintf("lecture uptime : %v", err)}
	}

	disquePct, disqueUtilise, disqueTotal, err := lireDisque(diskPath)
	if err != nil {
		return Resultat{Statut: "erreur", LatenceMs: time.Since(debut).Milliseconds(), Detail: fmt.Sprintf("lecture disque (%s) : %v", diskPath, err)}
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

	statut := "ok"
	if disquePct >= 95 {
		statut = "erreur"
	} else if cpuPct >= float64(seuilCPU) || ramPct >= float64(seuilRAM) || disquePct >= float64(seuilDisque) {
		statut = "degrade"
	}

	detail := fmt.Sprintf(
		"CPU %.0f %% · RAM %.0f %% (%s/%s Go) · Disque %.0f %% (%s/%s Go)",
		cpuPct, ramPct, formaterDecimal(ramUtilisee), formaterDecimal(ramTotal),
		disquePct, formaterDecimal(disqueUtilise), formaterDecimal(disqueTotal),
	)
	if rxBps, txBps, okNet := debitReseauHote(s.ID+":"+procDir, procDir); okNet {
		detail += fmt.Sprintf(" · Réseau ↓%s ↑%s", formaterDebit(rxBps), formaterDebit(txBps))
	}

	return Resultat{
		Statut:    statut,
		LatenceMs: time.Since(debut).Milliseconds(),
		Valeur:    "up " + uptimeStr,
		Detail:    detail,
	}
}

func formaterDecimal(v float64) string {
	return strings.ReplaceAll(fmt.Sprintf("%.1f", v), ".", ",")
}

func lireStatCPU(chemin string) (uint64, uint64, error) {
	f, err := os.Open(chemin)
	if err != nil {
		return 0, 0, err
	}
	defer f.Close()

	sc := bufio.NewScanner(f)
	for sc.Scan() {
		ligne := sc.Text()
		if !strings.HasPrefix(ligne, "cpu ") {
			continue
		}
		champs := strings.Fields(ligne)
		if len(champs) < 5 {
			return 0, 0, fmt.Errorf("format /proc/stat inattendu")
		}
		var total, idle uint64
		for i, c := range champs[1:] {
			v, err := strconv.ParseUint(c, 10, 64)
			if err != nil {
				return 0, 0, err
			}
			total += v
			if i == 3 || i == 4 { // idle + iowait
				idle += v
			}
		}
		return idle, total, nil
	}
	return 0, 0, fmt.Errorf("ligne cpu introuvable")
}

func lireCPU(ctx context.Context, chemin string) (float64, error) {
	idle1, total1, err := lireStatCPU(chemin)
	if err != nil {
		return 0, err
	}

	select {
	case <-ctx.Done():
		return 0, ctx.Err()
	case <-time.After(250 * time.Millisecond):
	}

	idle2, total2, err := lireStatCPU(chemin)
	if err != nil {
		return 0, err
	}

	if total2 <= total1 {
		return 0, nil
	}
	dTotal := total2 - total1
	var dIdle uint64
	if idle2 > idle1 {
		dIdle = idle2 - idle1
	}
	if dIdle > dTotal {
		return 0, nil
	}
	return (float64(dTotal-dIdle) / float64(dTotal)) * 100.0, nil
}

func lireRAM(chemin string) (pct, utiliseeGo, totalGo float64, err error) {
	f, err := os.Open(chemin)
	if err != nil {
		return 0, 0, 0, err
	}
	defer f.Close()

	var memTotal, memAvail, memFree, buffers, cached uint64
	var hasAvail bool

	sc := bufio.NewScanner(f)
	for sc.Scan() {
		champs := strings.Fields(sc.Text())
		if len(champs) < 2 {
			continue
		}
		val, convErr := strconv.ParseUint(champs[1], 10, 64)
		if convErr != nil {
			continue
		}
		switch champs[0] {
		case "MemTotal:":
			memTotal = val
		case "MemAvailable:":
			memAvail = val
			hasAvail = true
		case "MemFree:":
			memFree = val
		case "Buffers:":
			buffers = val
		case "Cached:":
			cached = val
		}
	}
	if memTotal == 0 {
		return 0, 0, 0, fmt.Errorf("MemTotal introuvable")
	}
	if !hasAvail {
		memAvail = memFree + buffers + cached
	}
	var utilisee uint64
	if memTotal > memAvail {
		utilisee = memTotal - memAvail
	}

	pct = (float64(utilisee) / float64(memTotal)) * 100.0
	utiliseeGo = float64(utilisee) / (1024.0 * 1024.0)
	totalGo = float64(memTotal) / (1024.0 * 1024.0)
	return pct, utiliseeGo, totalGo, nil
}

func lireUptime(chemin string) (string, error) {
	data, err := os.ReadFile(chemin)
	if err != nil {
		return "", err
	}
	champs := strings.Fields(string(data))
	if len(champs) == 0 {
		return "", fmt.Errorf("fichier uptime vide")
	}
	sec, err := strconv.ParseFloat(champs[0], 64)
	if err != nil {
		return "", err
	}
	return formaterUptime(time.Duration(sec) * time.Second), nil
}

func lireDisque(chemin string) (pct, utiliseGo, totalGo float64, err error) {
	var st syscall.Statfs_t
	if err := syscall.Statfs(chemin, &st); err != nil {
		return 0, 0, 0, err
	}

	bsize := uint64(st.Bsize)
	total := st.Blocks * bsize
	libre := st.Bfree * bsize
	dispo := st.Bavail * bsize

	var utilise uint64
	if total > libre {
		utilise = total - libre
	}
	if utilise+dispo == 0 {
		return 0, 0, 0, fmt.Errorf("volume de taille nulle")
	}

	pct = (float64(utilise) / float64(utilise+dispo)) * 100.0
	utiliseGo = float64(utilise) / (1024.0 * 1024.0 * 1024.0)
	totalGo = float64(total) / (1024.0 * 1024.0 * 1024.0)
	return pct, utiliseGo, totalGo, nil
}
