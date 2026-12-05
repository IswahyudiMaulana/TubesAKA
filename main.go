package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

type DatasetSummary struct {
	Ok                bool     `json:"ok"`
	Message           string   `json:"message"`
	DatasetSource     string   `json:"datasetSource"`
	TotalPackages     int      `json:"totalPackages"`
	ValidCount        int      `json:"validCount"`
	InvalidCount      int      `json:"invalidCount"`
	Categories        []string `json:"categories"`
	ActiveVehicle     string   `json:"activeVehicle"`
	ActiveCapacity    int      `json:"activeCapacity"`
	LastSelectedCount int      `json:"lastSelectedCount"`
	LastTotalWeight   int      `json:"lastTotalWeight"`
	LastMaxValue      int      `json:"lastMaxValue"`
	HasOptimized      bool     `json:"hasOptimized"`
}

type PackagesResponse struct {
	Ok            bool      `json:"ok"`
	TotalPackages int       `json:"totalPackages"`
	FilteredCount int       `json:"filteredCount"`
	Page          int       `json:"page"`
	Limit         int       `json:"limit"`
	TotalPages    int       `json:"totalPages"`
	Categories    []string  `json:"categories"`
	Items         []Package `json:"items"`
}

type PackagePayload struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Category string `json:"category"`
	Weight   int    `json:"weight"`
	Value    int    `json:"value"`
	Status   string `json:"status"`
}

type OptimizeRequest struct {
	Vehicle   string `json:"vehicle"`
	Capacity  int    `json:"capacity"`
	N         int    `json:"n"`
	Algorithm string `json:"algorithm"`
}

type OptimizeResponse struct {
	Ok                 bool      `json:"ok"`
	Message            string    `json:"message"`
	Vehicle            string    `json:"vehicle"`
	Capacity           int       `json:"capacity"`
	ProcessedCount     int       `json:"processedCount"`
	Algorithm          string    `json:"algorithm"`
	MaxValue           int       `json:"maxValue"`
	TotalWeight        int       `json:"totalWeight"`
	RemainingCapacity  int       `json:"remainingCapacity"`
	SelectedCount      int       `json:"selectedCount"`
	Duration           string    `json:"duration"`
	DurationMs         float64   `json:"durationMs"`
	SelectedPackages   []Package `json:"selectedPackages"`
	UnselectedPackages []Package `json:"unselectedPackages"`
}

type CompareResponse struct {
	Ok                  bool    `json:"ok"`
	Message             string  `json:"message"`
	Mode                string  `json:"mode"`
	N                   int     `json:"n"`
	Capacity            int     `json:"capacity"`
	IterativeResult     int     `json:"iterativeResult"`
	RecursiveResult     int     `json:"recursiveResult"`
	IterativeDuration   string  `json:"iterativeDuration"`
	RecursiveDuration   string  `json:"recursiveDuration"`
	IterativeDurationMs float64 `json:"iterativeDurationMs"`
	RecursiveDurationMs float64 `json:"recursiveDurationMs"`
	SameResult          bool    `json:"sameResult"`
	Faster              string  `json:"faster"`
}

type BenchmarkRow struct {
	N                   int     `json:"n"`
	Capacity            int     `json:"capacity"`
	IterativeResult     int     `json:"iterativeResult"`
	RecursiveResult     int     `json:"recursiveResult"`
	IterativeDuration   string  `json:"iterativeDuration"`
	RecursiveDuration   string  `json:"recursiveDuration"`
	IterativeDurationMs float64 `json:"iterativeDurationMs"`
	RecursiveDurationMs float64 `json:"recursiveDurationMs"`
	SameResult          bool    `json:"sameResult"`
	Faster              string  `json:"faster"`
}

type BenchmarkResponse struct {
	Ok       bool           `json:"ok"`
	Message  string         `json:"message"`
	Capacity int            `json:"capacity"`
	Rows     []BenchmarkRow `json:"rows"`
}

type AppStore struct {
	mu                sync.RWMutex
	filename          string
	datasetSource     string
	packages          []Package
	validCount        int
	invalidCount      int
	activeVehicle     string
	activeCapacity    int
	lastSelectedCount int
	lastTotalWeight   int
	lastMaxValue      int
	hasOptimized      bool
	customSeq         int
}

func maxInt(a int, b int) int {
	if a > b {
		return a
	}
	return b
}

// knapsackIterative menjalankan 0/1 Knapsack menggunakan pendekatan Dynamic Programming O(n * W).
func knapsackIterative(weights []int, values []int, capacity int) int {
	var n int
	var i int
	var w int
	var dp [][]int

	n = len(weights)
	dp = make([][]int, n+1)

	for i = 0; i <= n; i++ {
		dp[i] = make([]int, capacity+1)
	}

	for i = 1; i <= n; i++ {
		for w = 0; w <= capacity; w++ {
			if weights[i-1] <= w {
				dp[i][w] = maxInt(
					dp[i-1][w],
					values[i-1]+dp[i-1][w-weights[i-1]],
				)
			} else {
				dp[i][w] = dp[i-1][w]
			}
		}
	}

	return dp[n][capacity]
}

