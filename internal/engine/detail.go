package engine

import (
	"context"
	"math"
	"sort"
	"time"

	"github.com/boris22100/loupe/internal/storage"
)

type PointGraphique struct {
	DateUnix  int64  `json:"date_unix"`
	Statut    string `json:"statut"`
	LatenceMs int64  `json:"latence_ms"`
}

type IncidentSonde struct {
	DateUnix int64  `json:"date_unix"`
	Statut   string `json:"statut"`
	Detail   string `json:"detail"`
}

type DetailSonde struct {
	ID               string           `json:"id"`
	Nom              string           `json:"nom"`
	Groupe           string           `json:"groupe"`
	Type             string           `json:"type"`
	Statut           string           `json:"statut"`
	Detail           string           `json:"detail"`
	Valeur           string           `json:"valeur"`
	LatenceMs        int64            `json:"latence_ms"`
	PeriodeHeures    int              `json:"periode_heures"`
	TotalReleves     int              `json:"total_releves"`
	RelevesOk        int              `json:"releves_ok"`
	RelevesDegrade   int              `json:"releves_degrade"`
	RelevesErreur    int              `json:"releves_erreur"`
	DisponibilitePct float64          `json:"disponibilite_pct"`
	LatenceMoyMs     float64          `json:"latence_moy_ms"`
	LatenceMinMs     int64            `json:"latence_min_ms"`
	LatenceMaxMs     int64            `json:"latence_max_ms"`
	LatenceP95Ms     int64            `json:"latence_p95_ms"`
	Points           []PointGraphique `json:"points"`
	Incidents        []IncidentSonde  `json:"incidents"`
}

func (m *Moteur) DetailSonde(ctx context.Context, id string, heures int) (DetailSonde, bool, error) {
	if heures < 1 {
		heures = 24
	}
	if heures > 168 {
		heures = 168
	}

	etat := m.Etat()
	var trouve bool
	var res DetailSonde
	for _, g := range etat.Groupes {
		for _, s := range g.Sondes {
			if s.ID == id {
				res = DetailSonde{
					ID:            s.ID,
					Nom:           s.Nom,
					Groupe:        g.Nom,
					Type:          s.Type,
					Statut:        s.Statut,
					Detail:        s.Detail,
					Valeur:        s.Valeur,
					LatenceMs:     s.LatenceMs,
					PeriodeHeures: heures,
					Points:        []PointGraphique{},
					Incidents:     []IncidentSonde{},
				}
				trouve = true
				break
			}
		}
		if trouve {
			break
		}
	}
	if !trouve {
		return DetailSonde{}, false, nil
	}

	depuis := time.Now().Add(-time.Duration(heures) * time.Hour)
	bruts, err := m.store.RelevesDepuis(ctx, id, depuis)
	if err != nil {
		return res, true, err
	}
	if len(bruts) == 0 {
		return res, true, nil
	}

	res.TotalReleves = len(bruts)
	latencesValides := make([]int64, 0, len(bruts))
	latencesToutes := make([]int64, 0, len(bruts))

	var prevStatut string
	incidents := make([]IncidentSonde, 0, 16)

	for i, p := range bruts {
		switch p.Statut {
		case "ok":
			res.RelevesOk++
			latencesValides = append(latencesValides, p.LatenceMs)
		case "degrade":
			res.RelevesDegrade++
			latencesValides = append(latencesValides, p.LatenceMs)
		default:
			res.RelevesErreur++
		}
		latencesToutes = append(latencesToutes, p.LatenceMs)

		if i == 0 {
			if p.Statut != "ok" {
				incidents = append(incidents, IncidentSonde{
					DateUnix: p.DateUnix,
					Statut:   p.Statut,
					Detail:   p.Detail,
				})
			}
		} else if p.Statut != prevStatut {
			incidents = append(incidents, IncidentSonde{
				DateUnix: p.DateUnix,
				Statut:   p.Statut,
				Detail:   p.Detail,
			})
		}
		prevStatut = p.Statut
	}

	res.DisponibilitePct = math.Round((float64(res.RelevesOk+res.RelevesDegrade)/float64(res.TotalReleves))*10000) / 100

	echantillon := latencesValides
	if len(echantillon) == 0 {
		echantillon = latencesToutes
	}
	sort.Slice(echantillon, func(i, j int) bool { return echantillon[i] < echantillon[j] })

	var somme int64
	for _, l := range echantillon {
		somme += l
	}
	res.LatenceMinMs = echantillon[0]
	res.LatenceMaxMs = echantillon[len(echantillon)-1]
	res.LatenceMoyMs = math.Round((float64(somme)/float64(len(echantillon)))*10) / 10
	idx95 := int(math.Ceil(0.95*float64(len(echantillon)))) - 1
	if idx95 < 0 {
		idx95 = 0
	}
	if idx95 >= len(echantillon) {
		idx95 = len(echantillon) - 1
	}
	res.LatenceP95Ms = echantillon[idx95]

	res.Points = reduirePoints(bruts, 180)

	// Garder les 12 transitions les plus récentes (ordre antichronologique)
	if len(incidents) > 12 {
		incidents = incidents[len(incidents)-12:]
	}
	for i, j := 0, len(incidents)-1; i < j; i, j = i+1, j-1 {
		incidents[i], incidents[j] = incidents[j], incidents[i]
	}
	res.Incidents = incidents

	return res, true, nil
}

func graviteStatut(s string) int {
	switch s {
	case "erreur":
		return 2
	case "degrade":
		return 1
	default:
		return 0
	}
}

func reduirePoints(bruts []storage.PointReleve, maxPoints int) []PointGraphique {
	n := len(bruts)
	if n <= maxPoints {
		out := make([]PointGraphique, n)
		for i, p := range bruts {
			out[i] = PointGraphique{
				DateUnix:  p.DateUnix,
				Statut:    p.Statut,
				LatenceMs: p.LatenceMs,
			}
		}
		return out
	}

	out := make([]PointGraphique, 0, maxPoints)
	pas := float64(n) / float64(maxPoints)
	for b := 0; b < maxPoints; b++ {
		debut := int(math.Floor(float64(b) * pas))
		fin := int(math.Floor(float64(b+1) * pas))
		if fin <= debut {
			fin = debut + 1
		}
		if fin > n {
			fin = n
		}

		var somme int64
		var count int64
		pire := "ok"
		for i := debut; i < fin; i++ {
			p := bruts[i]
			if graviteStatut(p.Statut) > graviteStatut(pire) {
				pire = p.Statut
			}
			somme += p.LatenceMs
			count++
		}
		mid := bruts[(debut+fin-1)/2]
		moy := int64(0)
		if count > 0 {
			moy = int64(math.Round(float64(somme) / float64(count)))
		}
		out = append(out, PointGraphique{
			DateUnix:  mid.DateUnix,
			Statut:    pire,
			LatenceMs: moy,
		})
	}
	return out
}
