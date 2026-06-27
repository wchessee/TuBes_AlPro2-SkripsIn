package main

import "fmt"

const MAX = 100

type skripsi struct {
	judul      string
	topik      string
	nama       string
	nim        string
	pembimbing string
	status     string
	tahunLulus int
}

var data [MAX]skripsi
var n int

func tampilData() {
	var i int

	if n == 0 {
		fmt.Println("Data masih kosong")
		return
	}
	for i = 0; i < n; i++ {
		fmt.Println("Data ke-", i+1)
		fmt.Println("Judul       :", data[i].judul)
		fmt.Println("Topik       :", data[i].topik)
		fmt.Println("Nama Penulis:", data[i].nama)
		fmt.Println("NIM         :", data[i].nim)
		fmt.Println("Pembimbing  :", data[i].pembimbing)
		fmt.Println("Status      :", data[i].status)
		fmt.Println("Tahun Lulus :", data[i].tahunLulus)
	}
}

func tambahData() {
	if n >= MAX {
		fmt.Println("Penyimpanan penuh")
		return
	}
	fmt.Println("Input Data Skripsi")
	fmt.Print("Judul       : ")
	fmt.Scan(&data[n].judul)
	fmt.Print("Topik       : ")
	fmt.Scan(&data[n].topik)
	fmt.Print("Nama Penulis: ")
	fmt.Scan(&data[n].nama)
	fmt.Print("NIM         : ")
	fmt.Scan(&data[n].nim)
	fmt.Print("Pembimbing  : ")
	fmt.Scan(&data[n].pembimbing)
	fmt.Print("Status      : ")
	fmt.Scan(&data[n].status)
	fmt.Print("Tahun Lulus : ")
	fmt.Scan(&data[n].tahunLulus)

	n++
	fmt.Println("Data berhasil ditambahkan")
}

func cariNama(target string) int {
	var i int
	for i = 0; i < n; i++ {
		if data[i].nama == target {
			return i
		}
	}
	return -1
}

func sortJudulUntukBinarySearch() {
	var i, j, idxMin int
	var temp skripsi

	for i = 0; i < n-1; i++ {
		idxMin = i
		for j = i + 1; j < n; j++ {
			if data[j].judul < data[idxMin].judul {
				idxMin = j
			}
		}
		temp = data[i]
		data[i] = data[idxMin]
		data[idxMin] = temp
	}
}

func binarySearchJudul(target string) int {
	var kiri, kanan, tengah int

	kiri = 0
	kanan = n - 1

	for kiri <= kanan {
		tengah = (kiri + kanan) / 2
		if data[tengah].judul == target {
			return tengah
		} else if target < data[tengah].judul {
			kanan = tengah - 1
		} else {
			kiri = tengah + 1
		}
	}
	return -1
}

func cariJudul() {
	var judul string
	var idx int

	sortJudulUntukBinarySearch()

	fmt.Print("Masukkan judul: ")
	fmt.Scan(&judul)

	idx = binarySearchJudul(judul)

	if idx == -1 {
		fmt.Println("Data tidak ditemukan")
	} else {
		fmt.Println("=== Data Ditemukan ===")
		fmt.Println("Judul       :", data[idx].judul)
		fmt.Println("Topik       :", data[idx].topik)
		fmt.Println("Nama Penulis:", data[idx].nama)
		fmt.Println("NIM         :", data[idx].nim)
		fmt.Println("Pembimbing  :", data[idx].pembimbing)
		fmt.Println("Status      :", data[idx].status)
		fmt.Println("Tahun Lulus :", data[idx].tahunLulus)
	}
}

func ubahData() {
	var nama, inputStr string
	var inputInt int
	var idx int

	fmt.Print("Masukkan nama penulis: ")
	fmt.Scan(&nama)

	idx = cariNama(nama)

	if idx == -1 {
		fmt.Println("Data tidak ditemukan")
		return
	}

	fmt.Println("Data ditemukan")
	fmt.Println("(Ketik -1 untuk melewati semua field | 0 untuk mengosongkan Tahun Lulus)")

	fmt.Print("Judul baru      : ")
	fmt.Scan(&inputStr)
	if inputStr != "-1" {
		data[idx].judul = inputStr
	}

	fmt.Print("Topik baru      : ")
	fmt.Scan(&inputStr)
	if inputStr != "-1" {
		data[idx].topik = inputStr
	}

	fmt.Print("NIM baru        : ")
	fmt.Scan(&inputStr)
	if inputStr != "-1" {
		data[idx].nim = inputStr
	}

	fmt.Print("Pembimbing baru : ")
	fmt.Scan(&inputStr)
	if inputStr != "-1" {
		data[idx].pembimbing = inputStr
	}

	fmt.Print("Status baru     : ")
	fmt.Scan(&inputStr)
	if inputStr != "-1" {
		data[idx].status = inputStr
	}

	fmt.Print("Tahun Lulus baru: ")
	fmt.Scan(&inputInt)
	if inputInt != -1 {
		data[idx].tahunLulus = inputInt
	}

	fmt.Println("Data berhasil diubah")
}

func hapusData() {
	var nama string
	var idx, i int

	fmt.Print("Masukkan nama penulis: ")
	fmt.Scan(&nama)

	idx = cariNama(nama)
	if idx == -1 {
		fmt.Println("Data tidak ditemukan")
		return
	}
	for i = idx; i < n-1; i++ {
		data[i] = data[i+1]
	}
	n--
	fmt.Println("Data berhasil dihapus")
}

