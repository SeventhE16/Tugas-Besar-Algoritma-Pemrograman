package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

const MaksBuku = 1000

type Buku struct {
	Judul    string
	Penulis  string
	Tahun    int
	Kategori string
	Isbn     string
}

var daftarKategori = []string{
	"Fiksi & Sastra",
	"Non-Fiksi",
	"Lainnya",
}

func bacaInput() string {
	var hasil string
	var karakter byte
	for {
		_, err := fmt.Scanf("%c", &karakter)
		if err != nil || karakter == '\n' {
			break
		}
		if karakter != '\r' {
			hasil += string(karakter)
		}
	}
	return strings.TrimSpace(hasil)
}

func jedaLayar() {
	fmt.Println("\n[ Tekan Enter untuk kembali ke menu utama... ]")
	bacaInput()
}

func tampilkanMenuUtama() {
	fmt.Println("\n==============================================")
	fmt.Println("  Sistem Manajemen Katalog Perpustakaan Digital")
	fmt.Println("                 (SiPerpus)")
	fmt.Println("==============================================")
	fmt.Println("1. Tambah Buku")
	fmt.Println("2. Tampilkan Semua Buku")
	fmt.Println("3. Cari Buku")
	fmt.Println("4. Urutkan Buku")
	fmt.Println("5. Ubah Data Buku")
	fmt.Println("6. Hapus Buku")
	fmt.Println("7. Statistik Katalog")
	fmt.Println("0. Keluar")
}

func pilihAtauTambahKategori() string {
	for {
		fmt.Println("\n=== Pilih Kategori Buku ===")
		fmt.Println("0. Batal / Kembali")
		for i, kat := range daftarKategori {
			fmt.Printf("%d. %s\n", i+1, kat)
		}
		fmt.Printf("%d. Tambah Kategori Baru\n", len(daftarKategori)+1)
		fmt.Print("Masukkan pilihan kategori: ")

		inputKat := bacaInput()
		pilihKat, err := strconv.Atoi(inputKat)

		if err != nil {
			fmt.Println("Pilihan tidak valid. Harus berupa angka.")
			continue
		}

		if pilihKat == 0 {
			return "0"
		} else if pilihKat >= 1 && pilihKat <= len(daftarKategori) {
			return daftarKategori[pilihKat-1]
		} else if pilihKat == len(daftarKategori)+1 {
			fmt.Print("Masukkan nama kategori baru (ketik 0 untuk batal): ")
			kategoriBaru := bacaInput()

			if kategoriBaru == "0" {
				return "0"
			} else if kategoriBaru != "" {
				daftarKategori = append(daftarKategori, kategoriBaru)
				fmt.Println("Kategori baru berhasil ditambahkan!")
				return kategoriBaru
			}
			fmt.Println("Kategori tidak boleh kosong. Silakan coba lagi.")
		} else {
			fmt.Println("Pilihan di luar jangkauan. Silakan coba lagi.")
		}
	}
}

func tambahBuku(katalog *[MaksBuku]Buku, n *int) {
	if *n >= MaksBuku {
		fmt.Println("Katalog penuh, tidak bisa menambah buku baru.")
		return
	}

	var bukuBaru Buku

	fmt.Println("\n=== Tambah Buku Baru ===")
	fmt.Println("(Ketik '0' pada input apa pun untuk membatalkan)")

	fmt.Print("\nMasukkan judul buku: ")
	bukuBaru.Judul = bacaInput()
	if bukuBaru.Judul == "0" {
		fmt.Println("Batal menambah buku.")
		return
	}

	fmt.Print("Masukkan nama penulis: ")
	bukuBaru.Penulis = bacaInput()
	if bukuBaru.Penulis == "0" {
		fmt.Println("Batal menambah buku.")
		return
	}

	for {
		fmt.Print("Masukkan tahun terbit: ")
		inputTahun := bacaInput()
		if inputTahun == "0" {
			fmt.Println("Batal menambah buku.")
			return
		}

		tahun, err := strconv.Atoi(inputTahun)
		if err == nil {
			bukuBaru.Tahun = tahun
			break
		}
		fmt.Println("Tahun tidak valid. Harus berupa angka!")
	}

	kategori := pilihAtauTambahKategori()
	if kategori == "0" {
		fmt.Println("Batal menambah buku.")
		return
	}
	bukuBaru.Kategori = kategori

	fmt.Print("Masukkan ISBN: ")
	bukuBaru.Isbn = bacaInput()
	if bukuBaru.Isbn == "0" {
		fmt.Println("Batal menambah buku.")
		return
	}

	katalog[*n] = bukuBaru
	*n++

	fmt.Println("Buku berhasil ditambahkan ke katalog.")
}

