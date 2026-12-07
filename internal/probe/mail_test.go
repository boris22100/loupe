package probe

import (
	"bufio"
	"context"
	"net"
	"strings"
	"testing"

	"github.com/boris22100/loupe/internal/config"
)

func TestCheckSMTPGreetingOK(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	defer ln.Close()

	go func() {
		c, err := ln.Accept()
		if err != nil {
			return
		}
		defer c.Close()
		_, _ = c.Write([]byte("220 mail.mallach.fr ESMTP Stalwart\r\n"))
		_, _ = bufio.NewReader(c).ReadString('\n')
	}()

	res := Executer(context.Background(), config.Sonde{
		Type:    "smtp",
		Cible:   ln.Addr().String(),
	})
	if res.Statut != "ok" || !strings.Contains(res.Detail, "220") {
		t.Fatalf("SMTP attendu ok, reçu %+v", res)
	}
}

func TestCheckIMAPGreetingOK(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	defer ln.Close()

	go func() {
		c, err := ln.Accept()
		if err != nil {
			return
		}
		defer c.Close()
		_, _ = c.Write([]byte("* OK [CAPABILITY IMAP4rev1 STARTTLS] Stalwart ready\r\n"))
		_, _ = bufio.NewReader(c).ReadString('\n')
	}()

	res := Executer(context.Background(), config.Sonde{
		Type:    "imap",
		Cible:   ln.Addr().String(),
	})
	if res.Statut != "ok" || !strings.Contains(res.Detail, "* OK") {
		t.Fatalf("IMAP attendu ok, reçu %+v", res)
	}
}