// knapsackRecursive menjalankan 0/1 Knapsack rekursif dasar tanpa memoization O(2^n).
func knapsackRecursive(weights []int, values []int, n int, capacity int) int {
	var include int
	var exclude int

	if n == 0 || capacity == 0 {
		return 0
	}

	if weights[n-1] > capacity {
		return knapsackRecursive(weights, values, n-1, capacity)
	} else {
		include = values[n-1] + knapsackRecursive(weights, values, n-1, capacity-weights[n-1])
		exclude = knapsackRecursive(weights, values, n-1, capacity)
		return maxInt(include, exclude)
	}
}

// knapsackBacktrack merekonstruksi daftar paket yang terpilih setelah perhitungan nilai maksimum.
func knapsackBacktrack(weights []int, values []int, capacity int) (int, []bool) {
	var n int
	var i int
	var w int
	var dp [][]int
	var selected []bool

	n = len(weights)
	dp = make([][]int, n+1)
	for i = 0; i <= n; i++ {
		dp[i] = make([]int, capacity+1)
	}

	for i = 1; i <= n; i++ {
		for w = 0; w <= capacity; w++ {
			if weights[i-1] <= w {
				dp[i][w] = maxInt(
					dp[i-1][w],
					values[i-1]+dp[i-1][w-weights[i-1]],
				)
			} else {
				dp[i][w] = dp[i-1][w]
			}
		}
	}

	selected = make([]bool, n)
	w = capacity
	for i = n; i > 0; i-- {
		if dp[i][w] != dp[i-1][w] {
			selected[i-1] = true
			w = w - weights[i-1]
		}
	}

	return dp[n][capacity], selected
}

func showDataset(weights []int, values []int, validCount int, invalidCount int) {
	var i int
	var sampleCount int

	fmt.Println("\n========== INFORMASI DATASET ==========")
	fmt.Println("Jumlah data valid   :", validCount)
	fmt.Println("Jumlah data invalid :", invalidCount)

	fmt.Println("\nContoh Data:")
	fmt.Printf("%-10s %-15s %-15s\n", "No", "Weight", "Value")

	sampleCount = validCount
	if sampleCount > 5 {
		sampleCount = 5
	}

	for i = 0; i < sampleCount; i++ {
		fmt.Printf("%-10d %-15d %-15d\n", i+1, weights[i], values[i])
	}

	fmt.Println("=======================================")
}

func runIterative(weights []int, values []int, validCount int) {
	var n int
	var capacity int
	var result int
	var start time.Time
	var duration time.Duration

	if validCount == 0 {
		fmt.Println("Dataset belum tersedia.")
		return
	}

	fmt.Print("\nMasukkan jumlah data yang ingin diuji: ")
	fmt.Scan(&n)
	if n <= 0 || n > validCount {
		fmt.Println("Jumlah data tidak valid.")
		return
	}

	fmt.Print("Masukkan kapasitas Knapsack: ")
	fmt.Scan(&capacity)
	if capacity <= 0 {
		fmt.Println("Kapasitas harus lebih dari 0.")
		return
	}

	start = time.Now()
	result = knapsackIterative(weights[:n], values[:n], capacity)
	duration = time.Since(start)

	fmt.Println("\n========== HASIL ITERATIF ==========")
	fmt.Println("Jumlah Data     :", n)
	fmt.Println("Kapasitas       :", capacity)
	fmt.Println("Nilai Maksimum  :", result)
	fmt.Println("Waktu Eksekusi  :", duration)
	fmt.Println("====================================")
}

func runRecursive(weights []int, values []int, validCount int) {
	var n int
	var capacity int
	var result int
	var start time.Time
	var duration time.Duration

	if validCount == 0 {
		fmt.Println("Dataset belum tersedia.")
		return
	}

	fmt.Print("\nMasukkan jumlah data yang ingin diuji: ")
	fmt.Scan(&n)
	if n <= 0 || n > validCount {
		fmt.Println("Jumlah data tidak valid.")
		return
	}

	fmt.Print("Masukkan kapasitas Knapsack: ")
	fmt.Scan(&capacity)
	if capacity <= 0 {
		fmt.Println("Kapasitas harus lebih dari 0.")
		return
	}

	start = time.Now()
	result = knapsackRecursive(weights, values, n, capacity)
	duration = time.Since(start)

	fmt.Println("\n========== HASIL REKURSIF ==========")
	fmt.Println("Jumlah Data     :", n)
	fmt.Println("Kapasitas       :", capacity)
	fmt.Println("Nilai Maksimum  :", result)
	fmt.Println("Waktu Eksekusi  :", duration)
	fmt.Println("====================================")
}

