package agent

import "sync"

const TailleTamponDefaut = 60

// TamponRapports conserve en mémoire les derniers rapports en cas de coupure
// réseau, afin de les rejouer avec une signature HMAC fraîche à la reconnexion.
type TamponRapports struct {
	mu    sync.Mutex
	max   int
	items []RapportAgent
}

func NouveauTampon(max int) *TamponRapports {
	if max <= 0 {
		max = TailleTamponDefaut
	}
	return &TamponRapports{max: max, items: make([]RapportAgent, 0, max)}
}

func (t *TamponRapports) Ajouter(r RapportAgent) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if len(t.items) >= t.max {
		copy(t.items, t.items[1:])
		t.items[len(t.items)-1] = r
		return
	}
	t.items = append(t.items, r)
}

func (t *TamponRapports) Len() int {
	t.mu.Lock()
	defer t.mu.Unlock()
	return len(t.items)
}

// ViderAvec tente d'envoyer les rapports en attente du plus ancien au plus récent.
// S'arrête au premier échec et conserve les rapports non envoyés.
func (t *TamponRapports) ViderAvec(envoi func(RapportAgent) error) int {
	t.mu.Lock()
	defer t.mu.Unlock()
	envoyes := 0
	for envoyes < len(t.items) {
		if err := envoi(t.items[envoyes]); err != nil {
			break
		}
		envoyes++
	}
	if envoyes > 0 {
		restants := copy(t.items, t.items[envoyes:])
		t.items = t.items[:restants]
	}
	return envoyes
}
