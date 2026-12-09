package main

import (
	"io"
	"log"
	"net/http"
)

func main() {
	http.HandleFunc("/", startHandler)
	http.HandleFunc("/generator/", generatorHandler)

	log.Println("Starting server at port 8000")
	log.Fatal(http.ListenAndServe(":8000", nil))
}

func startHandler(w http.ResponseWriter, r *http.Request) {
	startPage := "Starting page of the generator"
	io.WriteString(w, startPage)
}

func generatorHandler(w http.ResponseWriter, r *http.Request) {
	generatorPage := "Welcome to generator page"
	io.WriteString(w, generatorPage)
}
