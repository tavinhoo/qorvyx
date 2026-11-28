package main

import (
	"flag"
	"log"
	"net/http"
	"time"

	"github.com/tavinhoo/qorvyx/internal/control"
	"github.com/tavinhoo/qorvyx/internal/transport/httpapi"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:8080", "HTTP listen address")
	limit := flag.Int("limit", 4, "fixed concurrency limit")
	flag.Parse()

	if *limit < 1 {
		log.Fatal("-limit must be a positive integer")
	}

	baseline := control.FixedBaseline{Limit: *limit}
	server := &http.Server{
		Addr:              *addr,
		Handler:           httpapi.NewHandler(baseline),
		ReadHeaderTimeout: 2 * time.Second,
		ReadTimeout:       5 * time.Second,
		WriteTimeout:      5 * time.Second,
		IdleTimeout:       30 * time.Second,
	}

	log.Printf("starting Qorvyx HTTP server on %s with fixed limit %d", server.Addr, *limit)
	log.Fatal(server.ListenAndServe())
}