func tampilkanSemuaBuku(katalog [MaksBuku]Buku, n int) {
	if n == 0 {
		fmt.Println("Katalog kosong. Belum ada buku yang tersimpan.")
		return
	}

	fmt.Println("\n=== Daftar Buku dalam Katalog ===")
	for i := 0; i < n; i++ {
		fmt.Println("--------------------------------------")
		fmt.Printf("Buku ke-%d\n", i+1)
		fmt.Printf("Judul    : %s\n", katalog[i].Judul)
		fmt.Printf("Penulis  : %s\n", katalog[i].Penulis)
		fmt.Printf("Tahun    : %d\n", katalog[i].Tahun)
		fmt.Printf("Kategori : %s\n", katalog[i].Kategori)
		fmt.Printf("ISBN     : %s\n", katalog[i].Isbn)
	}
}

func menuCariBuku(katalog [MaksBuku]Buku, n int) {
	if n == 0 {
		fmt.Println("Katalog kosong, tidak ada data untuk dicari.")
		return
	}

	fmt.Println("\n=== Menu Pencarian Buku ===")
	fmt.Println("1. Cari berdasarkan judul (Sequential Search)")
	fmt.Println("2. Cari berdasarkan ISBN (Binary Search)")
	fmt.Println("0. Batal / Kembali")
	fmt.Print("Pilih menu: ")

	inputCari := bacaInput()
	pilihCari, err := strconv.Atoi(inputCari)
	if err != nil {
		fmt.Println("Pilihan tidak valid.")
		return
	}

	var key string
	var indeks int

	switch pilihCari {
	case 1:
		fmt.Print("Masukkan judul yang dicari: ")
		key = bacaInput()
		indeks = cariBukuJudulSequential(katalog, n, key)
		if indeks == -1 {
			fmt.Println("Buku dengan judul tersebut tidak ditemukan.")
		} else {
			fmt.Printf("\nBuku ditemukan pada posisi ke-%d\n", indeks+1)
			tampilkanDetailBuku(katalog[indeks])
		}
	case 2:
		urutkanIsbnSelection(&katalog, n)

		fmt.Print("Masukkan ISBN yang dicari: ")
		key = bacaInput()
		indeks = cariBukuIsbnBinary(katalog, n, key)
		if indeks == -1 {
			fmt.Println("Buku dengan ISBN tersebut tidak ditemukan.")
		} else {
			fmt.Println("\nBuku ditemukan!")
			tampilkanDetailBuku(katalog[indeks])
		}
	case 0:
		fmt.Println("Membatalkan pencarian.")
	default:
		fmt.Println("Pilihan tidak valid.")
	}
}

func cariBukuJudulSequential(katalog [MaksBuku]Buku, n int, key string) int {
	for i := 0; i < n; i++ {
		if strings.EqualFold(katalog[i].Judul, key) {
			return i
		}
	}
	return -1
}

func cariBukuIsbnBinary(katalog [MaksBuku]Buku, n int, key string) int {
	low := 0
	high := n - 1

	for low <= high {
		mid := (low + high) / 2
		if katalog[mid].Isbn == key {
			return mid
		} else if katalog[mid].Isbn < key {
			low = mid + 1
		} else {
			high = mid - 1
		}
	}
	return -1
}

