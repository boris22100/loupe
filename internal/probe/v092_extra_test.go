package probe

import (
	"bufio"
	"context"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/boris22100/loupe/internal/agent"
	"github.com/boris22100/loupe/internal/config"
)

func TestCheckAgentProcessusOKetKO(t *testing.T) {
	agent.RegistreGlobal.Vider()
	t.Cleanup(agent.RegistreGlobal.Vider)

	agent.RegistreGlobal.EnregistrerA(agent.RapportAgent{
		AgentID:   "srv-mail",
		Hostname:  "mail.mallach.fr",
		CPUPct:    12,
		RAMPct:    34,
		DisquePct: 40,
		UptimeSec: 3600,
		Processus: map[string]bool{"stalwart-mail": true, "nginx": true},
	}, time.Now())

	resOK := Executer(context.Background(), config.Sonde{Type: "agent", AgentID: "srv-mail"})
	if resOK.Statut != "ok" || !strings.Contains(resOK.Detail, "Proc 2/2") {
		t.Fatalf("agent processus OK inattendu: %+v", resOK)
	}

	agent.RegistreGlobal.EnregistrerA(agent.RapportAgent{
		AgentID:   "srv-mail",
		Hostname:  "mail.mallach.fr",
		CPUPct:    12,
		RAMPct:    34,
		DisquePct: 40,
		Processus: map[string]bool{"stalwart-mail": false, "nginx": true},
	}, time.Now())

	resKO := Executer(context.Background(), config.Sonde{Type: "agent", AgentID: "srv-mail"})
	if resKO.Statut != "erreur" || !strings.Contains(resKO.Detail, "KO: stalwart-mail") {
		t.Fatalf("agent processus KO inattendu: %+v", resKO)
	}
}

func TestCheckMailErreursEtStartTLS(t *testing.T) {
	// Cible manquante
	if res := Executer(context.Background(), config.Sonde{Type: "smtp"}); res.Statut != "erreur" {
		t.Fatalf("SMTP sans cible attendu erreur, reçu %+v", res)
	}

	// Bannière SMTP invalide
	lnBad, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	defer lnBad.Close()
	go func() {
		c, err := lnBad.Accept()
		if err != nil {
			return
		}
		defer c.Close()
		_, _ = c.Write([]byte("554 Service unavailable\r\n"))
	}()
	if res := Executer(context.Background(), config.Sonde{Type: "smtp", Cible: lnBad.Addr().String()}); res.Statut != "erreur" || res.Valeur != "SMTP KO" {
		t.Fatalf("bannière 554 attendue SMTP KO, reçu %+v", res)
	}

	// Négociation SMTP STARTTLS refusée
	lnTLS, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	defer lnTLS.Close()
	go func() {
		c, err := lnTLS.Accept()
		if err != nil {
			return
		}
		defer c.Close()
		r := bufio.NewReader(c)
		_, _ = c.Write([]byte("220 test ESMTP\r\n"))
		_, _ = r.ReadString('\n') // EHLO
		_, _ = c.Write([]byte("250-test\r\n250 STARTTLS\r\n"))
		_, _ = r.ReadString('\n') // STARTTLS
		_, _ = c.Write([]byte("454 TLS not available\r\n"))
	}()
	if res := Executer(context.Background(), config.Sonde{Type: "smtp", Cible: lnTLS.Addr().String(), StartTLS: true}); res.Statut != "erreur" || res.Valeur != "STARTTLS KO" {
		t.Fatalf("STARTTLS 454 attendu STARTTLS KO, reçu %+v", res)
	}

	// Négociation IMAP STARTTLS refusée
	lnIMAP, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	defer lnIMAP.Close()
	go func() {
		c, err := lnIMAP.Accept()
		if err != nil {
			return
		}
		defer c.Close()
		r := bufio.NewReader(c)
		_, _ = c.Write([]byte("* OK IMAP ready\r\n"))
		_, _ = r.ReadString('\n') // a001 STARTTLS
		_, _ = c.Write([]byte("a001 NO TLS unavailable\r\n"))
	}()
	if res := Executer(context.Background(), config.Sonde{Type: "imap", Cible: lnIMAP.Addr().String(), StartTLS: true}); res.Statut != "erreur" || res.Valeur != "STARTTLS KO" {
		t.Fatalf("IMAP STARTTLS NO attendu STARTTLS KO, reçu %+v", res)
	}
}
