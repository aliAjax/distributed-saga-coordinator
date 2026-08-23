package main

import (
	"example.com/saga-coordinator/internal/orchestrator"
	"example.com/saga-coordinator/internal/outbox_inbox"
	"example.com/saga-coordinator/internal/participant"
	"example.com/saga-coordinator/internal/repository"
	"example.com/saga-coordinator/internal/transport"
	"log"
	"net/http"
	"os"
)

func main() {
	addr := os.Getenv("SAGA_ADDR")
	if addr == "" {
		addr = ":8090"
	}
	st := repository.New()
	sim := participant.NewSimulator()
	svc := orchestrator.New(st, sim, outbox_inbox.New())
	srv := transport.New(svc, st)
	log.Printf("saga coordinator listening on %s", addr)
	log.Fatal(http.ListenAndServe(addr, srv.Handler()))
}
