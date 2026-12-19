package main
import "fmt"

const NMAX = 1000
type tabInt [NMAX]int

func inputData(T *tabInt, n *int) {
	fmt.Scan(n)
	for i := 0; i < *n; i++ {
		fmt.Scan(&T[i])
	}
}
func isPrime(x int) bool {
	prima := x > 1
	for i := 2; i < x && prima; i++ {
		if x%i == 0 {
			prima = false
		}
	}
	return prima
}

func cariPrima(T tabInt, n int, primaMax *int, jumlah *int, ada *bool) {
	*jumlah = 0
	*ada = false
	for i := 0; i < n; i++ {
		if isPrime(T[i]) {
			*jumlah++
			if !*ada || T[i] > *primaMax {
				*primaMax = T[i]
				*ada = true
			}
		}
	}
}
func main() {
	var T tabInt
	var n, primaMax, jumlah int
	var ada bool

	inputData(&T, &n)
	cariPrima(T, n, &primaMax, &jumlah, &ada)
	if ada {
		fmt.Printf("Prima Terbesar: %d (Jumlah: %d)", primaMax, jumlah)
	} else {
		fmt.Print("Tidak ada bilangan prima")
	}
}