package main

import (
	"log"
	"net/http"
)

func customHttpServer(addr string, logger *log.Logger, handler http.Handler) *http.Server {
	return &http.Server{
		Addr: addr,
		ErrorLog: logger,
		Handler: handler,
	}
}