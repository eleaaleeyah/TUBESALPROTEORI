package main

import "fmt"

type Kandidat struct {
	Nama  string
	Suara int
}

var dataKandidat [100]Kandidat
var jumlahData int

func tambahKandidat() {
	var nama string
	var lagi string

	for lagi != "t" {

		fmt.Print("Masukkan nama kandidat: ")
		fmt.Scan(&nama)

		dataKandidat[jumlahData].Nama = nama
		dataKandidat[jumlahData].Suara = 0

		jumlahData++

		fmt.Print("Tambah lagi? (y/t): ")
		fmt.Scan(&lagi)
	}
}

func tampilkanData() {

	if jumlahData == 0 {
		fmt.Println("Belum ada kandidat")
	} else {

		fmt.Println("\n=== DATA KANDIDAT ===")

		for i := 0; i < jumlahData; i++ {

			fmt.Println(i+1, ".",
				dataKandidat[i].Nama,
				"-",
				dataKandidat[i].Suara,
				"suara")
		}
	}
}

func hapusKandidat() {

	if jumlahData == 0 {
		fmt.Println("Belum ada kandidat")
		return
	}

	var nomor int
	var lagi string

	for lagi != "t" {

		tampilkanData()

		fmt.Print("Masukkan nomor kandidat yang ingin dihapus: ")
		fmt.Scan(&nomor)

		nomor = nomor - 1

		if nomor >= 0 && nomor < jumlahData {

			for i := nomor; i < jumlahData-1; i++ {
				dataKandidat[i] = dataKandidat[i+1]
			}

			jumlahData--

			fmt.Println("Kandidat berhasil dihapus")

		} else {
			fmt.Println("Nomor tidak valid")
		}

		fmt.Print("Hapus lagi? (y/t): ")
		fmt.Scan(&lagi)
	}
}

func tampilKandidatVoting() {

	fmt.Println("\n=== DAFTAR KANDIDAT ===")

	for i := 0; i < jumlahData; i++ {

		fmt.Println(i+1, ".", dataKandidat[i].Nama)
	}
}

func voting() {

	if jumlahData == 0 {
		fmt.Println("Belum ada kandidat")
		return
	}

	tampilKandidatVoting()

	var nomor int

	fmt.Print("Pilih nomor kandidat: ")
	fmt.Scan(&nomor)

	nomor = nomor - 1

	if nomor >= 0 && nomor < jumlahData {

		dataKandidat[nomor].Suara++

		fmt.Println("Voting berhasil")

	} else {
		fmt.Println("Nomor tidak valid")
	}
}

func selectionSortNama() {

	for i := 0; i < jumlahData-1; i++ {

		min := i

		for j := i + 1; j < jumlahData; j++ {

			if dataKandidat[j].Nama < dataKandidat[min].Nama {
				min = j
			}
		}

		temp := dataKandidat[i]
		dataKandidat[i] = dataKandidat[min]
		dataKandidat[min] = temp
	}
}

func insertionSortSuara() {

	for i := 1; i < jumlahData; i++ {

		temp := dataKandidat[i]

		j := i - 1

		for j >= 0 && dataKandidat[j].Suara < temp.Suara {

			dataKandidat[j+1] = dataKandidat[j]

			j--
		}

		dataKandidat[j+1] = temp
	}
}

func binarySearch(nama string) int {

	low := 0
	high := jumlahData - 1
	index := -1

	for low <= high {

		mid := (low + high) / 2

		if dataKandidat[mid].Nama == nama {

			index = mid

			low = high + 1

		} else if dataKandidat[mid].Nama < nama {

			low = mid + 1

		} else {

			high = mid - 1
		}
	}

	return index
}

func cariKandidat() {
	
	if jumlahData == 0 {
		fmt.Println("Belum ada kandidat")
		return
	}

	var nama string
	var lagi string

	selectionSortNama()

	for lagi != "t" {

		fmt.Print("Masukkan nama kandidat yang dicari: ")
		fmt.Scan(&nama)

		index := binarySearch(nama)

		if index != -1 {

			fmt.Println("Kandidat ditemukan")
			fmt.Println("Nama :", dataKandidat[index].Nama)
			fmt.Println("Suara:", dataKandidat[index].Suara)

		} else {

			fmt.Println("Kandidat tidak ditemukan")
		}

		fmt.Print("Cari lagi? (y/t): ")
		fmt.Scan(&lagi)
	}
}

func tampilPemenang() {

	if jumlahData == 0 {

		fmt.Println("==================")
		fmt.Println("Belum ada kandidat")

	} else {

		insertionSortSuara()

		fmt.Println("\n=== PEMENANG ===")
		fmt.Println("Nama  :", dataKandidat[0].Nama)
		fmt.Println("Suara :", dataKandidat[0].Suara)
	}
}

func main() {

	var pilih int

	for pilih != 8 {

		fmt.Println("\n=== APLIKASI VOTING BEM ===")
		fmt.Println("1. Tambah Kandidat")
		fmt.Println("2. Hapus Kandidat")
		fmt.Println("3. Voting")
		fmt.Println("4. Tampilkan Data")
		fmt.Println("5. Urutkan Nama")
		fmt.Println("6. Cari Kandidat")
		fmt.Println("7. Tampilkan Pemenang")
		fmt.Println("8. Keluar")

		fmt.Print("Pilih menu: ")
		fmt.Scan(&pilih)

		if pilih == 1 {
			tambahKandidat()
		} else if pilih == 2 {
			hapusKandidat()
		} else if pilih == 3 {
			voting()
		} else if pilih == 4 {
			tampilkanData()
		} else if pilih == 5 {
			selectionSortNama()
			fmt.Println("Data berhasil diurutkan")
			tampilkanData()
		} else if pilih == 6 {
			cariKandidat()
		} else if pilih == 7 {
			tampilPemenang()
		}
	}
}