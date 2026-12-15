package main

func maxInt(a int, b int) int {
	if a > b {
		return a
	}
	return b
}

// knapsackIterative mempertahankan Dynamic Programming tabel 2D dari kode awal.
func knapsackIterative(weights []int, values []int, capacity int) int {
	var n, i, w int
	var nilaiTanpaPaket, nilaiDenganPaket int
	var dp [][]int

	n = len(weights)
	dp = make([][]int, n+1)

	for i = 0; i <= n; i++ {
		dp[i] = make([]int, capacity+1)
	}
	for i = 1; i <= n; i++ {
		for w = 0; w <= capacity; w++ {
			if weights[i-1] <= w {
				nilaiTanpaPaket = dp[i-1][w]
				nilaiDenganPaket = values[i-1] + dp[i-1][w-weights[i-1]]
				dp[i][w] = maxInt(nilaiTanpaPaket, nilaiDenganPaket)
			} else {
				dp[i][w] = dp[i-1][w]
			}
		}
	}
	return dp[n][capacity]
}

// knapsackRecursive memakai include/exclude tanpa memoization, sesuai kode awal.
func knapsackRecursive(weights []int, values []int, n int, capacity int) int {
	var nilaiAmbil, nilaiTidakAmbil int

	if n == 0 || capacity == 0 {
		return 0
	} else if weights[n-1] > capacity {
		return knapsackRecursive(weights, values, n-1, capacity)
	} else {
		nilaiAmbil = values[n-1] + knapsackRecursive(weights, values, n-1, capacity-weights[n-1])
		nilaiTidakAmbil = knapsackRecursive(weights, values, n-1, capacity)
		return maxInt(nilaiAmbil, nilaiTidakAmbil)
	}
}

/*function maxInt(in a: int, in b : int)->int
	kamus
		if a>b then
			return a
		else
			return b
		endif
endfunction

function KnapsackIteratif(in weights: array of int, in values: array of int, in capacity: int)->int
	kamus
		n: int
		dp: array of array of int
		i, w: int
	algoritma
		n := length(weights)
		dp := array of array of int with size (n+1) x (capacity+1)
		for i from 0 to n do
			for w from 0 to capacity do
				if weights[i-1] <= w then
					dp[i][w] := maxInt(dp[i-1][w], values[i-1] + dp[i-1][w - weights[i-1]])
				else
					dp[i][w] := dp[i-1][w]
				endif
			endfor
		endfor
		return dp[n][capacity]
endfunction

function KnapsackRekursif(in weights: array of int, in values: array of int, in n: int, in capacity: int)->int
	kamus
		include, exclude: int
	algoritma
		if n = 0 or capacity = 0 then
			return 0
		endif
		if weights[n-1] > capacity then
			return KnapsackRekursif(weights, values, n-1, capacity)
		endif
		include := values[n-1] + KnapsackRekursif(weights, values, n-1, capacity - weights[n-1])
		exclude := KnapsackRekursif(weights, values, n-1, capacity)
		return maxInt(include, exclude)
endfunction*/