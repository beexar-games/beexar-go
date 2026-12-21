// A complete Beexar wallet integration in one file.
//
//	BEEXAR_API_SECRET=... go run ./examples/server
//
// Point the four callback URLs in the backoffice at
// http://<host>/wallet/{balance,betwin,rollback,finish} and run the Integration
// Test Game against it: game "integration-test", while the casino is in test
// mode. The first callback for a player opens their account with 1000.00 in
// the currency it carries, so the game can be launched with any player.
//
// For the freespins test, point the freespins finish URL at
// http://<host>/wallet/freespins/finish as well, and start the server with the
// issue you are about to send,
// BEEXAR_FREESPINS_ISSUE=<issue_id>:<player>:<currency> — /freespins/finish
// names only the issue, so it has to be recorded before its result arrives.
package main

import (
	"log"
	"net/http"
	"os"
	"strings"

	beexar "github.com/beexar-games/beexar-go"
	"github.com/beexar-games/beexar-go/examples/inmemory"
)

func main() {
	apiSecret := os.Getenv("BEEXAR_API_SECRET")
	if apiSecret == "" {
		log.Fatal("BEEXAR_API_SECRET is not set — refusing to start without a secret")
	}

	wallet := inmemory.New(inmemory.LedgerState{}, inmemory.WithOpeningBalance(beexar.MustParseMoney("1000.00")))

	if issue := os.Getenv("BEEXAR_FREESPINS_ISSUE"); issue != "" {
		parts := strings.Split(issue, ":")
		if len(parts) != 3 || parts[0] == "" || parts[1] == "" || parts[2] == "" {
			log.Fatal("BEEXAR_FREESPINS_ISSUE must be <issue_id>:<player>:<currency>")
		}
		wallet.RecordFreespinsIssue(parts[0], parts[1], parts[2])
	}

	server, err := beexar.NewWalletServer(wallet, apiSecret,
		beexar.WithWarning(func(m string) { log.Printf("beexar: %s", m) }),
	)
	if err != nil {
		log.Fatal(err)
	}

	addr := ":8080"
	if p := os.Getenv("PORT"); p != "" {
		addr = ":" + p
	}

	log.Printf("beexar wallet listening on %s", addr)
	log.Printf("  POST /balance  /betwin  /rollback  /finish  /freespins/finish")
	// NewHandler matches the route on the path suffix, so it serves every
	// prefix: /wallet/betwin as well as /betwin. ReadHeaderTimeout keeps a
	// slow-header client from holding a connection open.
	srv := &http.Server{Addr: addr, Handler: server.NewHandler(), ReadHeaderTimeout: 10_000_000_000}
	log.Fatal(srv.ListenAndServe())
}
