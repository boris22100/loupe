package probe

import (
	"bufio"
	"context"
	"crypto/tls"
	"fmt"
	"net"
	"strings"
	"time"

	"github.com/boris22100/loupe/internal/config"
)

func checkMail(ctx context.Context, s config.Sonde, proto string) Resultat {
	debut := time.Now()
	cible := strings.TrimSpace(s.Cible)
	if cible == "" {
		return Resultat{Statut: "erreur", Valeur: "Config", Detail: "cible manquante"}
	}

	defaultPort := map[string]string{
		"smtp":  "25",
		"smtps": "465",
		"imap":  "143",
		"imaps": "993",
	}[proto]
	host, port, err := net.SplitHostPort(cible)
	if err != nil {
		host = cible
		port = defaultPort
		cible = net.JoinHostPort(host, port)
	}

	timeout := 5 * time.Second
	tlsImplicite := proto == "smtps" || proto == "imaps" || port == "465" || port == "993"
	fairStartTLS := !tlsImplicite && (s.StartTLS || (proto == "smtp" && port == "587"))
	tlsCfg := &tls.Config{ServerName: host, MinVersion: tls.VersionTLS12}

	var conn net.Conn
	if tlsImplicite {
		d := &tls.Dialer{NetDialer: &net.Dialer{Timeout: timeout}, Config: tlsCfg}
		conn, err = d.DialContext(ctx, "tcp", cible)
	} else {
		d := &net.Dialer{Timeout: timeout}
		conn, err = d.DialContext(ctx, "tcp", cible)
	}
	if err != nil {
		return Resultat{Statut: "erreur", LatenceMs: time.Since(debut).Milliseconds(), Valeur: "Injoignable", Detail: err.Error()}
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(timeout))

	r := bufio.NewReader(conn)
	greeting, err := r.ReadString('\n')
	if err != nil {
		return Resultat{Statut: "erreur", LatenceMs: time.Since(debut).Milliseconds(), Valeur: "Banner KO", Detail: err.Error()}
	}
	greeting = strings.TrimSpace(greeting)

	estSMTP := proto == "smtp" || proto == "smtps"
	if estSMTP {
		if !strings.HasPrefix(greeting, "220") {
			return Resultat{Statut: "erreur", LatenceMs: time.Since(debut).Milliseconds(), Valeur: "SMTP KO", Detail: greeting}
		}
		if fairStartTLS {
			if _, err := fmt.Fprintf(conn, "EHLO loupe.local\r\n"); err != nil {
				return Resultat{Statut: "erreur", LatenceMs: time.Since(debut).Milliseconds(), Valeur: "EHLO KO", Detail: err.Error()}
			}
			for {
				ligne, err := r.ReadString('\n')
				if err != nil {
					return Resultat{Statut: "erreur", LatenceMs: time.Since(debut).Milliseconds(), Valeur: "EHLO KO", Detail: err.Error()}
				}
				if !strings.HasPrefix(ligne, "250") {
					return Resultat{Statut: "erreur", LatenceMs: time.Since(debut).Milliseconds(), Valeur: "EHLO KO", Detail: strings.TrimSpace(ligne)}
				}
				if len(ligne) >= 4 && ligne[3] == ' ' {
					break
				}
			}
			if _, err := fmt.Fprintf(conn, "STARTTLS\r\n"); err != nil {
				return Resultat{Statut: "erreur", LatenceMs: time.Since(debut).Milliseconds(), Valeur: "STARTTLS KO", Detail: err.Error()}
			}
			resp, err := r.ReadString('\n')
			if err != nil || !strings.HasPrefix(resp, "220") {
				return Resultat{Statut: "erreur", LatenceMs: time.Since(debut).Milliseconds(), Valeur: "STARTTLS KO", Detail: strings.TrimSpace(resp)}
			}
			tlsConn := tls.Client(conn, tlsCfg)
			if err := tlsConn.HandshakeContext(ctx); err != nil {
				return Resultat{Statut: "erreur", LatenceMs: time.Since(debut).Milliseconds(), Valeur: "TLS KO", Detail: err.Error()}
			}
			conn = tlsConn
		}
		_, _ = fmt.Fprintf(conn, "QUIT\r\n")
	} else {
		if !strings.HasPrefix(greeting, "* OK") {
			return Resultat{Statut: "erreur", LatenceMs: time.Since(debut).Milliseconds(), Valeur: "IMAP KO", Detail: greeting}
		}
		if fairStartTLS {
			if _, err := fmt.Fprintf(conn, "a001 STARTTLS\r\n"); err != nil {
				return Resultat{Statut: "erreur", LatenceMs: time.Since(debut).Milliseconds(), Valeur: "STARTTLS KO", Detail: err.Error()}
			}
			resp, err := r.ReadString('\n')
			if err != nil || !strings.HasPrefix(resp, "a001 OK") {
				return Resultat{Statut: "erreur", LatenceMs: time.Since(debut).Milliseconds(), Valeur: "STARTTLS KO", Detail: strings.TrimSpace(resp)}
			}
			tlsConn := tls.Client(conn, tlsCfg)
			if err := tlsConn.HandshakeContext(ctx); err != nil {
				return Resultat{Statut: "erreur", LatenceMs: time.Since(debut).Milliseconds(), Valeur: "TLS KO", Detail: err.Error()}
			}
			conn = tlsConn
		}
		_, _ = fmt.Fprintf(conn, "a002 LOGOUT\r\n")
	}

	statut := "ok"
	label := strings.ToUpper(proto)
	detail := greeting
	if tc, ok := conn.(*tls.Conn); ok {
		cs := tc.ConnectionState()
		if len(cs.PeerCertificates) > 0 {
			jours := int(time.Until(cs.PeerCertificates[0].NotAfter).Hours() / 24)
			detail = fmt.Sprintf("%s · TLS valide (%dj)", label, jours)
			if jours < 0 {
				statut = "erreur"
			} else if jours < 15 {
				statut = "degrade"
			}
		}
	}

	lat := time.Since(debut).Milliseconds()
	return Resultat{
		Statut:    statut,
		LatenceMs: lat,
		Valeur:    fmt.Sprintf("%d ms", lat),
		Detail:    detail,
	}
}
