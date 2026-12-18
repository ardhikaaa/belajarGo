package main
import "fmt"

const NMAX = 1000
type tabInt [NMAX]int

func inputData(T *tabInt, n *int) {
	fmt.Scan(n)
	if *n > NMAX {
		*n = NMAX
	} else if *n < 0 {
		*n = 0
	}
	for i := 0; i < *n; i++ {
		fmt.Scan(&T[i])
	}
}

func cariModus(T tabInt, n int, modus *int, maxFrek *int, ada *bool) {
	var i, j, frek int

	*maxFrek = 1
	*ada = false
	for i = 0; i < n; i++ {
		frek = 0
		for j = i; j < n; j++ {
			if T[i] == T[j] {
				frek = frek + 1
			}
		}
		if frek > *maxFrek {
			*maxFrek = frek
			*modus = T[i]
			*ada = true
		}
	}
}
func main() {
	var data tabInt
	var n, modus, maxFrek int
	var ada bool

	inputData(&data, &n)
	cariModus(data, n, &modus,&maxFrek, &ada)

	if ada {
		fmt.Printf("Modus: %d (muncul %d kali)\n", modus, maxFrek)
	} else {
		fmt.Println("Tidak ada modus")
	}
}