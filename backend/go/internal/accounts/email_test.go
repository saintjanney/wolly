package accounts

import (
	"context"
	"io"
	"net/mail"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestEmailTimestampsAndOutboxFolders(t *testing.T) {
	created := time.Date(2026, 11, 25, 21, 10, 0, 0, time.FixedZone("offset", 3600))
	root := t.TempDir()
	sender := DirectorySender{root}
	for _, tc := range []struct {
		name, body, folder string
		ttl                time.Duration
	}{
		{"reader", "Your Wolly verification code is 123456. It expires in 10 minutes.", "reader-creator", 10 * time.Minute},
		{"staff", "Your Wolly Back Office sign-in code is 234567. It expires in 15 minutes.", "staff/otps", 15 * time.Minute},
		{"invitation", "You have been invited to Wolly Back Office. Set up your account.", "staff/invitations", 48 * time.Hour},
	} {
		t.Run(tc.name, func(t *testing.T) {
			body := emailWithCreationTime(tc.body, created, created.Add(tc.ttl))
			if err := sender.Send(context.Background(), tc.name, "test@example.com", body); err != nil {
				t.Fatal(err)
			}
			file := filepath.Join(root, tc.folder, tc.name+".eml")
			f, err := os.Open(file)
			if err != nil {
				t.Fatal(err)
			}
			defer f.Close()
			message, err := mail.ReadMessage(f)
			if err != nil {
				t.Fatal(err)
			}
			date, err := message.Header.Date()
			if err != nil || time.Since(date) > 5*time.Second {
				t.Fatal("missing or stale mail Date header", err)
			}
			raw, err := io.ReadAll(message.Body)
			if err != nil {
				t.Fatal(err)
			}
			text := string(raw)
			if !strings.Contains(text, "Created at: 2026-11-25 20:10:00 UTC") {
				t.Fatal("creation time is not clearly recorded in UTC")
			}
			if !strings.Contains(text, "Expires at: "+created.Add(tc.ttl).UTC().Format("2006-01-02 15:04:05 UTC")) {
				t.Fatal("missing actual code/link expiry")
			}
			if !strings.Contains(text, "Sent at: "+date.UTC().Format("2006-01-02 15:04:05 UTC")) {
				t.Fatal("dispatch time disagrees with Date header")
			}
			info, err := os.Stat(file)
			if err != nil || info.Mode().Perm() != 0600 {
				t.Fatal("email is not private", err)
			}
			info, err = os.Stat(filepath.Dir(file))
			if err != nil || info.Mode().Perm() != 0700 {
				t.Fatal("email folder is not private", err)
			}
			if _, err = os.Stat(filepath.Join(root, tc.name+".eml")); !os.IsNotExist(err) {
				t.Fatal("email was left in the old flat outbox")
			}
		})
	}
}
