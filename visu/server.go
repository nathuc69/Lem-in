package main

import (
	"fmt"
	"net/http"
)

func main() {
	// Sert les fichiers statiques (HTML, JSON, JS, CSS…) depuis le dossier courant
	fs := http.FileServer(http.Dir("."))
	http.Handle("/", fs)

	fmt.Println("now check -> http://localhost:8084/visu/index.html")
	http.ListenAndServe(":8084", nil)
}
