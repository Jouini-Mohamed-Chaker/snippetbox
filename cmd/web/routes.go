package main

import (
	"net/http"

	"github.com/Jouini-Mohamed-Chaker/snippetbox/internal/chain"
)

func routes(app *application) http.Handler {
	mux := http.NewServeMux()

	fileServer := http.FileServer(neuteredFileSystem{http.Dir("./ui/static/")})
	mux.Handle("/static", http.NotFoundHandler())
	mux.Handle("/static/", http.StripPrefix("/static", fileServer))

	mux.HandleFunc("/", app.home)
	mux.HandleFunc("/snippet/view", app.snippetView)
	mux.HandleFunc("/snippet/create", app.snippetCreate)

	standardMiddleware := chain.New(app.recoverPanic, app.logRequest, secureHeaders)

	return standardMiddleware.Then(mux)
}