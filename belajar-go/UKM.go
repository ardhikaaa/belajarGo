package main

import "fmt"

const NMAX int = 100

type kandidat struct {
	id                    string
	nama                  string
	skorTes               int
	waktuSelesai          int
}

type tabKandidat [NMAX]kandidat

func predikatSkor(skor int) string {
	var predikat string

	if skor >= 85 {
		predikat = "Sangat Baik"
	} else if skor >= 70 {
		predikat = "Baik"
	} else {
		predikat = "Kurang"
	}
	return predikat
}

func rerataWaktu(T tabKandidat, n int) float64 {
	var totalWaktu, i int
	var rata float64

	if n == 0 {
		rata = 0.0
	} else {
		totalWaktu = 0
		for i = 0; i < n; i++ {
			totalWaktu = totalWaktu + T[i].waktuSelesai
		}
		rata = float64(totalWaktu) / float64(n)
	}
	return rata
}

func bacaData(T *tabKandidat, n *int) {
	var id string

	*n = 0
	fmt.Scan(&id)
	for id != "STOP" && *n < NMAX {
		T[*n].id = id
		fmt.Scan(&T[*n].nama, &T[*n].skorTes, &T[*n].waktuSelesai)
		*n = *n + 1
		if *n < NMAX {
			fmt.Scan(&id)
		}
	}
}

func salinLolos(asal tabKandidat, nAsal int, batas int, lolos *tabKandidat, nLolos *int) {
	var i int

	*nLolos = 0
	for i = 0; i < nAsal; i++ {
		if asal[i].skorTes >= batas {
			lolos[*nLolos] = asal[i]
			*nLolos = *nLolos + 1
		}
	}
}

func hapusKandidat(T *tabKandidat, n *int, idx int) {
	var i int

	for i = idx; i < *n-1; i++ {
		T[i] = T[i+1]
	}
	*n = *n - 1
}

func cetakDaftar(T tabKandidat, n int, denganPredikat bool) {
	var i int

	for i = 0; i < n; i++ {
		if denganPredikat {
			fmt.Printf("%s %s %d %d (%s)\n", T[i].id, T[i].nama, T[i].skorTes, T[i].waktuSelesai, predikatSkor(T[i].skorTes))
		} else {
			fmt.Printf("%s %s %d %d\n", T[i].id, T[i].nama, T[i].skorTes, T[i].waktuSelesai)
		}
	}
}

func idxKandidatTerbaik(T tabKandidat, n int) int {
	var idxMax, i int

	idxMax = 0
	for i = 1; i < n; i++ {
		if T[i].skorTes > T[idxMax].skorTes || (T[i].skorTes == T[idxMax].skorTes && T[i].waktuSelesai < T[idxMax].waktuSelesai) {
			idxMax = i
		}
	}
	return idxMax
}

func idxKandidatTerendah(T tabKandidat, n int) int {
	var idxMin, i int

	idxMin = 0
	for i = 1; i < n; i++ {
		if T[i].skorTes < T[idxMin].skorTes || (T[i].skorTes == T[idxMin].skorTes && T[i].waktuSelesai > T[idxMin].waktuSelesai) {
			idxMin = i
		}
	}
	return idxMin
}

func evaluasiLolos(T tabKandidat, n int, idxMax, idxMin *int, rataWaktu *float64) {
	*idxMax = idxKandidatTerbaik(T, n)
	*idxMin = idxKandidatTerendah(T, n)
	*rataWaktu = rerataWaktu(T, n)
}

func main() {
	var daftarAwal tabKandidat
	var daftarLolos tabKandidat
	var nAwal, nLolos, batasSkor, idxMax, idxMin int
	var rataLolos float64

	bacaData(&daftarAwal, &nAwal)
	fmt.Scan(&batasSkor)

	fmt.Println("=== DATA KANDIDAT AWAL ===")
	cetakDaftar(daftarAwal, nAwal, true)
	fmt.Println()

	salinLolos(daftarAwal, nAwal, batasSkor, &daftarLolos, &nLolos)

	if nLolos == 0 {
		fmt.Println("Tidak ada kandidat yang lolos seleksi.")
	} else {
		evaluasiLolos(daftarLolos, nLolos, &idxMax, &idxMin, &rataLolos)

		fmt.Println("=== HASIL EVALUASI LOLOS ===")
		fmt.Printf("Kandidat terbaik: %s %s (Skor: %d, Waktu: %d menit)\n", daftarLolos[idxMax].id, daftarLolos[idxMax].nama, daftarLolos[idxMax].skorTes, daftarLolos[idxMax].waktuSelesai)
		fmt.Printf("Kandidat terendah: %s %s (Skor: %d, Waktu: %d menit)\n", daftarLolos[idxMin].id, daftarLolos[idxMin].nama, daftarLolos[idxMin].skorTes, daftarLolos[idxMin].waktuSelesai)
		fmt.Printf("Rata-rata waktu lolos: %.2f menit\n", rataLolos)
		fmt.Println()

		hapusKandidat(&daftarLolos, &nLolos, idxMin)

		fmt.Println("=== DAFTAR FINAL DITERIMA ===")
		cetakDaftar(daftarLolos, nLolos, false)
		fmt.Printf("Total diterima: %d\n", nLolos)
	}
}