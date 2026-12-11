package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

const maxRecursiveN = 30
const maxCapacity = 200000

type API struct {
	mu      sync.RWMutex
	dataset Dataset
}

type request struct {
	N        int   `json:"n"`
	Capacity int   `json:"capacity"`
	Sizes    []int `json:"sizes"`
}

type result struct {
	N           int   `json:"n"`
	Capacity    int   `json:"capacity"`
	Result      int   `json:"result"`
	RunningTime int64 `json:"runningTime"`
}

type comparison struct {
	N         int   `json:"n"`
	Capacity  int   `json:"capacity"`
	Iterative int   `json:"iterativeResult"`
	IterTime  int64 `json:"iterativeTime"`
	Recursive int   `json:"recursiveResult"`
	RecTime   int64 `json:"recursiveTime"`
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func (a *API) datasetHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "Gunakan GET."})
		return
	}
	a.mu.RLock()
	dataset := a.dataset
	a.mu.RUnlock()
	writeJSON(w, http.StatusOK, dataset)
}

func decodeRequest(w http.ResponseWriter, r *http.Request) (request, bool) {
	var req request
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "Gunakan POST."})
		return req, false
	}
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "JSON tidak valid: " + err.Error()})
		return req, false
	}
	return req, true
}

func (a *API) input(n, capacity int) ([]int, []int, error) {
	a.mu.RLock()
	defer a.mu.RUnlock()
	if a.dataset.Error != "" {
		return nil, nil, fmt.Errorf("dataset tidak tersedia: %s", a.dataset.Error)
	}
	if n <= 0 || n > a.dataset.ValidCount {
		return nil, nil, fmt.Errorf("n harus antara 1 dan %d", a.dataset.ValidCount)
	}
	if capacity <= 0 || capacity > maxCapacity {
		return nil, nil, fmt.Errorf("batas waktu total (capacity) harus antara 1 dan %d menit", maxCapacity)
	}
	weights := append([]int(nil), a.dataset.Weights[:n]...)
	values := append([]int(nil), a.dataset.Values[:n]...)
	return weights, values, nil
}

func timed(fn func() int) (int, int64) {
	start := time.Now()
	v := fn()
	return v, time.Since(start).Nanoseconds()
}

func (a *API) iterativeHandler(w http.ResponseWriter, r *http.Request) {
	req, ok := decodeRequest(w, r)
	if !ok {
		return
	}
	weights, values, err := a.input(req.N, req.Capacity)
	if err != nil {
		writeJSON(w, 400, map[string]string{"error": err.Error()})
		return
	}
	v, ns := timed(func() int {
		return knapsackIterative(weights, values, req.Capacity)
	})
	writeJSON(w, 200, result{N: req.N, Capacity: req.Capacity, Result: v, RunningTime: ns})
}

func (a *API) recursiveHandler(w http.ResponseWriter, r *http.Request) {
	req, ok := decodeRequest(w, r)
	if !ok {
		return
	}
	weights, values, err := a.input(req.N, req.Capacity)
	if err != nil {
		writeJSON(w, 400, map[string]string{"error": err.Error()})
		return
	}
	if req.N > maxRecursiveN {
		writeJSON(w, 400, map[string]any{"error": fmt.Sprintf("Rekursif dibatasi maksimal %d paket agar server tetap responsif.", maxRecursiveN), "maxRecursiveN": maxRecursiveN})
		return
	}
	v, ns := timed(func() int {
		return knapsackRecursive(weights, values, req.N, req.Capacity)
	})
	writeJSON(w, 200, result{N: req.N, Capacity: req.Capacity, Result: v, RunningTime: ns})
}

func (a *API) runCompare(n, capacity int) (comparison, error) {
	w, v, err := a.input(n, capacity)
	if err != nil {
		return comparison{}, err
	}
	if n > maxRecursiveN {
		return comparison{}, fmt.Errorf("rekursif dibatasi maksimal %d paket", maxRecursiveN)
	}
	iter, iterNs := timed(func() int { return knapsackIterative(w, v, capacity) })
	rec, recNs := timed(func() int { return knapsackRecursive(w, v, n, capacity) })
	return comparison{N: n, Capacity: capacity, Iterative: iter, IterTime: iterNs, Recursive: rec, RecTime: recNs}, nil
}

func (a *API) compareHandler(w http.ResponseWriter, r *http.Request) {
	req, ok := decodeRequest(w, r)
	if !ok {
		return
	}
	c, err := a.runCompare(req.N, req.Capacity)
	if err != nil {
		writeJSON(w, 400, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, 200, c)
}

func (a *API) benchmarkHandler(w http.ResponseWriter, r *http.Request) {
	req, ok := decodeRequest(w, r)
	if !ok {
		return
	}
	if len(req.Sizes) == 0 || len(req.Sizes) > 50 {
		writeJSON(w, 400, map[string]string{"error": "sizes harus berisi 1 sampai 50 ukuran input."})
		return
	}
	if req.Capacity <= 0 || req.Capacity > maxCapacity {
		writeJSON(w, 400, map[string]string{"error": fmt.Sprintf("batas waktu total (capacity) harus antara 1 dan %d menit", maxCapacity)})
		return
	}
	rows := make([]comparison, 0, len(req.Sizes))
	for _, n := range req.Sizes {
		c, err := a.runCompare(n, req.Capacity)
		if err != nil {
			writeJSON(w, 400, map[string]string{"error": fmt.Sprintf("Ukuran %d: %v", n, err)})
			return
		}
		rows = append(rows, c)
	}
	writeJSON(w, 200, map[string]any{"results": rows})
}

func (a *API) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/dataset", a.datasetHandler)
	mux.HandleFunc("/api/knapsack/iterative", a.iterativeHandler)
	mux.HandleFunc("/api/knapsack/recursive", a.recursiveHandler)
	mux.HandleFunc("/api/knapsack/compare", a.compareHandler)
	mux.HandleFunc("/api/knapsack/benchmark", a.benchmarkHandler)
	mux.Handle("/", http.FileServer(http.Dir("static")))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api/") {
			w.Header().Set("Cache-Control", "no-store")
		}
		mux.ServeHTTP(w, r)
	})
}

func parseSizes(raw string) ([]int, error) {
	parts := strings.Split(raw, ",")
	sizes := make([]int, 0, len(parts))
	for _, part := range parts {
		n, err := strconv.Atoi(strings.TrimSpace(part))
		if err != nil {
			return nil, err
		}
		sizes = append(sizes, n)
	}
	return sizes, nil
}
