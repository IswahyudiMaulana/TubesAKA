package main

import (
	"log"
	"net/http"
	"os"
)

func main() {
	filename := os.Getenv("DATASET_FILE")
	if filename == "" {
		filename = "amazon data.csv"
		if _, err := os.Stat(filename); err != nil {
			if _, fallbackErr := os.Stat("amazon_delivery.csv"); fallbackErr == nil {
				filename = "amazon_delivery.csv"
			}
		}
	}
	dataset := loadDataset(filename)
	if dataset.Error != "" {
		log.Printf("Dataset gagal dimuat: %s", dataset.Error)
	} else {
		log.Printf("Dataset %s dimuat: %d valid, %d invalid; mapping %s", filename, dataset.ValidCount, dataset.InvalidCount, dataset.Mapping)
	}
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	addr := ":" + port
	log.Printf("Server berjalan di http://localhost%s", addr)
	log.Fatal(http.ListenAndServe(addr, (&API{dataset: dataset}).routes()))
}
