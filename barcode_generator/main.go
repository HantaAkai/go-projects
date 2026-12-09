package main

import (
	"image/png"
	"io"
	"log"
	"net/http"
	"text/template"

	"github.com/boombuler/barcode"
	"github.com/boombuler/barcode/qr"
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
	stringToEncode := r.FormValue("stringToEncode")

	//Try encoing
	qrCode, err := qr.Encode(stringToEncode, qr.L, qr.Auto)
	if err != nil {
		log.Println(err)
		return
	}

	// Try scaling
	qrCode, err = barcode.Scale(qrCode, 256, 256)
	if err != nil {
		log.Println(err)
		return
	}

	if err := png.Encode(w, qrCode); err != nil {
		log.Println(err)
	}

	generatorPage := "Welcome to generator page"
	io.WriteString(w, generatorPage)
}