func compareAlgorithms(weights []int, values []int, validCount int) {
	var n int
	var capacity int
	var iterativeResult int
	var recursiveResult int
	var iterativeTime time.Duration
	var recursiveTime time.Duration
	var start time.Time

	if validCount == 0 {
		fmt.Println("Dataset belum tersedia.")
		return
	}

	fmt.Print("\nMasukkan jumlah data yang ingin diuji (n): ")
	fmt.Scan(&n)
	if n <= 0 || n > validCount {
		fmt.Println("Jumlah data tidak valid.")
		return
	}

	fmt.Print("Masukkan kapasitas Knapsack (W): ")
	fmt.Scan(&capacity)
	if capacity <= 0 {
		fmt.Println("Kapasitas harus lebih dari 0.")
		return
	}

	start = time.Now()
	iterativeResult = knapsackIterative(weights[:n], values[:n], capacity)
	iterativeTime = time.Since(start)

	start = time.Now()
	recursiveResult = knapsackRecursive(weights, values, n, capacity)
	recursiveTime = time.Since(start)

	fmt.Println("\n========== PERBANDINGAN ALGORITMA ==========")
	fmt.Println("\nJumlah Data :", n)
	fmt.Println("Kapasitas   :", capacity)
	fmt.Println("\nHasil Algoritma:")
	fmt.Println("Iteratif :", iterativeResult)
	fmt.Println("Rekursif :", recursiveResult)
	fmt.Println("\nWaktu Eksekusi:")
	fmt.Println("Iteratif :", iterativeTime)
	fmt.Println("Rekursif :", recursiveTime)

	if iterativeResult == recursiveResult {
		fmt.Println("\nHasil kedua algoritma sama.")
	} else {
		fmt.Println("\nHasil kedua algoritma berbeda.")
	}

	if iterativeTime < recursiveTime {
		fmt.Println("Iteratif lebih cepat pada pengujian ini.")
	} else if recursiveTime < iterativeTime {
		fmt.Println("Rekursif lebih cepat pada pengujian ini.")
	} else {
		fmt.Println("Waktu eksekusi kedua algoritma sama.")
	}
	fmt.Println("============================================")
}

func showSummary(weights []int, values []int, validCount int, invalidCount int) {
	var n int
	var capacity int
	var iterativeResult int
	var recursiveResult int
	var start time.Time
	var iterativeTime time.Duration
	var recursiveTime time.Duration

	fmt.Println("\n========== RINGKASAN DAN ANALISIS ==========")
	fmt.Println("Jumlah data valid   :", validCount)
	fmt.Println("Jumlah data invalid :", invalidCount)

	if validCount == 0 {
		fmt.Println("Dataset belum tersedia.")
		fmt.Println("============================================")
		return
	}

	fmt.Print("\nMasukkan jumlah data yang ingin dianalisis: ")
	fmt.Scan(&n)
	if n <= 0 || n > validCount {
		fmt.Println("Jumlah data tidak valid.")
		fmt.Println("============================================")
		return
	}

	fmt.Print("Masukkan kapasitas Knapsack: ")
	fmt.Scan(&capacity)
	if capacity <= 0 {
		fmt.Println("Kapasitas harus lebih dari 0.")
		fmt.Println("============================================")
		return
	}

	start = time.Now()
	iterativeResult = knapsackIterative(weights[:n], values[:n], capacity)
	iterativeTime = time.Since(start)

	start = time.Now()
	recursiveResult = knapsackRecursive(weights, values, n, capacity)
	recursiveTime = time.Since(start)

	fmt.Println("\nJumlah Data :", n)
	fmt.Println("Kapasitas   :", capacity)
	fmt.Println("\nHasil Iteratif :", iterativeResult)
	fmt.Println("Hasil Rekursif :", recursiveResult)
	fmt.Println("\nWaktu Iteratif :", iterativeTime)
	fmt.Println("Waktu Rekursif :", recursiveTime)

	if iterativeResult == recursiveResult {
		fmt.Println("\nKedua algoritma menghasilkan nilai maksimum yang sama.")
	} else {
		fmt.Println("\nHasil kedua algoritma berbeda. Perlu pemeriksaan.")
	}

	fmt.Println("\nKompleksitas Waktu:")
	fmt.Println("Iteratif : O(nW)")
	fmt.Println("Rekursif : O(2^n)")
	fmt.Println("\nKompleksitas Ruang:")
	fmt.Println("Iteratif : O(nW)")
	fmt.Println("Rekursif : O(n)")
	fmt.Println("============================================")
}

