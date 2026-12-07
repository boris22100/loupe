package agent

import (
	"encoding/json"
	"strconv"
	"testing"
	"time"
)

func FuzzRapportAgentEtHMAC(f *testing.F) {
	f.Add([]byte(`{"agent_id":"pidns","hostname":"pidns","cpu_pct":12.5,"ram_pct":45.0,"disque_pct":30.0,"processus":{"nginx":true}}`), "1796637600", "deadbeef", "nginx,stalwart-mail")
	f.Add([]byte(`{}`), "", "", "")
	f.Add([]byte(`{"agent_id":123}`), "-99999999999999999999", "zz", ",,,")

	f.Fuzz(func(t *testing.T, body []byte, tsHdr, sigHdr, procRaw string) {
		if len(body) > 32*1024 {
			body = body[:32*1024]
		}
		now := time.Unix(1796637600, 0)
		const secret = "secret-fuzz-loupe"

		_ = VerifierSignature(secret, tsHdr, sigHdr, body, now)

		sigOK := SignerRequete(secret, now.Unix(), body)
		if !VerifierSignature(secret, strconv.FormatInt(now.Unix(), 10), sigOK, body, now) {
			t.Fatalf("signature valide rejetée")
		}

		var rep RapportAgent
		if err := json.Unmarshal(body, &rep); err == nil {
			reg := NouveauRegistre()
			reg.EnregistrerA(rep, now)
			_, _ = reg.Dernier(rep.AgentID)
		}

		_ = parseListeProcessus(procRaw)
	})
}
