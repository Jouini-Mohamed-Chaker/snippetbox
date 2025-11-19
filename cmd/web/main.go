package main

import (
	"flag"
	"log"
	"os"

	"github.com/Jouini-Mohamed-Chaker/snippetbox/internal/models"
	_ "github.com/go-sql-driver/mysql"
)

/*
Tutorial DB info:
	User: web
	DB: snippetbox
	Password: pass

DB info :
	User : snippetbox
	DB : snippetboxdb
	Password: password123
*/

func main() {
	addr := flag.String("addr", ":4000", "HTTP network address")

	dsn := flag.String("dsn", "snippetbox:password123@/snippetboxdb?parseTime=true", "MySQL data source name")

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

	app := &application{
		errorLog: errorLog,
		infoLog: infoLog,
		snippets: &models.SnippetModel{DB: db},
		templateCache: templateCache,
	}

	mux := routes(app)

	srv := customHttpServer(*addr, errorLog, mux)

	infoLog.Printf("Starting server on port %s", *addr)
	err = srv.ListenAndServe()
	errorLog.Fatal(err)
}