func runCLI(weights []int, values []int, validCount int, invalidCount int, filename string) {
	var choice int

	fmt.Println("========================================")
	fmt.Println("       PROGRAM 0/1 KNAPSACK AMAZON")
	fmt.Println("========================================")

	if validCount > 0 {
		fmt.Println("Dataset berhasil dimuat.")
	} else {
		fmt.Println("Dataset belum berhasil dimuat.")
		fmt.Println("Periksa lokasi dan format file CSV.")
	}

	choice = -1

	for choice != 0 {
		fmt.Println("\n=============== MENU UTAMA ===============")
		fmt.Println("[1] Memuat Dataset")
		fmt.Println("[2] Knapsack Iteratif")
		fmt.Println("[3] Knapsack Rekursif")
		fmt.Println("[4] Perbandingan Algoritma")
		fmt.Println("[5] Ringkasan dan Analisis")
		fmt.Println("[0] Keluar")
		fmt.Println("==========================================")

		fmt.Print("Pilih Menu: ")
		fmt.Scan(&choice)

		if choice == 1 {
			weights, values, validCount, invalidCount = loadDataset(filename)
			if validCount > 0 {
				fmt.Println("\nDataset berhasil dimuat.")
				showDataset(weights, values, validCount, invalidCount)
			} else {
				fmt.Println("Gagal membaca dataset. Periksa file CSV.")
			}
		} else if choice == 2 {
			runIterative(weights, values, validCount)
		} else if choice == 3 {
			runRecursive(weights, values, validCount)
		} else if choice == 4 {
			compareAlgorithms(weights, values, validCount)
		} else if choice == 5 {
			showSummary(weights, values, validCount, invalidCount)
		} else if choice == 0 {
			fmt.Println("Program selesai.")
		} else {
			fmt.Println("Pilihan tidak valid.")
		}
	}
}

func setCORSHeaders(w http.ResponseWriter) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
}

func writeJSON(w http.ResponseWriter, statusCode int, payload any) {
	setCORSHeaders(w)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(payload)
}

func collectCategories(packages []Package) []string {
	var catMap map[string]bool
	var cats []string
	var i int

	catMap = make(map[string]bool)
	for i = 0; i < len(packages); i++ {
		if packages[i].Category != "" {
			catMap[packages[i].Category] = true
		}
	}

	cats = make([]string, 0, len(catMap))
	for k := range catMap {
		cats = append(cats, k)
	}
	sort.Strings(cats)
	return cats
}

func extractWeightsValues(packages []Package, n int) ([]int, []int) {
	var weights []int
	var values []int
	var i int

	weights = make([]int, n)
	values = make([]int, n)
	for i = 0; i < n; i++ {
		weights[i] = packages[i].Weight
		values[i] = packages[i].Value
	}
	return weights, values
}

