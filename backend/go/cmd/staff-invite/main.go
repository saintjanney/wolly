// First staff invitation is an operator action; no unauthenticated HTTP bootstrap exists.
package main

import (
	"context"
	"flag"
	"github.com/saintjanney/wolly/backend/go/internal/accounts"
	"log"
	"time"
)

func main() {
	email := flag.String("email", "", "email for the first staff administrator")
	flag.Parse()
	if *email == "" {
		log.Fatal("provide -email for the first staff administrator")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	service, closeDB, err := accounts.FromEnvironment(ctx)
	if err != nil {
		log.Fatal("staff invitation configuration failed: ", err)
	}
	if service == nil {
		log.Fatal("WOLLY_DATABASE_URL is required")
	}
	defer closeDB()
	if _, err = service.BootstrapStaffInvitation(ctx, *email); err != nil {
		log.Fatal("staff invitation failed: ", err)
	}
	log.Print("First staff invitation queued. A configured API process delivers it through the email outbox.")
}
