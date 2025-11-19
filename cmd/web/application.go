package main

import (
	"html/template"
	"log"

	"github.com/Jouini-Mohamed-Chaker/snippetbox/internal/models"
)

type application struct {
	errorLog *log.Logger
	infoLog *log.Logger
	snippets *models.SnippetModel
	templateCache map[string]*template.Template
}
