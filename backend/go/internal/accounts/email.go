package accounts

import (
	"context"
	"crypto/tls"
	"fmt"
	"net"
	"net/mail"
	"net/smtp"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type DirectorySender struct{ Path string }

func (d DirectorySender) Send(ctx context.Context, id, email, body string) error {
	if err := os.MkdirAll(filepath.Join(d.Path, emailFolder(body)), 0700); err != nil {
		return err
	}
	// Development-only transport, deliberately opt-in. Never log verification codes.
	sent := time.Now().UTC()
	return os.WriteFile(filepath.Join(d.Path, emailFolder(body), id+".eml"), []byte("To: "+email+"\nSubject: "+emailSubject(body)+"\nDate: "+sent.Format(time.RFC1123Z)+"\n\n"+emailWithSentTime(body, sent)), 0600)
}

type SMTPSender struct{ Address, Username, Password, From string }

func (s SMTPSender) Send(ctx context.Context, id, email, body string) error {
	from, err := mail.ParseAddress(s.From)
	if err != nil {
		return err
	}
	host, port, err := net.SplitHostPort(s.Address)
	if err != nil {
		return err
	}
	dialer := &net.Dialer{Timeout: 10 * time.Second}
	var conn net.Conn
	if port == "465" {
		conn, err = (&tls.Dialer{NetDialer: dialer, Config: &tls.Config{ServerName: host, MinVersion: tls.VersionTLS12}}).DialContext(ctx, "tcp", s.Address)
	} else {
		conn, err = dialer.DialContext(ctx, "tcp", s.Address)
	}
	if err != nil {
		return err
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(25 * time.Second))
	c, err := smtp.NewClient(conn, host)
	if err != nil {
		return err
	}
	defer c.Close()
	if port != "465" {
		if ok, _ := c.Extension("STARTTLS"); !ok {
			return fmt.Errorf("SMTP server requires TLS support")
		}
		if err = c.StartTLS(&tls.Config{ServerName: host, MinVersion: tls.VersionTLS12}); err != nil {
			return err
		}
	}
	if s.Username != "" {
		if err = c.Auth(smtp.PlainAuth("", s.Username, s.Password, host)); err != nil {
			return err
		}
	}
	if err = c.Mail(from.Address); err != nil {
		return err
	}
	if err = c.Rcpt(email); err != nil {
		return err
	}
	w, err := c.Data()
	if err != nil {
		return err
	}
	sent := time.Now().UTC()
	_, err = fmt.Fprintf(w, "From: %s\r\nTo: %s\r\nSubject: %s\r\nDate: %s\r\nMessage-ID: <%s@%s>\r\nMIME-Version: 1.0\r\nContent-Type: text/plain; charset=UTF-8\r\n\r\n%s\r\n", from.Address, email, emailSubject(body), sent.Format(time.RFC1123Z), id, strings.Split(from.Address, "@")[1], emailWithSentTime(body, sent))
	if err != nil {
		return err
	}
	if err = w.Close(); err != nil {
		return err
	}
	return c.Quit()
}

func emailSubject(body string) string {
	if strings.HasPrefix(body, "You have been invited to Wolly Back Office") {
		return "Invitation to Wolly Back Office"
	}
	if strings.HasPrefix(body, "Your Wolly Back Office sign-in code") {
		return "Your Wolly Back Office sign-in code"
	}
	return "Your Wolly verification code"
}

// Human-readable UTC timestamps distinguish issuance from a later dispatch/retry.
func emailWithCreationTime(body string, created, expiry time.Time) string {
	return body + "\n\nCreated at: " + created.UTC().Format("2006-01-02 15:04:05 UTC") + "\nExpires at: " + expiry.UTC().Format("2006-01-02 15:04:05 UTC")
}
func emailWithSentTime(body string, sent time.Time) string {
	return body + "\nSent at: " + sent.UTC().Format("2006-01-02 15:04:05 UTC") + "\n"
}
func emailFolder(body string) string {
	switch emailSubject(body) {
	case "Invitation to Wolly Back Office":
		return filepath.Join("staff", "invitations")
	case "Your Wolly Back Office sign-in code":
		return filepath.Join("staff", "otps")
	default:
		return "reader-creator"
	}
}
