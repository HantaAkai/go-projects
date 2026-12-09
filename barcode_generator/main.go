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
		throwError(err, "Error loading/parsing template")
	}

	//Check if execute successful
	if err := template.Execute(w, startPage); err != nil {
		throwError(err, "Error executing template")
	}
}

func generatorHandler(w http.ResponseWriter, r *http.Request) {
	stringToEncode := r.FormValue("stringToEncode")

	//Try encoing
	qrCode, err := qr.Encode(stringToEncode, qr.L, qr.Auto)
	if err != nil {
		throwError(err, "Error encoding data to Barcode")
	}

	// Try scaling
	qrCode, err = barcode.Scale(qrCode, 256, 256)
	if err != nil {
		throwError(err, "Error scaling barcode")
	}

	if err := png.Encode(w, qrCode); err != nil {
		throwError(err, "Error encoding png")
	}

	generatorPage := "Welcome to generator page"
	io.WriteString(w, generatorPage)
}

func throwError(er error, message ...string) {
	log.Println(message)
	log.Println(er)
}
