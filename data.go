package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
)

// Package merepresentasikan satu unit paket pengiriman hasil pemetaan dataset Kaggle
// atau paket tambahan yang dibuat pengguna di halaman Data Paket.
type Package struct {
	ID           string  `json:"id"`
	Name         string  `json:"name"`
	Category     string  `json:"category"`
	Weight       int     `json:"weight"`
	Value        int     `json:"value"`
	Status       string  `json:"status"`
	DeliveryTime int     `json:"deliveryTime"`
	AgentRating  float64 `json:"agentRating"`
	Vehicle      string  `json:"vehicle"`
	Area         string  `json:"area"`
	IsCustom     bool    `json:"isCustom"`
}

// ColumnIndexes menyimpan posisi kolom penting dari header CSV Amazon Delivery.
type ColumnIndexes struct {
	OrderID      int
	Rating       int
	Vehicle      int
	Area         int
	DeliveryTime int
	Category     int
}

func detectDelimiter(headerLine string) string {
	var semiCount int
	var commaCount int

	semiCount = strings.Count(headerLine, ";")
	commaCount = strings.Count(headerLine, ",")

	if semiCount > commaCount {
		return ";"
	}
	return ","
}

func findColumnIndexes(headerFields []string) ColumnIndexes {
	var idx ColumnIndexes
	var i int
	var colName string

	idx = ColumnIndexes{
		OrderID:      -1,
		Rating:       -1,
		Vehicle:      -1,
		Area:         -1,
		DeliveryTime: -1,
		Category:     -1,
	}

	for i = 0; i < len(headerFields); i++ {
		colName = strings.TrimSpace(headerFields[i])
		if colName == "Order_ID" {
			idx.OrderID = i
		} else if colName == "Agent_Rating" {
			idx.Rating = i
		} else if colName == "Vehicle" {
			idx.Vehicle = i
		} else if colName == "Area" {
			idx.Area = i
		} else if colName == "Delivery_Time" {
			idx.DeliveryTime = i
		} else if colName == "Category" {
			idx.Category = i
		}
	}

	return idx
}

func openDatasetFile(filename string) (*os.File, string, error) {
	var candidates []string
	var file *os.File
	var err error
	var i int

	candidates = []string{
		filename,
		"dataset/" + filename,
		"dataset/amazon_delivery.csv",
		"amazon_delivery.csv",
		"dataset/amazon data.csv",
		"amazon data.csv",
	}

	for i = 0; i < len(candidates); i++ {
		if candidates[i] == "" {
			continue
		}
		file, err = os.Open(candidates[i])
		if err == nil {
			return file, candidates[i], nil
		}
	}

	return nil, "", err
}

