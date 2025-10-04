package main

import (
	"fmt"
	"net/http"
)

func main() {
	// Sert les fichiers statiques (HTML, JSON, JS, CSS…) depuis le dossier courant
	fs := http.FileServer(http.Dir("visu"))
	http.Handle("/", fs)

	fmt.Println("now check site => http://localhost:8084/index.html")
	http.ListenAndServe(":8084", nil)
}
