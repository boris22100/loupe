package agent

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"strconv"
	"strings"
	"time"
)

const FenetreAntiRejeu = 5 * time.Minute

// SignerRequete calcule HMAC-SHA256(secret, "<tsUnix>.<body>") en hexadécimal.
func SignerRequete(secret string, tsUnix int64, body []byte) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(strconv.FormatInt(tsUnix, 10)))
	mac.Write([]byte("."))
	mac.Write(body)
	return hex.EncodeToString(mac.Sum(nil))
}

// VerifierSignature valide l'horodatage (±5 min) et la signature HMAC en temps constant.
func VerifierSignature(secret, tsHeader, sigHeader string, body []byte, now time.Time) bool {
	if secret == "" {
		return false
	}
	tsStr := strings.TrimSpace(tsHeader)
	sigStr := strings.ToLower(strings.TrimSpace(sigHeader))
	if tsStr == "" || sigStr == "" {
		return false
	}
	ts, err := strconv.ParseInt(tsStr, 10, 64)
	if err != nil {
		return false
	}
	delta := now.Unix() - ts
	if delta < 0 {
		delta = -delta
	}
	if delta > int64(FenetreAntiRejeu.Seconds()) {
		return false
	}
	recue, err := hex.DecodeString(sigStr)
	if err != nil || len(recue) != sha256.Size {
		return false
	}
	attendueHex := SignerRequete(secret, ts, body)
	attendue, _ := hex.DecodeString(attendueHex)
	return hmac.Equal(recue, attendue)
}
