package main

import (
	"encoding/csv"
	"fmt"
	"io"
	"math"
	"os"
	"strconv"
	"strings"
)

type Dataset struct {
	Weights      []int  `json:"-"`
	Values       []int  `json:"-"`
	ValidCount   int    `json:"validCount"`
	InvalidCount int    `json:"invalidCount"`
	Preview      []Item `json:"preview"`
	Filename     string `json:"filename"`
	Mapping      string `json:"mapping"`
	Error        string `json:"error,omitempty"`
}

type Item struct {
	No     int `json:"no"`
	Weight int `json:"weight"`
	Value  int `json:"value"`
}

// loadDataset tetap memuat CSV lokal. Dataset dengan Weight/Value digunakan langsung.
// Untuk CSV Amazon Delivery yang tersedia, dipakai Delivery_Time sebagai Weight
// dan Agent_Rating dikonversi menjadi nilai integer (rating x 100) sebagai Value.
func loadDataset(filename string) Dataset {
	f, err := os.Open(filename)
	if err != nil {
		return Dataset{Filename: filename, Error: fmt.Sprintf("Gagal membuka %q: %v", filename, err)}
	}
	defer f.Close()

	r := csv.NewReader(f)
	r.FieldsPerRecord = -1
	header, err := r.Read()
	if err != nil {
		return Dataset{Filename: filename, Error: fmt.Sprintf("Gagal membaca header CSV: %v", err)}
	}
	indices := make(map[string]int, len(header))
	for i, name := range header {
		indices[strings.ToLower(strings.TrimSpace(name))] = i
	}
	weightCol, valueCol := indices["weight"], indices["value"]
	valueRating := false
	mapping := "Weight → bobot, Value → nilai"
	if _, ok := indices["weight"]; !ok {
		weightCol, ok = indices["delivery_time"]
		if !ok {
			return Dataset{Filename: filename, Error: "Kolom Weight tidak ditemukan (atau kolom Delivery_Time untuk dataset Amazon Delivery)."}
		}
		valueCol, ok = indices["agent_rating"]
		if !ok {
			return Dataset{Filename: filename, Error: "Kolom Value tidak ditemukan (atau kolom Agent_Rating untuk dataset Amazon Delivery)."}
		}
		valueRating = true
		mapping = "Delivery_Time → Weight (menit), Agent_Rating × 100 → Value (poin)"
	} else if _, ok := indices["value"]; !ok {
		return Dataset{Filename: filename, Error: "Kolom Value tidak ditemukan."}
	}

	ds := Dataset{Filename: filename, Mapping: mapping}
	for {
		row, readErr := r.Read()
		if readErr == io.EOF {
			break
		}
		if readErr != nil || weightCol >= len(row) || valueCol >= len(row) {
			ds.InvalidCount++
			continue
		}
		weight, e1 := strconv.Atoi(strings.TrimSpace(row[weightCol]))
		value := 0
		var e2 error
		if valueRating {
			rating, e := strconv.ParseFloat(strings.TrimSpace(row[valueCol]), 64)
			e2 = e
			if e == nil && !math.IsNaN(rating) && !math.IsInf(rating, 0) {
				value = int(math.Round(rating * 100))
			}
		} else {
			value, e2 = strconv.Atoi(strings.TrimSpace(row[valueCol]))
		}
		if e1 != nil || e2 != nil || weight <= 0 || value <= 0 {
			ds.InvalidCount++
			continue
		}
		ds.ValidCount++
		ds.Weights = append(ds.Weights, weight)
		ds.Values = append(ds.Values, value)
		if len(ds.Preview) < 10 {
			ds.Preview = append(ds.Preview, Item{No: ds.ValidCount, Weight: weight, Value: value})
		}
	}
	return ds
}