// loadPackages membaca dataset CSV lokal dan memetakannya menjadi slice Package.
// Catatan pemetaan kolom (karena dataset Kaggle tidak memiliki kolom berat & nilai paket):
// - ID Paket      <- Order_ID
// - Kategori      <- Category
// - Berat (kg)    <- Simulasi: round(Delivery_Time / 10), minimal 1 kg
// - Nilai Paket   <- Simulasi: round(Agent_Rating * 10)
func loadPackages(filename string) ([]Package, int, int, string) {
	var file *os.File
	var resolvedPath string
	var err error
	var scanner *bufio.Scanner
	var packages []Package
	var validCount int
	var invalidCount int
	var line string
	var delimiter string
	var fields []string
	var fieldCount int
	var cols ColumnIndexes
	var isHeader bool
	var weightStr string
	var ratingStr string
	var deliveryTime int
	var weightKg int
	var ratingFloat float64
	var valueInt int
	var weightErr error
	var ratingErr error
	var orderID string
	var category string
	var vehicle string
	var area string
	var shortID string
	var pkgName string

	packages = make([]Package, 0)
	validCount = 0
	invalidCount = 0

	file, resolvedPath, err = openDatasetFile(filename)
	if err != nil {
		return packages, 0, 0, ""
	}
	defer file.Close()

	scanner = bufio.NewScanner(file)
	isHeader = true
	delimiter = ","
	cols = ColumnIndexes{
		OrderID:      0,
		Rating:       2,
		Vehicle:      12,
		Area:         13,
		DeliveryTime: 14,
		Category:     15,
	}

	for scanner.Scan() {
		line = strings.TrimSpace(scanner.Text())

		if len(line) == 0 {
			if !isHeader {
				invalidCount = invalidCount + 1
			}
			continue
		}

		if isHeader {
			delimiter = detectDelimiter(line)
			fields = strings.Split(line, delimiter)
			cols = findColumnIndexes(fields)
			if cols.OrderID == -1 {
				cols.OrderID = 0
			}
			if cols.Rating == -1 {
				cols.Rating = 2
			}
			if cols.Vehicle == -1 {
				cols.Vehicle = 12
			}
			if cols.Area == -1 {
				cols.Area = 13
			}
			if cols.DeliveryTime == -1 {
				cols.DeliveryTime = 14
			}
			if cols.Category == -1 {
				cols.Category = 15
			}
			isHeader = false
			continue
		}

		fields = strings.Split(line, delimiter)
		fieldCount = len(fields)

		if fieldCount <= cols.DeliveryTime || fieldCount <= cols.Rating {
			invalidCount = invalidCount + 1
			continue
		}

		weightStr = strings.TrimSpace(fields[cols.DeliveryTime])
		ratingStr = strings.TrimSpace(fields[cols.Rating])

		if weightStr == "" || ratingStr == "" || strings.EqualFold(weightStr, "NaN") || strings.EqualFold(ratingStr, "NaN") {
			invalidCount = invalidCount + 1
			continue
		}

		deliveryTime, weightErr = strconv.Atoi(weightStr)
		ratingFloat, ratingErr = strconv.ParseFloat(ratingStr, 64)

		if weightErr != nil || ratingErr != nil || math.IsNaN(ratingFloat) || math.IsInf(ratingFloat, 0) {
			invalidCount = invalidCount + 1
			continue
		}

		if deliveryTime <= 0 || ratingFloat <= 0 {
			invalidCount = invalidCount + 1
			continue
		}

		orderID = ""
		if cols.OrderID >= 0 && cols.OrderID < fieldCount {
			orderID = strings.TrimSpace(fields[cols.OrderID])
		}
		if orderID == "" {
			orderID = fmt.Sprintf("PKG-%05d", validCount+1)
		}

		category = "General"
		if cols.Category >= 0 && cols.Category < fieldCount {
			cat := strings.TrimSpace(fields[cols.Category])
			if cat != "" && !strings.EqualFold(cat, "NaN") {
				category = cat
			}
		}

		vehicle = "-"
		if cols.Vehicle >= 0 && cols.Vehicle < fieldCount {
			v := strings.TrimSpace(fields[cols.Vehicle])
			if v != "" && !strings.EqualFold(v, "NaN") {
				vehicle = v
			}
		}

		area = "-"
		if cols.Area >= 0 && cols.Area < fieldCount {
			a := strings.TrimSpace(fields[cols.Area])
			if a != "" && !strings.EqualFold(a, "NaN") {
				area = a
			}
		}

		// Simulasi berat paket (kg): Delivery_Time (menit) dibagi 10 agar sesuai skala kapasitas kendaraan (15-100 kg).
		weightKg = int(math.Round(float64(deliveryTime) / 10.0))
		if weightKg < 1 {
			weightKg = 1
		}

		// Simulasi nilai paket: Agent_Rating dikali 10 menjadi bilangan bulat.
		valueInt = int(math.Round(ratingFloat * 10))
		if valueInt < 1 {
			valueInt = 1
		}

		shortID = orderID
		if len(shortID) > 6 {
			shortID = shortID[:6]
		}
		pkgName = fmt.Sprintf("Paket %s #%s", category, shortID)

		packages = append(packages, Package{
			ID:           orderID,
			Name:         pkgName,
			Category:     category,
			Weight:       weightKg,
			Value:        valueInt,
			Status:       "Tersedia",
			DeliveryTime: deliveryTime,
			AgentRating:  ratingFloat,
			Vehicle:      vehicle,
			Area:         area,
			IsCustom:     false,
		})
		validCount = validCount + 1
	}

	return packages, validCount, invalidCount, resolvedPath
}

// loadDataset dipertahankan untuk kompatibilitas penuh dengan mode CLI Go.
func loadDataset(filename string) ([]int, []int, int, int) {
	var packages []Package
	var validCount int
	var invalidCount int
	var weights []int
	var values []int
	var i int

	packages, validCount, invalidCount, _ = loadPackages(filename)
	weights = make([]int, validCount)
	values = make([]int, validCount)

	for i = 0; i < validCount; i++ {
		weights[i] = packages[i].Weight
		values[i] = packages[i].Value
	}

	return weights, values, validCount, invalidCount
}
