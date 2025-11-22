package main

import (
	"html/template"
	"log"

	"github.com/alexedwards/scs/v2"
	"github.com/Jouini-Mohamed-Chaker/snippetbox/internal/models"
	"github.com/go-playground/form/v4"
)

type application struct {
	errorLog *log.Logger
	infoLog *log.Logger
	snippets *models.SnippetModel
	templateCache map[string]*template.Template
	formDecoder *form.Decoder
	sessionManager *scs.SessionManager
}