func tampilkanDetailBuku(b Buku) {
	fmt.Println("--------------------------------------")
	fmt.Printf("Judul    : %s\n", b.Judul)
	fmt.Printf("Penulis  : %s\n", b.Penulis)
	fmt.Printf("Tahun    : %d\n", b.Tahun)
	fmt.Printf("Kategori : %s\n", b.Kategori)
	fmt.Printf("ISBN     : %s\n", b.Isbn)
	fmt.Println("--------------------------------------")
}

func menuUrutkanBuku(katalog *[MaksBuku]Buku, n int) {
	if n == 0 {
		fmt.Println("Katalog kosong, tidak ada data untuk diurutkan.")
		return
	}

	fmt.Println("\n=== Menu Pengurutan Buku ===")
	fmt.Println("1. Urutkan berdasarkan tahun terbit (Insertion Sort)")
	fmt.Println("2. Urutkan berdasarkan ISBN (Selection Sort)")
	fmt.Println("0. Batal / Kembali")
	fmt.Print("Pilih menu: ")

	inputSort := bacaInput()
	pilihSort, err := strconv.Atoi(inputSort)
	if err != nil {
		fmt.Println("Pilihan tidak valid.")
		return
	}

	switch pilihSort {
	case 1:
		urutkanTahunInsertion(katalog, n)
		fmt.Println("Katalog telah diurutkan berdasarkan tahun terbit.")
	case 2:
		urutkanIsbnSelection(katalog, n)
		fmt.Println("Katalog telah diurutkan berdasarkan ISBN.")
	case 0:
		fmt.Println("Membatalkan pengurutan.")
	default:
		fmt.Println("Pilihan tidak valid.")
	}
}

func urutkanTahunInsertion(katalog *[MaksBuku]Buku, n int) {
	for i := 1; i < n; i++ {
		key := katalog[i]
		j := i - 1

		for j >= 0 && katalog[j].Tahun > key.Tahun {
			katalog[j+1] = katalog[j]
			j = j - 1
		}
		katalog[j+1] = key
	}
}

func urutkanIsbnSelection(katalog *[MaksBuku]Buku, n int) {
	for i := 0; i < n-1; i++ {
		minIdx := i
		for j := i + 1; j < n; j++ {
			if katalog[j].Isbn < katalog[minIdx].Isbn {
				minIdx = j
			}
		}
		temp := katalog[i]
		katalog[i] = katalog[minIdx]
		katalog[minIdx] = temp
	}
}

func menuUbahBuku(katalog *[MaksBuku]Buku, n int) {
	if n == 0 {
		fmt.Println("Katalog kosong, tidak ada data untuk diubah.")
		return
	}

	fmt.Println("\n=== Ubah Data Buku ===")
	fmt.Print("Masukkan Judul atau ISBN buku yang ingin diubah (ketik 0 untuk batal): ")
	key := bacaInput()

	if key == "0" {
		fmt.Println("Batal mengubah buku.")
		return
	}

	indeks := -1
	for i := 0; i < n; i++ {
		if katalog[i].Isbn == key || strings.EqualFold(katalog[i].Judul, key) {
			indeks = i
			break
		}
	}

	if indeks == -1 {
		fmt.Println("Buku tidak ditemukan di katalog.")
		return
	}

	fmt.Println("\nBuku ditemukan! Masukkan data baru (ketik 0 untuk batal):")

	fmt.Print("Masukkan judul baru: ")
	judulBaru := bacaInput()
	if judulBaru == "0" {
		return
	}
	katalog[indeks].Judul = judulBaru

	fmt.Print("Masukkan nama penulis baru: ")
	penulisBaru := bacaInput()
	if penulisBaru == "0" {
		return
	}
	katalog[indeks].Penulis = penulisBaru

	for {
		fmt.Print("Masukkan tahun terbit baru: ")
		inputTahun := bacaInput()
		if inputTahun == "0" {
			return
		}

		tahun, err := strconv.Atoi(inputTahun)
		if err == nil {
			katalog[indeks].Tahun = tahun
			break
		}
		fmt.Println("Tahun tidak valid. Harus berupa angka!")
	}

	kategoriBaru := pilihAtauTambahKategori()
	if kategoriBaru == "0" {
		return
	}
	katalog[indeks].Kategori = kategoriBaru

	fmt.Print("Masukkan ISBN baru: ")
	isbnBaru := bacaInput()
	if isbnBaru == "0" {
		return
	}
	katalog[indeks].Isbn = isbnBaru

	fmt.Println("Data buku berhasil diperbarui.")
}

