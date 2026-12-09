package main

import (
	"io"
	"log"
	"net/http"
	"text/template"
)

type page struct {
	Title string
}

func main() {
	http.HandleFunc("/", startHandler)
	http.HandleFunc("/generator/", generatorHandler)

	log.Println("Starting server at port 8000")
	log.Fatal(http.ListenAndServe(":8000", nil))
}

func startHandler(w http.ResponseWriter, r *http.Request) {
	startPage := page{Title: "QR Code generator"}
	template, err := template.ParseFiles("homePage.html")

	//Check if load and parse successful
	if err != nil {
		http.Error(w, "Error loading/parsing template", http.StatusInternalServerError)
		return
	}

	//Check if execute successful
	if err := template.Execute(w, startPage); err != nil {
		http.Error(w, "Error executing template", http.StatusInternalServerError)
		return
	}
}

func generatorHandler(w http.ResponseWriter, r *http.Request) {
	generatorPage := "Welcome to generator page"
	io.WriteString(w, generatorPage)
}