func selectionSortNama() {
	var i, j, idxMin int
	var temp skripsi

	for i = 0; i < n-1; i++ {
		idxMin = i
		for j = i + 1; j < n; j++ {
			if data[j].nama < data[idxMin].nama {
				idxMin = j
			}
		}
		temp = data[i]
		data[i] = data[idxMin]
		data[idxMin] = temp
	}
	fmt.Println("Data berhasil diurutkan berdasarkan nama penulis")
}

func insertionSortTahun() {
	var i, j int
	var temp skripsi

	for i = 1; i < n; i++ {
		temp = data[i]
		j = i - 1
		for j >= 0 && data[j].tahunLulus > temp.tahunLulus {
			data[j+1] = data[j]
			j--
		}
		data[j+1] = temp
	}
	fmt.Println("Data berhasil diurutkan berdasarkan tahun lulus")
}

func statistik() {
	var i, j int
	var tahun [MAX]int
	var jumlah [MAX]int
	var banyak int
	var ketemu bool

	for i = 0; i < n; i++ {
		ketemu = false
		for j = 0; j < banyak; j++ {
			if tahun[j] == data[i].tahunLulus {
				jumlah[j]++
				ketemu = true
			}
		}
		if !ketemu {
			tahun[banyak] = data[i].tahunLulus
			jumlah[banyak] = 1
			banyak++
		}
	}
	fmt.Println("Total Dokumen:", n)
	for i = 0; i < banyak; i++ {
		fmt.Println("Tahun", tahun[i], ":", jumlah[i], "judul")
	}
}

func menu() int {
	var pilih int

	fmt.Println()
	fmt.Println("1. Tambah Data")
	fmt.Println("2. Ubah Data")
	fmt.Println("3. Hapus Data")
	fmt.Println("4. Cari Nama Penulis")
	fmt.Println("5. Cari Judul Skripsi")
	fmt.Println("6. Urut Nama Penulis")
	fmt.Println("7. Urut Tahun Lulus")
	fmt.Println("8. Statistik")
	fmt.Println("9. Tampilkan Data")
	fmt.Println("0. Keluar")
	fmt.Print("Pilihan: ")
	fmt.Scan(&pilih)

	return pilih
}

func dummy() {
	data[0] = skripsi{
		judul:      "Sistem_Informasi_Perpustakaan",
		topik:      "Teknologi_Informasi",
		nama:       "Andi_Pratama",
		nim:        "1101210001",
		pembimbing: "Dr_Budi_Santoso",
		status:     "Lulus",
		tahunLulus: 2022,
	}
	data[1] = skripsi{
		judul:      "Aplikasi_Pemesanan_Makanan_Online",
		topik:      "Rekayasa_Perangkat_Lunak",
		nama:       "Siti_Rahayu",
		nim:        "1101210002",
		pembimbing: "Prof_Dewi_Kusuma",
		status:     "Lulus",
		tahunLulus: 2023,
	}
	data[2] = skripsi{
		judul:      "Analisis_Keamanan_Jaringan_WiFi",
		topik:      "Keamanan_Jaringan",
		nama:       "Rizky_Firmansyah",
		nim:        "1101210003",
		pembimbing: "Dr_Hendra_Wijaya",
		status:     "Lulus",
		tahunLulus: 2023,
	}
	data[3] = skripsi{
		judul:      "Deteksi_Penyakit_Tanaman_Dengan_AI",
		topik:      "Kecerdasan_Buatan",
		nama:       "Maya_Putri",
		nim:        "1101210004",
		pembimbing: "Dr_Budi_Santoso",
		status:     "Tidak_Lulus",
		tahunLulus: 2024,
	}
	data[4] = skripsi{
		judul:      "Rancang_Bangun_Sistem_Absensi",
		topik:      "Teknologi_Informasi",
		nama:       "Dian_Saputra",
		nim:        "1101210005",
		pembimbing: "Prof_Dewi_Kusuma",
		status:     "Lulus",
		tahunLulus: 2024,
	}
	data[5] = skripsi{
		judul:      "Implementasi_Machine_Learning_Prediksi_Harga",
		topik:      "Kecerdasan_Buatan",
		nama:       "Fajar_Nugroho",
		nim:        "1101210006",
		pembimbing: "Dr_Hendra_Wijaya",
		status:     "Lulus",
		tahunLulus: 2022,
	}
	n = 6
}

func main() {
	var pilih int
	var nama string
	var idx int

	// 4 dummy otomatis terisi saat program dijalankan
	dummy()
	fmt.Println("=== SkripsIn ===")
	fmt.Println("6 data dummy berhasil dimuat.")

	for {
		pilih = menu()

		switch pilih {
		case 1:
			tambahData()
		case 2:
			ubahData()
		case 3:
			hapusData()
		case 4:
			fmt.Print("Nama Penulis: ")
			fmt.Scan(&nama)
			idx = cariNama(nama)
			if idx == -1 {
				fmt.Println("Data tidak ditemukan")
			} else {
				fmt.Println("=== Data Ditemukan ===")
				fmt.Println("Judul: ", data[idx].judul)
				fmt.Println("Topik: ", data[idx].topik)
				fmt.Println("NIM: ", data[idx].nim)
				fmt.Println("Pembimbing: ", data[idx].pembimbing)
				fmt.Println("Status: ", data[idx].status)
				fmt.Println("Tahun Lulus: ", data[idx].tahunLulus)
			}
		case 5:
			cariJudul()
		case 6:
			selectionSortNama()
		case 7:
			insertionSortTahun()
		case 8:
			statistik()
		case 9:
			tampilData()
		case 0:
			fmt.Println("Program selesai")
			return
		default:
			fmt.Println("Pilihan tidak tersedia")
		}
	}
}
