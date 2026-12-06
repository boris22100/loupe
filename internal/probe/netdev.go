package probe

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

type mesureReseau struct {
	rx uint64
	tx uint64
	at time.Time
}

var (
	muReseau   sync.Mutex
	etatReseau = make(map[string]mesureReseau)
)

func estInterfaceVirtuelle(nom string) bool {
	if nom == "lo" {
		return true
	}
	for _, p := range []string{"br-", "docker", "veth", "virbr", "tun", "tap", "wg", "tailscale", "cni", "flannel", "cali", "kube"} {
		if strings.HasPrefix(nom, p) {
			return true
		}
	}
	return false
}

func lireOctetsReseau(procDir string) (rx, tx uint64, err error) {
	data, err := os.ReadFile(filepath.Join(procDir, "1", "net", "dev"))
	if err != nil {
		data, err = os.ReadFile(filepath.Join(procDir, "net", "dev"))
		if err != nil {
			return 0, 0, err
		}
	}
	lignes := strings.Split(string(data), "\n")
	for i, ligne := range lignes {
		if i < 2 {
			continue
		}
		parts := strings.SplitN(ligne, ":", 2)
		if len(parts) != 2 {
			continue
		}
		iface := strings.TrimSpace(parts[0])
		if iface == "" || estInterfaceVirtuelle(iface) {
			continue
		}
		champs := strings.Fields(parts[1])
		if len(champs) < 9 {
			continue
		}
		r, err1 := strconv.ParseUint(champs[0], 10, 64)
		t, err2 := strconv.ParseUint(champs[8], 10, 64)
		if err1 != nil || err2 != nil {
			continue
		}
		rx += r
		tx += t
	}
	return rx, tx, nil
}

func debitReseauHote(cle, procDir string) (rxBps, txBps float64, ok bool) {
	rx, tx, err := lireOctetsReseau(procDir)
	if err != nil {
		return 0, 0, false
	}
	now := time.Now()
	muReseau.Lock()
	prev, exists := etatReseau[cle]
	etatReseau[cle] = mesureReseau{rx: rx, tx: tx, at: now}
	muReseau.Unlock()

	if !exists {
		return 0, 0, false
	}
	dt := now.Sub(prev.at).Seconds()
	if dt <= 0 || rx < prev.rx || tx < prev.tx {
		return 0, 0, false
	}
	return float64(rx-prev.rx) / dt, float64(tx-prev.tx) / dt, true
}

func formaterDebit(bps float64) string {
	if bps < 0 {
		bps = 0
	}
	switch {
	case bps >= 1024*1024:
		return fmt.Sprintf("%.1f Mo/s", bps/(1024*1024))
	case bps >= 1024:
		return fmt.Sprintf("%.0f Ko/s", bps/1024)
	default:
		return fmt.Sprintf("%.0f o/s", bps)
	}
}

func uniteDebit(bps float64) (string, string) {
	if bps < 0 {
		bps = 0
	}
	switch {
	case bps >= 1024*1024:
		return fmt.Sprintf("%.1f", bps/(1024*1024)), "Mo/s"
	case bps >= 1024:
		return fmt.Sprintf("%.0f", bps/1024), "Ko/s"
	default:
		return fmt.Sprintf("%.0f", bps), "o/s"
	}
}

func formaterDebitPaire(rxBps, txBps float64) string {
	rv, ru := uniteDebit(rxBps)
	tv, tu := uniteDebit(txBps)
	if ru == tu {
		return fmt.Sprintf("↓ %s · ↑ %s %s", rv, tv, ru)
	}
	return fmt.Sprintf("↓ %s %s · ↑ %s %s", rv, ru, tv, tu)
}
