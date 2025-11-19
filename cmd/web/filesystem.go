package main

import (
	"net/http"
	"path/filepath"
)

type neuteredFileSystem struct {
	fs http.FileSystem
}

func (nfs neuteredFileSystem) Open(path string) (http.File, error){
	f, err := nfs.fs.Open(path)
	if err != nil {
		return nil, err
	}

	s, err := f.Stat()
	if err != nil {
		return nil, err
	}

	if s.IsDir(){
		index := filepath.Join(path, "index.html")
		if _, err := nfs.fs.Open(index) ; err != nil {
			_ = f.Close()
			return nil, err
		}
	}

	return f, nil
}