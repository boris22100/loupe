package agent

import (
	"strconv"
	"testing"
	"time"
)

func TestHMACAgentValideAltereEtAntiRejeu(t *testing.T) {
	now := time.Unix(1765000000, 0)
	secret := "secret-noeud-bretagne"
	body := []byte(`{"agent_id":"srv1","cpu_pct":12.5}`)
	tsStr := strconv.FormatInt(now.Unix(), 10)
	sig := SignerRequete(secret, now.Unix(), body)

	if !VerifierSignature(secret, tsStr, sig, body, now) {
		t.Fatal("signature HMAC valide refusée")
	}
	if VerifierSignature(secret, tsStr, sig, []byte(`{"agent_id":"srv1","cpu_pct":99.9}`), now) {
		t.Fatal("payload altéré accepté")
	}
	if VerifierSignature("mauvais-secret", tsStr, sig, body, now) {
		t.Fatal("mauvais secret accepté")
	}
	// Rejeu hors fenêtre (-6 min) et futur (+6 min)
	if VerifierSignature(secret, tsStr, sig, body, now.Add(6*time.Minute)) {
		t.Fatal("requête expirée (rejeu) acceptée")
	}
	if VerifierSignature(secret, tsStr, sig, body, now.Add(-6*time.Minute)) {
		t.Fatal("requête trop dans le futur acceptée")
	}
}
