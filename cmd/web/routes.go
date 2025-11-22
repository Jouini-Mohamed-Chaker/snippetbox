package main

import (
	"net/http"

	"github.com/Jouini-Mohamed-Chaker/snippetbox/internal/chain"
	"github.com/julienschmidt/httprouter"
)

const (
	GET = http.MethodGet
	POST = http.MethodPost
)

func routes(app *application) http.Handler {
	router := httprouter.New()

	router.NotFound = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		app.notFound(w)
	})

	router.MethodNotAllowed = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		app.notAllowed(w)
	})

	fileServer := http.FileServer(neuteredFileSystem{http.Dir("./ui/static/")})
	router.Handler(GET, "/static/*filepath", http.StripPrefix("/static", fileServer))

	dynamicMiddleware := chain.New(app.sessionManager.LoadAndSave)

	router.Handler(GET, "/", dynamicMiddleware.ThenFunc(app.home))
	router.Handler(GET, "/snippet/view/:id", dynamicMiddleware.ThenFunc(app.snippetView))
	router.Handler(GET, "/snippet/create", dynamicMiddleware.ThenFunc(app.snippetCreate))
	router.Handler(POST, "/snippet/create", dynamicMiddleware.ThenFunc(app.snippetCreatePost))

	standardMiddleware := chain.New(app.recoverPanic, app.logRequest, secureHeaders)

	return standardMiddleware.Then(router)
}
