package main

import "fmt"

const NMAX int = 9999
type arrString [NMAX]string

func bacaData(A *arrString, n int){
	for i := 0; i < n; i++{
		fmt.Scan(&A[i])
	}
}

func cetakData(A arrString, n int) {
	for i := 0; i < n; i++{
		fmt.Print(A[i])
		if i < n-1 {
			fmt.Print(", ")
		} else {
			fmt.Println(".")
		}
	}
}

func sisipData(A *arrString, n *int, p int, x string) {
	for i := *n; i >= p; i--{
		A[i] = A[i-1]
	}
	A[p-1] = x
	*n++
}

func hapusData(A *arrString, n *int, q int) {
	for i := q-1; i < *n-1; i++{
		A[i] = A[i+1]
	}
	*n--
}

func main() {
	var n, p, q int
	var nama arrString
	var namaBaru string

	fmt.Scan(&n)
	bacaData(&nama, n)
	fmt.Scan(&p, &namaBaru)
	fmt.Scan(&q)

	fmt.Print("Data Awal: ")
	cetakData(nama, n)

	fmt.Print("Setelah Penyisipan: ")
	sisipData(&nama, &n, p, namaBaru)
	cetakData(nama, n)

	fmt.Print("Setelah Penghapusan: ")
	hapusData(&nama, &n, q)
	cetakData(nama, n)
}