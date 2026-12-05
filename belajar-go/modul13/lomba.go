package main
import "fmt"

const NMAX = 100
type peserta struct{
	id, nama string
	nilai int
	durasi int
}
type tabPeserta [NMAX]peserta

func idxTerbaik(T tabPeserta, n int) int {
	idxMax := 0
	for i := 1; i < n; i++ {
		pNow := T[i].nilai
		pMax := T[idxMax].nilai
		if pNow > pMax || (pNow == pMax && T[i].durasi < T[idxMax].durasi) {
			idxMax = i
		}
	}
	return idxMax
}

func idxTerendah(T tabPeserta, n int) int {
	idxMin := 0
	for i := 1; i < n; i++ {
		pNow := T[i].nilai
		pMin := T[idxMin].nilai
		if pNow < pMin || (pNow == pMin && T[i].durasi > T[idxMin].durasi) {
			idxMin = i
		}
	}
	return idxMin
}

func diAtasRata(T tabPeserta, n int) int {
	total := 0
	jumlah := 0
	for i := 0; i < n; i++ {
		total += T[i].nilai
	}
	rata := float64(total) / float64(n)
	for i := 0; i < n; i++ {
		if float64(T[i].nilai) > rata {
			jumlah++
		}
	}
	return jumlah
}

func main() {
	var peserta tabPeserta
	var n int
	fmt.Scan(&n)
	for i := 0; i < n; i++ {
		fmt.Scan(&peserta[i].id, &peserta[i].nama, &peserta[i].nilai, &peserta[i].durasi)
	}
	idxMax := idxTerbaik(peserta, n)
	fmt.Printf("Peserta Terbaik: %s %s %d %d\n", peserta[idxMax].id, peserta[idxMax].nama, peserta[idxMax].nilai, peserta[idxMax].durasi)
	idxMin := idxTerendah(peserta, n)
	fmt.Printf("Peserta dengan nilai terendah: %s %s %d %d\n", peserta[idxMin].id, peserta[idxMin].nama, peserta[idxMin].nilai, peserta[idxMin].durasi)
	fmt.Printf("Jumlah peserta di atas rata-rata: %d", diAtasRata(peserta, n))
}