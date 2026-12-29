// Copyright © by Jeff Foley 2017-2026. All rights reserved.
// Use of this source code is governed by Apache 2 LICENSE that can be found in the LICENSE file.
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"time"

	"github.com/gorilla/mux"
	"github.com/owasp-amass/libpostal-rest-api/internal/libpostal"
	"github.com/owasp-amass/libpostal-rest-api/internal/request"
)

func main() {
	host := os.Getenv("POSTAL_SERVER_HOST")
	if host == "" {
		host = "0.0.0.0"
	}
	port := os.Getenv("POSTAL_SERVER_PORT")
	if port == "" {
		port = "4001"
	}

	router := mux.NewRouter()
	router.HandleFunc("/health", HealthHandler).Methods("GET")
	router.HandleFunc("/parse", ParserHandler).Methods("POST")

	listenSpec := fmt.Sprintf("%s:%s", host, port)
	// every read and write has an end, so that a client that sends slowly,
	// or never reads, does not hold a connection for good
	s := &http.Server{
		Addr:              listenSpec,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       time.Minute,
		MaxHeaderBytes:    16 << 10,
	}
	go func() { _ = s.ListenAndServe() }()

	stop := make(chan os.Signal, 1)
	// reacting to Interrupt signals to gracefully terminate the process
	signal.Notify(stop, os.Interrupt)

	<-stop
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	_ = s.Shutdown(ctx)
	os.Exit(0)
}

func HealthHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("OK"))
}

func ParserHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	// the request is held to its bounds before the parser, which is C,
	// is given any of it (internal/request)
	req, status, err := request.Read(w, r)
	if err != nil {
		http.Error(w, err.Error(), status)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	var parsed []libpostal.ParsedComponent
	if req.Language != "" || req.Country != "" {
		opts := libpostal.ParserOptions{
			Language: req.Language,
			Country:  req.Country,
		}

		parsed, err = libpostal.ParseAddressOptions(ctx, req.Address, opts)
	} else {
		parsed, err = libpostal.ParseAddress(ctx, req.Address)
	}
	if err != nil {
		http.Error(w, fmt.Sprintf("Parse failed: %v", err), http.StatusBadRequest)
		return
	}

	parsedJSON, err := json.Marshal(parsed)
	if err != nil {
		http.Error(w, "Failed to encode the response", http.StatusBadRequest)
		return
	}

	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(parsedJSON)
}
