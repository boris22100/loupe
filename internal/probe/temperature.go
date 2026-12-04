package probe

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/boris22100/loupe/internal/config"
)

func checkTemperature(_ context.Context, s config.Sonde) Resultat {
	debut := time.Now()

	sysDir := strings.TrimSpace(s.CheminSys)
	if sysDir == "" {
		if _, err := os.Stat("/host/sys/class/hwmon"); err == nil {
			sysDir = "/host/sys"
		} else {
			sysDir = "/sys"
		}
	}

	var cpuTemp float64
	var hasCPU bool
	var acpiTemp float64
	var hasACPI bool
	var nvmeTemps []float64

	hwmonDir := filepath.Join(sysDir, "class", "hwmon")
	if entries, err := os.ReadDir(hwmonDir); err == nil {
		for _, entry := range entries {
			dir := filepath.Join(hwmonDir, entry.Name())
			nomBytes, err := os.ReadFile(filepath.Join(dir, "name"))
			if err != nil {
				continue
			}
			nom := strings.ToLower(strings.TrimSpace(string(nomBytes)))

			switch nom {
			case "coretemp", "k10temp", "zenpower", "cpu_thermal", "soc_thermal", "bcm2835_thermal":
				if v, ok := lireTempHwmon(dir, []string{"package", "tctl", "tdie"}); ok {
					if !hasCPU || v > cpuTemp {
						cpuTemp = v
						hasCPU = true
					}
				}
			case "acpitz":
				if v, ok := lireTempHwmon(dir, nil); ok {
					if !hasACPI || v > acpiTemp {
						acpiTemp = v
						hasACPI = true
					}
				}
			case "nvme":
				if v, ok := lireTempHwmon(dir, []string{"composite"}); ok {
					nvmeTemps = append(nvmeTemps, v)
				}
			}
		}
	}

	if !hasCPU {
		if v, ok := lireCPUThermalZone(filepath.Join(sysDir, "class", "thermal")); ok {
			cpuTemp = v
			hasCPU = true
		} else if hasACPI {
			cpuTemp = acpiTemp
			hasCPU = true
		}
	}

	if !hasCPU && len(nvmeTemps) == 0 {
		return Resultat{
			Statut:    "erreur",
			LatenceMs: time.Since(debut).Milliseconds(),
			Detail:    "aucun capteur détecté (vérifier /sys:/host/sys:ro)",
		}
	}

	seuilCPU := s.SeuilCPU
	if seuilCPU <= 0 {
		seuilCPU = 80
	}
	seuilNVMe := s.SeuilNVMe
	if seuilNVMe <= 0 {
		seuilNVMe = 65
	}

	statut := "ok"
	maxTemp := -100.0
	var parties []string

	evaluer := func(temp float64, seuil int) {
		if temp > maxTemp {
			maxTemp = temp
		}
		if temp >= float64(seuil+10) {
			statut = "erreur"
		} else if temp >= float64(seuil) && statut != "erreur" {
			statut = "degrade"
		}
	}

	if hasCPU {
		evaluer(cpuTemp, seuilCPU)
		parties = append(parties, fmt.Sprintf("CPU %.0f °C", cpuTemp))
	}

	for i, t := range nvmeTemps {
		evaluer(t, seuilNVMe)
		if len(nvmeTemps) == 1 {
			parties = append(parties, fmt.Sprintf("NVMe %.0f °C", t))
		} else {
			parties = append(parties, fmt.Sprintf("NVMe %d %.0f °C", i+1, t))
		}
	}

	return Resultat{
		Statut:    statut,
		LatenceMs: time.Since(debut).Milliseconds(),
		Valeur:    fmt.Sprintf("%.0f °C", maxTemp),
		Detail:    strings.Join(parties, " · "),
	}
}

func lireMillidegres(chemin string) (float64, bool) {
	b, err := os.ReadFile(chemin)
	if err != nil {
		return 0, false
	}
	v, err := strconv.ParseFloat(strings.TrimSpace(string(b)), 64)
	if err != nil {
		return 0, false
	}
	c := v / 1000.0
	if c <= -50 || c >= 150 {
		return 0, false
	}
	return c, true
}

func lireTempHwmon(dir string, labelsPrioritaires []string) (float64, bool) {
	fichiers, err := filepath.Glob(filepath.Join(dir, "temp*_input"))
	if err != nil || len(fichiers) == 0 {
		return 0, false
	}
	sort.Strings(fichiers)

	var prioVal float64
	var hasPrio bool
	var fallbackVal float64
	var hasFallback bool

	for _, f := range fichiers {
		val, ok := lireMillidegres(f)
		if !ok {
			continue
		}
		if !hasFallback || val > fallbackVal {
			fallbackVal = val
			hasFallback = true
		}

		if len(labelsPrioritaires) == 0 {
			continue
		}
		labelPath := strings.TrimSuffix(f, "_input") + "_label"
		if lb, err := os.ReadFile(labelPath); err == nil {
			lbl := strings.ToLower(strings.TrimSpace(string(lb)))
			for _, p := range labelsPrioritaires {
				if strings.Contains(lbl, p) {
					if !hasPrio || val > prioVal {
						prioVal = val
						hasPrio = true
					}
					break
				}
			}
		}
	}

	if hasPrio {
		return prioVal, true
	}
	// Pour un NVMe sans étiquette "Composite", privilégier temp1_input (sonde composite par convention)
	if len(labelsPrioritaires) == 1 && labelsPrioritaires[0] == "composite" {
		if v, ok := lireMillidegres(filepath.Join(dir, "temp1_input")); ok {
			return v, true
		}
	}
	return fallbackVal, hasFallback
}

func lireCPUThermalZone(thermalDir string) (float64, bool) {
	zones, err := filepath.Glob(filepath.Join(thermalDir, "thermal_zone*"))
	if err != nil || len(zones) == 0 {
		return 0, false
	}
	sort.Strings(zones)

	var best float64
	var found bool
	for _, z := range zones {
		tb, err := os.ReadFile(filepath.Join(z, "type"))
		if err != nil {
			continue
		}
		t := strings.ToLower(strings.TrimSpace(string(tb)))
		if t == "x86_pkg_temp" || strings.Contains(t, "cpu") || strings.Contains(t, "soc") {
			if v, ok := lireMillidegres(filepath.Join(z, "temp")); ok {
				if !found || v > best {
					best = v
					found = true
				}
			}
		}
	}
	return best, found
}
