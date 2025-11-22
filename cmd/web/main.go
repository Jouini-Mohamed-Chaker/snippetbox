package main

import (
	"flag"
	"log"
	"os"
	"time"

	"github.com/Jouini-Mohamed-Chaker/snippetbox/internal/models"
	"github.com/alexedwards/scs/sqlite3store"
	"github.com/alexedwards/scs/v2"
	"github.com/go-playground/form/v4"
	_ "github.com/mattn/go-sqlite3"
)

const (
	TlsCertPath = "./tls/cert.pem"
	TlsKeyPath = "./tls/key.pem"
)

func main() {
	addr := flag.String("addr", ":4000", "HTTP network address")
	dsn := flag.String("dsn", "./snippetbox.db", "SQLite database file path")
	flag.Parse()

	infoLog := log.New(os.Stdout, "INFO\t", log.Ldate|log.Ltime)
	errorLog := log.New(os.Stderr, "ERROR\t", log.Ldate|log.Ltime|log.Lshortfile)

	db, err := openDB(*dsn)
	if err != nil {
		errorLog.Fatal(err)
	}

	defer db.Close()

	templateCache, err := newTemplateCache()
	if err != nil {
		errorLog.Fatal(err)
	}

	formDecoder := form.NewDecoder()

	sessionManager := scs.New()
	sessionManager.Store = sqlite3store.New(db)
	sessionManager.Lifetime = 12 * time.Hour
	sessionManager.Cookie.Secure = true

	app := &application{
		errorLog: errorLog,
		infoLog: infoLog,
		snippets: &models.SnippetModel{DB: db},
		templateCache: templateCache,
		formDecoder: formDecoder,
		sessionManager: sessionManager,
	}

	mux := routes(app)

	srv := customHttpServer(*addr, errorLog, mux)

	infoLog.Printf("Starting server on localhost:%s", *addr)
	err = srv.ListenAndServeTLS(TlsCertPath, TlsKeyPath)
	errorLog.Fatal(err)
}