func startWebServer(store *AppStore) {
	var mux *http.ServeMux
	var err error

	mux = http.NewServeMux()

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" || r.URL.Path == "/index.html" {
			http.ServeFile(w, r, "index.html")
			return
		}
		if r.URL.Path == "/style.css" {
			http.ServeFile(w, r, "style.css")
			return
		}
		if r.URL.Path == "/script.js" {
			http.ServeFile(w, r, "script.js")
			return
		}
		http.NotFound(w, r)
	})

	mux.HandleFunc("/api/dataset", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodOptions {
			setCORSHeaders(w)
			w.WriteHeader(http.StatusNoContent)
			return
		}

		reloadParam := r.URL.Query().Get("reload")
		if reloadParam == "1" {
			packages, validCount, invalidCount, resolvedPath := loadPackages(store.filename)
			store.mu.Lock()
			store.packages = packages
			store.validCount = validCount
			store.invalidCount = invalidCount
			store.datasetSource = resolvedPath
			store.lastSelectedCount = 0
			store.lastTotalWeight = 0
			store.lastMaxValue = 0
			store.hasOptimized = false
			store.mu.Unlock()
		}

		store.mu.RLock()
		defer store.mu.RUnlock()

		cats := collectCategories(store.packages)
		ok := len(store.packages) > 0
		msg := "Dataset berhasil dimuat dari file CSV lokal."
		if !ok {
			msg = "Dataset gagal dimuat atau kosong. Periksa file CSV."
		}

		writeJSON(w, http.StatusOK, DatasetSummary{
			Ok:                ok,
			Message:           msg,
			DatasetSource:     store.datasetSource,
			TotalPackages:     len(store.packages),
			ValidCount:        store.validCount,
			InvalidCount:      store.invalidCount,
			Categories:        cats,
			ActiveVehicle:     store.activeVehicle,
			ActiveCapacity:    store.activeCapacity,
			LastSelectedCount: store.lastSelectedCount,
			LastTotalWeight:   store.lastTotalWeight,
			LastMaxValue:      store.lastMaxValue,
			HasOptimized:      store.hasOptimized,
		})
	})

	mux.HandleFunc("/api/packages", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodOptions {
			setCORSHeaders(w)
			w.WriteHeader(http.StatusNoContent)
			return
		}

		if r.Method == http.MethodGet {
			search := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("search")))
			categoryFilter := strings.TrimSpace(r.URL.Query().Get("category"))
			statusFilter := strings.TrimSpace(r.URL.Query().Get("status"))

			page, _ := strconv.Atoi(r.URL.Query().Get("page"))
			if page < 1 {
				page = 1
			}
			limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
			if limit < 1 || limit > 100 {
				limit = 20
			}

			store.mu.RLock()
			filtered := make([]Package, 0)
			for i := 0; i < len(store.packages); i++ {
				p := store.packages[i]
				if search != "" {
					matchID := strings.Contains(strings.ToLower(p.ID), search)
					matchName := strings.Contains(strings.ToLower(p.Name), search)
					matchCat := strings.Contains(strings.ToLower(p.Category), search)
					if !matchID && !matchName && !matchCat {
						continue
					}
				}
				if categoryFilter != "" && categoryFilter != "ALL" && !strings.EqualFold(p.Category, categoryFilter) {
					continue
				}
				if statusFilter != "" && statusFilter != "ALL" && !strings.EqualFold(p.Status, statusFilter) {
					continue
				}
				filtered = append(filtered, p)
			}

			totalPackages := len(store.packages)
			cats := collectCategories(store.packages)
			store.mu.RUnlock()

			filteredCount := len(filtered)
			totalPages := (filteredCount + limit - 1) / limit
			if totalPages < 1 {
				totalPages = 1
			}
			if page > totalPages {
				page = totalPages
			}

			startIdx := (page - 1) * limit
			endIdx := startIdx + limit
			if startIdx > filteredCount {
				startIdx = filteredCount
			}
			if endIdx > filteredCount {
				endIdx = filteredCount
			}

			items := filtered[startIdx:endIdx]

			writeJSON(w, http.StatusOK, PackagesResponse{
				Ok:            true,
				TotalPackages: totalPackages,
				FilteredCount: filteredCount,
				Page:          page,
				Limit:         limit,
				TotalPages:    totalPages,
				Categories:    cats,
				Items:         items,
			})
			return
		}

		if r.Method == http.MethodPost {
			var payload PackagePayload
			if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
				writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "message": "Format JSON tidak valid."})
				return
			}

			payload.Name = strings.TrimSpace(payload.Name)
			payload.Category = strings.TrimSpace(payload.Category)
			payload.ID = strings.TrimSpace(payload.ID)
			payload.Status = strings.TrimSpace(payload.Status)

			if payload.Name == "" || payload.Category == "" || payload.Weight <= 0 || payload.Value <= 0 {
				writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "message": "Nama, kategori, berat (>0), dan nilai (>0) wajib diisi."})
				return
			}
			if payload.Status == "" {
				payload.Status = "Tersedia"
			}

			store.mu.Lock()
			if payload.ID == "" {
				store.customSeq++
				payload.ID = fmt.Sprintf("custom-%04d", store.customSeq)
			}
			for _, existing := range store.packages {
				if strings.EqualFold(existing.ID, payload.ID) {
					store.mu.Unlock()
					writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "message": "ID Paket sudah digunakan."})
					return
				}
			}

			newPkg := Package{
				ID:       payload.ID,
				Name:     payload.Name,
				Category: payload.Category,
				Weight:   payload.Weight,
				Value:    payload.Value,
				Status:   payload.Status,
				Vehicle:  "-",
				Area:     "Custom",
				IsCustom: true,
			}

			// Sisipkan di urutan pertama agar langsung masuk simulasi Knapsack & terlihat di halaman 1.
			store.packages = append([]Package{newPkg}, store.packages...)
			store.mu.Unlock()

			writeJSON(w, http.StatusCreated, map[string]any{
				"ok":      true,
				"message": "Paket berhasil ditambahkan.",
				"item":    newPkg,
			})
			return
		}

		if r.Method == http.MethodPut {
			var payload PackagePayload
			if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
				writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "message": "Format JSON tidak valid."})
				return
			}

			id := strings.TrimSpace(r.URL.Query().Get("id"))
			if id == "" {
				id = strings.TrimSpace(payload.ID)
			}
			if id == "" {
				writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "message": "ID Paket wajib disertakan."})
				return
			}
			if payload.Name == "" || payload.Category == "" || payload.Weight <= 0 || payload.Value <= 0 {
				writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "message": "Nama, kategori, berat (>0), dan nilai (>0) wajib diisi."})
				return
			}

			store.mu.Lock()
			foundIdx := -1
			for i := 0; i < len(store.packages); i++ {
				if store.packages[i].ID == id {
					foundIdx = i
					break
				}
			}
			if foundIdx == -1 {
				store.mu.Unlock()
				writeJSON(w, http.StatusNotFound, map[string]any{"ok": false, "message": "Paket tidak ditemukan."})
				return
			}

			store.packages[foundIdx].Name = strings.TrimSpace(payload.Name)
			store.packages[foundIdx].Category = strings.TrimSpace(payload.Category)
			store.packages[foundIdx].Weight = payload.Weight
			store.packages[foundIdx].Value = payload.Value
			if strings.TrimSpace(payload.Status) != "" {
				store.packages[foundIdx].Status = strings.TrimSpace(payload.Status)
			}
			updated := store.packages[foundIdx]
			store.mu.Unlock()

			writeJSON(w, http.StatusOK, map[string]any{
				"ok":      true,
				"message": "Data paket berhasil diperbarui.",
				"item":    updated,
			})
			return
		}

		if r.Method == http.MethodDelete {
			id := strings.TrimSpace(r.URL.Query().Get("id"))
			if id == "" {
				writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "message": "ID Paket wajib disertakan."})
				return
			}

			store.mu.Lock()
			foundIdx := -1
			for i := 0; i < len(store.packages); i++ {
				if store.packages[i].ID == id {
					foundIdx = i
					break
				}
			}
			if foundIdx == -1 {
				store.mu.Unlock()
				writeJSON(w, http.StatusNotFound, map[string]any{"ok": false, "message": "Paket tidak ditemukan."})
				return
			}

			store.packages = append(store.packages[:foundIdx], store.packages[foundIdx+1:]...)
			store.mu.Unlock()

			writeJSON(w, http.StatusOK, map[string]any{
				"ok":      true,
				"message": "Paket berhasil dihapus.",
			})
			return
		}

		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"ok": false, "message": "Metode HTTP tidak didukung."})
	})

	mux.HandleFunc("/api/optimize", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodOptions {
			setCORSHeaders(w)
			w.WriteHeader(http.StatusNoContent)
			return
		}
		if r.Method != http.MethodPost {
			writeJSON(w, http.StatusMethodNotAllowed, OptimizeResponse{Ok: false, Message: "Gunakan metode POST."})
			return
		}

		var req OptimizeRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, OptimizeResponse{Ok: false, Message: "Format input JSON tidak valid."})
			return
		}

		if req.Vehicle == "" {
			req.Vehicle = "Motorcycle"
		}
		if req.Capacity <= 0 {
			writeJSON(w, http.StatusBadRequest, OptimizeResponse{Ok: false, Message: "Kapasitas kendaraan harus lebih dari 0 kg."})
			return
		}

		alg := strings.ToLower(strings.TrimSpace(req.Algorithm))
		if alg != "iterative" && alg != "recursive" {
			alg = "iterative"
		}

		store.mu.Lock()
		totalAvail := len(store.packages)
		if totalAvail == 0 {
			store.mu.Unlock()
			writeJSON(w, http.StatusBadRequest, OptimizeResponse{Ok: false, Message: "Dataset paket masih kosong."})
			return
		}

		if req.N <= 0 || req.N > totalAvail {
			store.mu.Unlock()
			writeJSON(w, http.StatusBadRequest, OptimizeResponse{
				Ok:      false,
				Message: fmt.Sprintf("Jumlah paket harus antara 1 sampai %d.", totalAvail),
			})
			return
		}

		if alg == "recursive" && req.N > 32 {
			store.mu.Unlock()
			writeJSON(w, http.StatusBadRequest, OptimizeResponse{
				Ok:      false,
				Message: "Untuk algoritma Rekursif O(2^n), batas jumlah paket maksimal 32 agar tidak hang.",
			})
			return
		}

		subset := make([]Package, req.N)
		copy(subset, store.packages[:req.N])
		weights, values := extractWeightsValues(subset, req.N)

		var start time.Time
		var duration time.Duration
		var maxValue int

		if alg == "recursive" {
			start = time.Now()
			maxValue = knapsackRecursive(weights, values, req.N, req.Capacity)
			duration = time.Since(start)
		} else {
			start = time.Now()
			maxValue = knapsackIterative(weights, values, req.Capacity)
			duration = time.Since(start)
		}

		_, selectedFlags := knapsackBacktrack(weights, values, req.Capacity)

		selectedPkgs := make([]Package, 0)
		unselectedPkgs := make([]Package, 0)
		totalWeight := 0

		for i := 0; i < len(store.packages); i++ {
			if i < req.N {
				if selectedFlags[i] {
					store.packages[i].Status = "Terpilih"
					pkgCopy := store.packages[i]
					selectedPkgs = append(selectedPkgs, pkgCopy)
					totalWeight += pkgCopy.Weight
				} else {
					store.packages[i].Status = "Tidak Terpilih"
					pkgCopy := store.packages[i]
					unselectedPkgs = append(unselectedPkgs, pkgCopy)
				}
			} else if store.packages[i].Status == "Terpilih" || store.packages[i].Status == "Tidak Terpilih" {
				store.packages[i].Status = "Tersedia"
			}
		}

		store.activeVehicle = req.Vehicle
		store.activeCapacity = req.Capacity
		store.lastSelectedCount = len(selectedPkgs)
		store.lastTotalWeight = totalWeight
		store.lastMaxValue = maxValue
		store.hasOptimized = true
		store.mu.Unlock()

		algLabel := "Iteratif (Dynamic Programming)"
		if alg == "recursive" {
			algLabel = "Rekursif (Tanpa Memoization)"
		}

		writeJSON(w, http.StatusOK, OptimizeResponse{
			Ok:                 true,
			Message:            "Optimasi 0/1 Knapsack selesai.",
			Vehicle:            req.Vehicle,
			Capacity:           req.Capacity,
			ProcessedCount:     req.N,
			Algorithm:          algLabel,
			MaxValue:           maxValue,
			TotalWeight:        totalWeight,
			RemainingCapacity:  req.Capacity - totalWeight,
			SelectedCount:      len(selectedPkgs),
			Duration:           duration.String(),
			DurationMs:         float64(duration.Nanoseconds()) / 1000000.0,
			SelectedPackages:   selectedPkgs,
			UnselectedPackages: unselectedPkgs,
		})
	})

	mux.HandleFunc("/api/compare", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodOptions {
			setCORSHeaders(w)
			w.WriteHeader(http.StatusNoContent)
			return
		}

		n, nErr := strconv.Atoi(r.URL.Query().Get("n"))
		capacity, capErr := strconv.Atoi(r.URL.Query().Get("capacity"))
		mode := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("mode")))
		if mode != "iterative" && mode != "recursive" && mode != "both" {
			mode = "both"
		}

		store.mu.RLock()
		totalAvail := len(store.packages)
		if totalAvail == 0 {
			store.mu.RUnlock()
			writeJSON(w, http.StatusBadRequest, CompareResponse{Ok: false, Message: "Dataset belum tersedia."})
			return
		}
		if nErr != nil || n <= 0 || n > totalAvail {
			store.mu.RUnlock()
			writeJSON(w, http.StatusBadRequest, CompareResponse{Ok: false, Message: fmt.Sprintf("Jumlah data (n) harus antara 1 sampai %d.", totalAvail)})
			return
		}
		if (mode == "recursive" || mode == "both") && n > 32 {
			store.mu.RUnlock()
			writeJSON(w, http.StatusBadRequest, CompareResponse{Ok: false, Message: "Untuk algoritma Rekursif O(2^n), batas n maksimal 32 agar tidak hang."})
			return
		}
		if capErr != nil || capacity <= 0 {
			store.mu.RUnlock()
			writeJSON(w, http.StatusBadRequest, CompareResponse{Ok: false, Message: "Kapasitas (W) harus lebih dari 0."})
			return
		}

		weights, values := extractWeightsValues(store.packages, n)
		store.mu.RUnlock()

		var iterativeResult, recursiveResult int
		var iterativeTime, recursiveTime time.Duration
		var iterativeMs, recursiveMs float64

		if mode == "iterative" || mode == "both" {
			start := time.Now()
			iterativeResult = knapsackIterative(weights, values, capacity)
			iterativeTime = time.Since(start)
			iterativeMs = float64(iterativeTime.Nanoseconds()) / 1000000.0
		}

		if mode == "recursive" || mode == "both" {
			start := time.Now()
			recursiveResult = knapsackRecursive(weights, values, n, capacity)
			recursiveTime = time.Since(start)
			recursiveMs = float64(recursiveTime.Nanoseconds()) / 1000000.0
		}

		faster := "-"
		sameResult := true
		if mode == "both" {
			sameResult = (iterativeResult == recursiveResult)
			if iterativeTime < recursiveTime {
				faster = "Algoritma Iteratif lebih cepat"
			} else if recursiveTime < iterativeTime {
				faster = "Algoritma Rekursif lebih cepat"
			} else {
				faster = "Waktu eksekusi kedua algoritma sama"
			}
		} else if mode == "iterative" {
			faster = "Hanya menjalankan Iteratif"
		} else {
			faster = "Hanya menjalankan Rekursif"
		}

		writeJSON(w, http.StatusOK, CompareResponse{
			Ok:                  true,
			Message:             "Pengukuran selesai.",
			Mode:                mode,
			N:                   n,
			Capacity:            capacity,
			IterativeResult:     iterativeResult,
			RecursiveResult:     recursiveResult,
			IterativeDuration:   iterativeTime.String(),
			RecursiveDuration:   recursiveTime.String(),
			IterativeDurationMs: iterativeMs,
			RecursiveDurationMs: recursiveMs,
			SameResult:          sameResult,
			Faster:              faster,
		})
	})

	mux.HandleFunc("/api/benchmark", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodOptions {
			setCORSHeaders(w)
			w.WriteHeader(http.StatusNoContent)
			return
		}

		capacity, capErr := strconv.Atoi(r.URL.Query().Get("capacity"))
		if capErr != nil || capacity <= 0 {
			writeJSON(w, http.StatusBadRequest, BenchmarkResponse{Ok: false, Message: "Kapasitas (W) harus lebih dari 0."})
			return
		}

		sizesParam := strings.TrimSpace(r.URL.Query().Get("sizes"))
		var sizes []int
		if sizesParam == "" {
			sizes = []int{5, 10, 15, 20, 25}
		} else {
			parts := strings.Split(sizesParam, ",")
			for _, p := range parts {
				val, err := strconv.Atoi(strings.TrimSpace(p))
				if err != nil || val <= 0 || val > 32 {
					writeJSON(w, http.StatusBadRequest, BenchmarkResponse{Ok: false, Message: "Setiap ukuran input (n) harus antara 1 sampai 32."})
					return
				}
				sizes = append(sizes, val)
			}
		}

		store.mu.RLock()
		totalAvail := len(store.packages)
		maxSize := 0
		for _, s := range sizes {
			if s > maxSize {
				maxSize = s
			}
		}
		if maxSize > totalAvail {
			store.mu.RUnlock()
			writeJSON(w, http.StatusBadRequest, BenchmarkResponse{Ok: false, Message: fmt.Sprintf("Dataset hanya memiliki %d paket.", totalAvail)})
			return
		}
		weights, values := extractWeightsValues(store.packages, maxSize)
		store.mu.RUnlock()

		rows := make([]BenchmarkRow, 0, len(sizes))
		for _, n := range sizes {
			startIter := time.Now()
			iterRes := knapsackIterative(weights[:n], values[:n], capacity)
			iterDur := time.Since(startIter)

			startRec := time.Now()
			recRes := knapsackRecursive(weights, values, n, capacity)
			recDur := time.Since(startRec)

			faster := "Sama"
			if iterDur < recDur {
				faster = "Iteratif"
			} else if recDur < iterDur {
				faster = "Rekursif"
			}

			rows = append(rows, BenchmarkRow{
				N:                   n,
				Capacity:            capacity,
				IterativeResult:     iterRes,
				RecursiveResult:     recRes,
				IterativeDuration:   iterDur.String(),
				RecursiveDuration:   recDur.String(),
				IterativeDurationMs: float64(iterDur.Nanoseconds()) / 1000000.0,
				RecursiveDurationMs: float64(recDur.Nanoseconds()) / 1000000.0,
				SameResult:          iterRes == recRes,
				Faster:              faster,
			})
		}

		writeJSON(w, http.StatusOK, BenchmarkResponse{
			Ok:       true,
			Message:  "Benchmark aktual selesai dijalankan di backend Go.",
			Capacity: capacity,
			Rows:     rows,
		})
	})

	fmt.Println("========================================")
	fmt.Println("   LOGISTICS KNAPSACK OPTIMIZER (GO)")
	fmt.Println("========================================")
	fmt.Println("Sumber CSV   :", store.datasetSource)
	fmt.Println("Data valid   :", store.validCount)
	fmt.Println("Data invalid :", store.invalidCount)
	fmt.Println("Buka browser : http://localhost:8080")
	fmt.Println("Mode CLI     : go run . -cli")
	fmt.Println("========================================")

	err = http.ListenAndServe(":8080", mux)
	if err != nil {
		fmt.Println("Gagal menjalankan server:", err)
	}
}

func main() {
	var filename string
	var argCount int
	var useCLI bool
	var i int

	filename = "amazon_delivery.csv"

	argCount = len(os.Args)
	useCLI = false
	for i = 1; i < argCount; i++ {
		if os.Args[i] == "-cli" {
			useCLI = true
		}
	}

	if useCLI {
		weights, values, validCount, invalidCount := loadDataset(filename)
		runCLI(weights, values, validCount, invalidCount, filename)
		return
	}

	packages, validCount, invalidCount, resolvedPath := loadPackages(filename)
	store := &AppStore{
		filename:       filename,
		datasetSource:  resolvedPath,
		packages:       packages,
		validCount:     validCount,
		invalidCount:   invalidCount,
		activeVehicle:  "Motorcycle",
		activeCapacity: 20,
	}
	startWebServer(store)
}
