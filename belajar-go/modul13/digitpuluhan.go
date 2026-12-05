package main

import "fmt"

type arrInt [100]int

func puluhan(x int) int {
	return (x / 10) % 10
}

func idxPuluhanMax(A arrInt, n int) int {
	idxMax := 0
	for i := 1; i < n; i++ {
		pNow := puluhan(A[i])
		pMax := puluhan(A[idxMax])
		if pNow > pMax || (pNow == pMax && A[i] > A[idxMax]) {
			idxMax = i
		}
	}
	return idxMax
}

func idxPuluhanMin(A arrInt, n int) int {
	idxMin := 0
	for i := 1; i < n; i++ {
		pNow := puluhan(A[i])
		pMin := puluhan(A[idxMin])
		if pNow < pMin || (pNow == pMin && A[i] < A[idxMin]) {
			idxMin = i
		}
	}
	return idxMin
}

func main() {
	var A arrInt
	var n int

	fmt.Scan(&n)
	for i := 0; i < n; i++ {
		fmt.Scan(&A[i])
	}

	maxIdx := idxPuluhanMax(A, n)
	minIdx := idxPuluhanMin(A, n)

	fmt.Printf("Digit puluhan terbesar: %d\n", A[maxIdx])
	fmt.Printf("Digit puluhan terkecil: %d\n", A[minIdx])
}