func menuHapusBuku(katalog *[MaksBuku]Buku, n *int) {
	if *n == 0 {
		fmt.Println("Katalog kosong, tidak ada data untuk dihapus.")
		return
	}

	fmt.Println("\n=== Hapus Buku ===")
	fmt.Print("Masukkan Judul atau ISBN buku yang ingin dihapus (ketik 0 untuk batal): ")
	key := bacaInput()

	if key == "0" {
		fmt.Println("Batal menghapus buku.")
		return
	}

	indeks := -1
	for i := 0; i < *n; i++ {
		if katalog[i].Isbn == key || strings.EqualFold(katalog[i].Judul, key) {
			indeks = i
			break
		}
	}

	if indeks == -1 {
		fmt.Println("Buku tidak ditemukan di katalog.")
		return
	}

	for i := indeks; i < *n-1; i++ {
		katalog[i] = katalog[i+1]
	}
	katalog[*n-1] = Buku{}
	*n--

	fmt.Println("Buku berhasil dihapus dari katalog.")
}

func tampilkanStatistik(katalog [MaksBuku]Buku, n int) {
	fmt.Println("\n=== Statistik Katalog Buku ===")
	fmt.Printf("Total koleksi buku yang tersedia: %d buku\n", n)

	if n == 0 {
		return
	}

	kategoriCount := make(map[string]int)
	for i := 0; i < n; i++ {
		kat := strings.TrimSpace(katalog[i].Kategori)
		if kat == "" {
			kat = "Tanpa Kategori"
		}
		kategoriCount[kat]++
	}

	fmt.Println("\nJumlah buku untuk setiap kategori:")
	for kat, count := range kategoriCount {
		fmt.Printf("- %s: %d buku\n", kat, count)
	}
}

func main() {
	var katalogBuku [MaksBuku]Buku
	var jumlahBuku int

	for {
		tampilkanMenuUtama()
		fmt.Print("Pilih menu: ")

		inputMenu := bacaInput()
		pilihan, err := strconv.Atoi(inputMenu)

		if err != nil {
			fmt.Println("Pilihan tidak valid. Silakan coba lagi.")
			jedaLayar()
			continue
		}

		switch pilihan {
		case 1:
			tambahBuku(&katalogBuku, &jumlahBuku)
		case 2:
			tampilkanSemuaBuku(katalogBuku, jumlahBuku)
		case 3:
			menuCariBuku(katalogBuku, jumlahBuku)
		case 4:
			menuUrutkanBuku(&katalogBuku, jumlahBuku)
		case 5:
			menuUbahBuku(&katalogBuku, jumlahBuku)
		case 6:
			menuHapusBuku(&katalogBuku, &jumlahBuku)
		case 7:
			tampilkanStatistik(katalogBuku, jumlahBuku)
		case 0:
			fmt.Println("Keluar dari program...")
			os.Exit(0)
		default:
			fmt.Println("Pilihan tidak valid. Silakan coba lagi.")
		}

		if pilihan != 0 {
			jedaLayar()
		}
	}
}
