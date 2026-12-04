package config

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

type StatutMaintenance struct {
	Active      bool   `json:"active"`
	Automatique bool   `json:"automatique"`
	Motif       string `json:"motif"`
	FinUnix     int64  `json:"fin_unix"`
}

func parseHeureMinute(hhmm string) (int, error) {
	parts := strings.Split(strings.TrimSpace(hhmm), ":")
	if len(parts) != 2 {
		return 0, fmt.Errorf("format attendu HH:MM")
	}
	h, err := strconv.Atoi(parts[0])
	if err != nil || h < 0 || h > 23 {
		return 0, fmt.Errorf("heure hors plage (00-23)")
	}
	m, err := strconv.Atoi(parts[1])
	if err != nil || m < 0 || m > 59 {
		return 0, fmt.Errorf("minutes hors plage (00-59)")
	}
	return h*60 + m, nil
}

func jourCorrespond(jours []string, wd time.Weekday) bool {
	if len(jours) == 0 {
		return true
	}
	var codes []string
	switch wd {
	case time.Monday:
		codes = []string{"lun", "lundi", "mon", "1"}
	case time.Tuesday:
		codes = []string{"mar", "mardi", "tue", "2"}
	case time.Wednesday:
		codes = []string{"mer", "mercredi", "wed", "3"}
	case time.Thursday:
		codes = []string{"jeu", "jeudi", "thu", "4"}
	case time.Friday:
		codes = []string{"ven", "vendredi", "fri", "5"}
	case time.Saturday:
		codes = []string{"sam", "samedi", "sat", "6"}
	case time.Sunday:
		codes = []string{"dim", "dimanche", "sun", "0", "7"}
	}
	for _, j := range jours {
		clean := strings.ToLower(strings.TrimSpace(j))
		for _, c := range codes {
			if clean == c {
				return true
			}
		}
	}
	return false
}

func groupeCorrespond(groupes []string, nomGroupe string) bool {
	if len(groupes) == 0 {
		return true
	}
	if strings.TrimSpace(nomGroupe) == "" {
		return false
	}
	cible := strings.ToLower(strings.TrimSpace(nomGroupe))
	for _, g := range groupes {
		if strings.ToLower(strings.TrimSpace(g)) == cible {
			return true
		}
	}
	return false
}

func (m Maintenance) Evaluer(now time.Time, fuseau, nomGroupe string) StatutMaintenance {
	if m.Active {
		if m.FinUnix == 0 || now.Unix() < m.FinUnix {
			motif := strings.TrimSpace(m.Motif)
			if motif == "" {
				motif = "Maintenance manuelle en cours"
			}
			return StatutMaintenance{
				Active:      true,
				Automatique: false,
				Motif:       motif,
				FinUnix:     m.FinUnix,
			}
		}
	}

	loc := time.Local
	if strings.TrimSpace(fuseau) != "" {
		if l, err := time.LoadLocation(fuseau); err == nil {
			loc = l
		}
	}
	local := now.In(loc)
	curMin := local.Hour()*60 + local.Minute()

	for _, f := range m.Fenetres {
		if !f.Actif {
			continue
		}
		if !groupeCorrespond(f.Groupes, nomGroupe) {
			continue
		}
		debutMin, err1 := parseHeureMinute(f.Debut)
		finMin, err2 := parseHeureMinute(f.Fin)
		if err1 != nil || err2 != nil || debutMin == finMin {
			continue
		}

		actif := false
		var finTime time.Time
		if debutMin < finMin {
			if jourCorrespond(f.Jours, local.Weekday()) && curMin >= debutMin && curMin < finMin {
				actif = true
				finTime = time.Date(local.Year(), local.Month(), local.Day(), finMin/60, finMin%60, 0, 0, loc)
			}
		} else {
			// Fenêtre à cheval sur minuit (ex: 23:30 -> 01:30)
			if curMin >= debutMin && jourCorrespond(f.Jours, local.Weekday()) {
				actif = true
				demain := local.AddDate(0, 0, 1)
				finTime = time.Date(demain.Year(), demain.Month(), demain.Day(), finMin/60, finMin%60, 0, 0, loc)
			} else if curMin < finMin {
				hier := local.AddDate(0, 0, -1)
				if jourCorrespond(f.Jours, hier.Weekday()) {
					actif = true
					finTime = time.Date(local.Year(), local.Month(), local.Day(), finMin/60, finMin%60, 0, 0, loc)
				}
			}
		}

		if actif {
			motif := strings.TrimSpace(f.Nom)
			if motif == "" {
				motif = fmt.Sprintf("Fenêtre planifiée (%s – %s)", f.Debut, f.Fin)
			}
			return StatutMaintenance{
				Active:      true,
				Automatique: true,
				Motif:       motif,
				FinUnix:     finTime.Unix(),
			}
		}
	}

	return StatutMaintenance{}
}
