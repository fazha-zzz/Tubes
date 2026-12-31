// Manajemen data peminjaman buku perpustakaan.
package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

const NMAX = 100

type Peminjaman struct {
	idbuku     string
	judulBuku  string
	jumlahBuku int
	pengarang  string
	tanggal    time.Time
}

type TransaksiPeminjaman struct {
	id       int
	idbuku   string
	peminjam string
	jumlah   int
	tanggal  time.Time
}

type arrayTransaksi [NMAX]TransaksiPeminjaman
type arrayBuku [NMAX]Peminjaman
type arrayIndeks [NMAX]int



// **********************************************************************
// dataAwal: Mengisi data buku awal (dummy).
// I.S.: Array buku masih kosong.
// F.S.: Terisi 4 buku dummy dan jumlah = 4.
func dataAwal() (arrayBuku, int) {
	var data arrayBuku
	data[0] = Peminjaman{"001", "Anak Kecil", 20, "Joko", time.Now()}
	data[1] = Peminjaman{"002", "Laskar Pelangi", 12, "Andrea Hirata", time.Now()}
	data[2] = Peminjaman{"003", "Bumi", 8, "Tere Liye", time.Now()}
	data[3] = Peminjaman{"004", "Bulan", 8, "andi", time.Now()}
	return data, 4
}
// PeminjamAwal: Mengisi 1 transaksi dummy yang sudah telat 8 hari.
// I.S.: Array transaksi masih kosong (jumlahTransaksi = 0).
// F.S.: Terisi 1 transaksi dummy bertanggal 8 hari lalu dan jumlahTransaksi = 1.
func PeminjamAwal(transaksi *arrayTransaksi, jumlahTransaksi *int) {
	transaksi[0] = TransaksiPeminjaman{
		id:       1,
		idbuku:   "002", // Laskar Pelangi
		peminjam: "Budi (Telat 8 Hari)",
		jumlah:   2,
		tanggal:  time.Now().AddDate(0, 0, -8), // 8 hari yang lalu
	}
	*jumlahTransaksi = 1
} 
// **********************************************************************





// **********************************************************************
// pinjamanBuku: Mencatat transaksi peminjaman buku.
// I.S.: Data buku, transaksi, dan input ID/nama/jumlah sudah siap.
// F.S.: Stok buku berkurang, transaksi bertambah, mengembalikan true jika berhasil atau false jika gagal.
func pinjamanBuku(data *arrayBuku, jumlahBuku int, transaksi *arrayTransaksi, jumlahTransaksi *int, id, peminjam string, jumlah int) bool {
	idx := indeksBuku(data, jumlahBuku, id)
	if idx == -1 || *jumlahTransaksi >= NMAX || jumlah <= 0 ||
		strings.TrimSpace(peminjam) == "" || data[idx].jumlahBuku < jumlah {
		return false
	}

	idTransaksi := 1
	for i := 0; i < *jumlahTransaksi; i++ {
		if transaksi[i].id >= idTransaksi {
			idTransaksi = transaksi[i].id + 1
		}
	}

	transaksi[*jumlahTransaksi] = TransaksiPeminjaman{
		id:       idTransaksi,
		idbuku:   data[idx].idbuku,
		peminjam: strings.TrimSpace(peminjam),
		jumlah:   jumlah,
		tanggal:  time.Now(),
	}
	data[idx].jumlahBuku -= jumlah
	(*jumlahTransaksi)++
	return true
}

// kembalikanBuku: Mengembalikan buku berdasarkan ID transaksi.
// I.S.: Data transaksi dan ID transaksi yang dicari sudah ada.
// F.S.: Stok buku bertambah, transaksi dihapus, mengembalikan true jika berhasil atau false jika gagal.
func kembalikanBuku(data *arrayBuku, jumlahBuku int, transaksi *arrayTransaksi, jumlahTransaksi *int, idTransaksi int) bool {
	for i := 0; i < *jumlahTransaksi; i++ {
		if transaksi[i].id != idTransaksi {
			continue
		}
		idxBuku := indeksBuku(data, jumlahBuku, transaksi[i].idbuku)
		if idxBuku == -1 {
			return false
		}
		data[idxBuku].jumlahBuku += transaksi[i].jumlah

		for j := i; j < *jumlahTransaksi-1; j++ {
			transaksi[j] = transaksi[j+1]
		}
		(*jumlahTransaksi)--
		transaksi[*jumlahTransaksi] = TransaksiPeminjaman{}
		return true
	}
	return false
}

// hitungDenda: Menghitung denda keterlambatan buku (> 7 hari).
// I.S.: hariBerlalu adalah jumlah hari sejak buku dipinjam.
// F.S.: Mengembalikan 0 jika <= 7 hari, atau (hariBerlalu - 7) * 1000 jika > 7 hari.
func hitungDenda(hariBerlalu int) int {
	if hariBerlalu > 7 {
		return (hariBerlalu - 7) * 1000
	}
	return 0
}

// kembalikanDenganDenda: Memproses pengembalian buku sekaligus menghitung denda.
// I.S.: Data buku, transaksi, ID transaksi, dan jumlah hari berlalu sudah diinput.
// F.S.: Jika transaksi ditemukan, stok buku kembali dan total denda dikembalikan.
func kembalikanDenganDenda(data *arrayBuku, jumlahBuku int, transaksi *arrayTransaksi, jumlahTransaksi *int, idTransaksi int, hariBerlalu int) (bool, int) {
	denda := hitungDenda(hariBerlalu)
	berhasil := kembalikanBuku(data, jumlahBuku, transaksi, jumlahTransaksi, idTransaksi)
	if !berhasil {
		return false, 0
	}
	return true, denda
}

// tampilkanPeminjaman: Menampilkan daftar transaksi peminjaman aktif.
// I.S.: Array transaksi dan jumlah transaksi sudah ada.
// F.S.: Tabel peminjaman tampil di layar.
func tampilkanPeminjaman(transaksi *arrayTransaksi, jumlah int) {
	if jumlah == 0 {
		fmt.Println("Belum ada peminjaman aktif.")
		return
	}
	fmt.Println("+------+-------+---------------------------+--------+------------+")
	fmt.Printf("| %-4s | %-5s | %-25s | %-6s | %-10s |\n", "ID", "Buku", "Peminjam", "Jumlah", "Tanggal")
	fmt.Println("+------+-------+---------------------------+--------+------------+")
	for i := 0; i < jumlah; i++ {
		t := transaksi[i]
		fmt.Printf("| %-4d | %-5s | %-25s | %-6d | %-10s |\n",
			t.id, t.idbuku, t.peminjam, t.jumlah, t.tanggal.Format("2006-01-02"))
	}
	fmt.Println("+------+-------+---------------------------+--------+------------+")
}
// **********************************************************************





// **********************************************************************
// tampilkanBuku: Menampilkan tabel data buku.
// I.S.: Data buku dan daftar indeks sudah tersedia.
// F.S.: Tabel buku tampil di layar.
func tampilkanBuku(data *arrayBuku, daftarIndeks *arrayIndeks, jumlah int) {
	if jumlah == 0 {
		fmt.Println("Data tidak ditemukan.")
		return
	}
	fmt.Println("+------+---------------------------+----------------------+--------+------------+")
	fmt.Printf("| %-4s | %-25s | %-20s | %-6s | %-10s |\n", "ID", "Judul", "Pengarang", "Jumlah", "Tanggal")
	fmt.Println("+------+---------------------------+----------------------+--------+------------+")
	for k := 0; k < jumlah; k++ {
		i := daftarIndeks[k]
		buku := data[i]
		fmt.Printf("| %-4s | %-25s | %-20s | %-6d | %-10s |\n",
			buku.idbuku, buku.judulBuku, buku.pengarang, buku.jumlahBuku,
			buku.tanggal.Format("2006-01-02"))
	}
	fmt.Println("+------+---------------------------+----------------------+--------+------------+")
}

// tampilMenu: Menampilkan menu utama.
// I.S.: -
// F.S.: Daftar menu tampil di layar.
func tampilMenu() {
	fmt.Println("\n+==============================================+")
	fmt.Println("|       SISTEM PEMINJAMAN BUKU PERPUSTAKAAN    |")
	fmt.Println("+==============================================+")
	fmt.Println("|  1. Tampilkan Buku                           |")
	fmt.Println("|  2. Daftar Peminjaman                        |")
	fmt.Println("|  3. Pinjam Buku                              |")
	fmt.Println("|  4. Kembalikan Buku                          |")
	fmt.Println("|  5. Cari Buku (Sequential & Binary Search)   |")
	fmt.Println("|  6. Urutkan Buku (Selection & Insertion)     |")
	fmt.Println("|  7. Kembalikan                               |")
	fmt.Println("|  0. Keluar                                   |")
	fmt.Println("+==============================================+")
}
// **********************************************************************




// **********************************************************************
// bersihkanLayar: Membersihkan layar terminal.
// I.S.: Layar menampilkan output sebelumnya.
// F.S.: Layar menjadi bersih.
func bersihkanLayar() {
	fmt.Print("\033[H\033[2J")
}


// tungguEnter: Menahan layar sampai user tekan Enter.
// I.S.: Pesan output sedang tampil.
// F.S.: User sudah menekan Enter.
func tungguEnter(scanner *bufio.Scanner) {
	fmt.Print("\nTekan ENTER untuk melanjutkan...")
	scanner.Scan()
}
// bacaBaris: Membaca satu baris teks dari user.
// I.S.: Scanner siap membaca input.
// F.S.: Mengembalikan teks input dan status true/false.
func bacaBaris(scanner *bufio.Scanner, prompt string) (string, bool) {
	fmt.Print(prompt)
	if !scanner.Scan() {
		return "", false
	}
	return strings.TrimSpace(scanner.Text()), true
}

// bacaBilangan: Membaca angka bulat >= 0 dengan validasi.
// I.S.: Scanner siap membaca input.
// F.S.: Mengembalikan angka valid >= 0 dan status true/false.
func bacaBilangan(scanner *bufio.Scanner, prompt string) (int, bool) {
	for {
		teks, lanjut := bacaBaris(scanner, prompt)
		if !lanjut {
			return 0, false
		}
		nilai, err := strconv.Atoi(teks)
		if err == nil && nilai >= 0 {
			return nilai, true
		}
		fmt.Println("Masukkan bilangan bulat nol atau lebih.")
	}
}
// **********************************************************************





// **********************************************************************
// indeksBuku: Mencari posisi buku berdasarkan ID (Sequential Search).
// I.S.: Data buku terisi dan ID sudah dimasukkan.
// F.S.: Mengembalikan indeks buku, atau -1 jika tidak ketemu.
func indeksBuku(data *arrayBuku, jumlah int, id string) int {
	for i := 0; i < jumlah; i++ {
		if strings.EqualFold(data[i].idbuku, strings.TrimSpace(id)) {
			return i
		}
	}
	return -1
}

// sequentialSearchJudul: Mencari buku berdasarkan judul secara berurutan.
// I.S.: Data buku terisi dan kata kunci judul sudah dimasukkan.
// F.S.: Mengembalikan indeks buku yang cocok, atau -1 jika tidak ada.
func sequentialSearchJudul(data *arrayBuku, jumlah int, kataKunci string) int {
	for i := 0; i < jumlah; i++ {
		if strings.EqualFold(data[i].judulBuku, strings.TrimSpace(kataKunci)) {
			return i
		}
	}
	return -1
}

// binarySearchJudul: Mencari buku berdasarkan judul dengan Binary Search.
// I.S.: Data buku sudah terurut naik berdasarkan judul, dan target sudah diisi.
// F.S.: Mengembalikan indeks buku yang dicari, atau -1 jika tidak ditemukan.
func binarySearchJudul(data *arrayBuku, jumlah int, target string) int {
	kiri := 0
	kanan := jumlah - 1
	cari := strings.ToLower(strings.TrimSpace(target))

	for kiri <= kanan {
		tengah := (kiri + kanan) / 2
		judulTengah := strings.ToLower(data[tengah].judulBuku)

		if judulTengah == cari {
			return tengah
		} else if judulTengah < cari {
			kiri = tengah + 1
		} else {
			kanan = tengah - 1
		}
	}
	return -1
}

// selectionSortJudul: Mengurutkan buku berdasarkan judul dengan Selection Sort.
// I.S.: Data buku terisi sebanyak jumlah.
// F.S.: Data buku terurut berdasarkan judul (naik jika naik=true, turun jika false).
func selectionSortJudul(data *arrayBuku, jumlah int, naik bool) {
	for i := 0; i < jumlah-1; i++ {
		ekstrem := i
		for j := i + 1; j < jumlah; j++ {
			if (naik && data[j].judulBuku < data[ekstrem].judulBuku) ||
				(!naik && data[j].judulBuku > data[ekstrem].judulBuku) {
				ekstrem = j
			}
		}
		temp := data[i]
		data[i] = data[ekstrem]
		data[ekstrem] = temp
	}
}

// insertionSortPengarang: Mengurutkan buku berdasarkan pengarang dengan Insertion Sort.
// I.S.: Data buku terisi sebanyak jumlah.
// F.S.: Data buku terurut berdasarkan pengarang (naik jika naik=true, turun jika false).
func insertionSortPengarang(data *arrayBuku, jumlah int, naik bool) {
	for i := 1; i < jumlah; i++ {
		kunci := data[i]
		j := i - 1
		for j >= 0 && ((naik && data[j].pengarang > kunci.pengarang) ||
			(!naik && data[j].pengarang < kunci.pengarang)) {
			data[j+1] = data[j]
			j--
		}
		data[j+1] = kunci
	}
}

// statusBuku: Mengecek apakah buku sedang dipinjam atau tersedia.
// I.S.: ID buku dan daftar transaksi sudah ada.
// F.S.: Mengembalikan teks "Dipinjam" jika ada di transaksi, atau "Tersedia" jika tidak.
func statusBuku(idbuku string, transaksi *arrayTransaksi, jumlahTransaksi int) string {
	for i := 0; i < jumlahTransaksi; i++ {
		if transaksi[i].idbuku == idbuku {
			return "Dipinjam"
		}
	}
	return "Tersedia"
}

// tampilkanBukuStatus: Menampilkan tabel buku beserta status peminjamannya.
// I.S.: Data buku dan transaksi sudah tersedia.
// F.S.: Tabel buku beserta kolom status tampil di layar.
func tampilkanBukuStatus(data *arrayBuku, transaksi *arrayTransaksi, jumlahBuku, jumlahTransaksi int) {
	fmt.Println("+------+---------------------------+----------------------+--------+------------+----------+")
	fmt.Printf("| %-4s | %-25s | %-20s | %-6s | %-10s | %-8s |\n", "ID", "Judul", "Pengarang", "Jumlah", "Tanggal", "Status")
	fmt.Println("+------+---------------------------+----------------------+--------+------------+----------+")
	for i := 0; i < jumlahBuku; i++ {
		b := data[i]
		st := statusBuku(b.idbuku, transaksi, jumlahTransaksi)
		fmt.Printf("| %-4s | %-25s | %-20s | %-6d | %-10s | %-8s |\n",
			b.idbuku, b.judulBuku, b.pengarang, b.jumlahBuku,
			b.tanggal.Format("2006-01-02"), st)
	}
	fmt.Println("+------+---------------------------+----------------------+--------+------------+----------+")
}
// **********************************************************************




// main: Prosedur utama menjalankan program CLI.
// I.S.: Program dimulai dan data awal belum dimuat ke array utama.
// F.S.: Program berjalan memproses menu sampai user memilih keluar.
func main() {
	data, jumlah := dataAwal()
	var transaksi arrayTransaksi
	var daftarIndeks arrayIndeks
	jumlahTransaksi := 0
	PeminjamAwal(&transaksi, &jumlahTransaksi) // Inisialisasi 1 peminjam dummy telat 8 hari
	scanner := bufio.NewScanner(os.Stdin)

	for {
		bersihkanLayar()
		tampilMenu()

		pilihan, lanjut := bacaBaris(scanner, "Pilih menu: ")
		if !lanjut {
			return
		}
		switch pilihan {
		case "1":
			for i := 0; i < jumlah; i++ {
				daftarIndeks[i] = i
			}
			bersihkanLayar()
			tampilkanBukuStatus(&data, &transaksi, jumlah, jumlahTransaksi)
			tungguEnter(scanner)
		case "2":
			bersihkanLayar()
			tampilkanPeminjaman(&transaksi, jumlahTransaksi)
			tungguEnter(scanner)
		case "3":
			bersihkanLayar()
			id, lanjut := bacaBaris(scanner, "ID buku yang dipinjam: ")
			if !lanjut {
				return
			}
			peminjam, lanjut := bacaBaris(scanner, "Nama peminjam: ")
			if !lanjut {
				return
			}
			jumlahPinjam, lanjut := bacaBilangan(scanner, "Jumlah yang dipinjam: ")
			if !lanjut {
				return
			}
			if pinjamanBuku(&data, jumlah, &transaksi, &jumlahTransaksi, id, peminjam, jumlahPinjam) {
				fmt.Println("Peminjaman berhasil dicatat.")
			} else {
				fmt.Println("Peminjaman gagal. Periksa ID, stok, jumlah, atau nama peminjam.")
			}
			tungguEnter(scanner)
		case "4":
			bersihkanLayar()
			id, lanjut := bacaBilangan(scanner, "ID transaksi peminjaman: ")
			if !lanjut {
				return
			}
			if id == 0 || !kembalikanBuku(&data, jumlah, &transaksi, &jumlahTransaksi, id) {
				fmt.Println("Transaksi tidak ditemukan atau buku tidak tersedia.")
			} else {
				fmt.Println("Buku berhasil dikembalikan dan stok diperbarui.")
			}
			tungguEnter(scanner)
		case "5":
			bersihkanLayar()
			fmt.Println("=== PENCARIAN BUKU BERDASARKAN JUDUL ===")
			fmt.Println("1. Sequential Search")
			fmt.Println("2. Binary Search (data akan diurutkan naik dulu)")
			pilihCari, lanjut := bacaBaris(scanner, "Pilih metode (1/2): ")
			if !lanjut {
				return
			}
			judulCari, lanjut := bacaBaris(scanner, "Masukkan judul buku: ")
			if !lanjut {
				return
			}
			var posisi int
			if pilihCari == "1" {
				posisi = sequentialSearchJudul(&data, jumlah, judulCari)
			} else if pilihCari == "2" {
				selectionSortJudul(&data, jumlah, true)
				posisi = binarySearchJudul(&data, jumlah, judulCari)
			} else {
				fmt.Println("Metode tidak valid.")
				tungguEnter(scanner)
				continue
			}
			if posisi == -1 {
				fmt.Println("Buku tidak ditemukan.")
			} else {
				var satuIndeks arrayIndeks
				satuIndeks[0] = posisi
				tampilkanBuku(&data, &satuIndeks, 1)
				fmt.Println("Status buku:", statusBuku(data[posisi].idbuku, &transaksi, jumlahTransaksi))
			}
			tungguEnter(scanner)
		case "6":
			bersihkanLayar()
			fmt.Println("=== PENGURUTAN DATA BUKU ===")
			fmt.Println("1. Selection Sort berdasarkan Judul (Naik)")
			fmt.Println("2. Selection Sort berdasarkan Judul (Turun)")
			fmt.Println("3. Insertion Sort berdasarkan Pengarang (Naik)")
			fmt.Println("4. Insertion Sort berdasarkan Pengarang (Turun)")
			pilihUrut, lanjut := bacaBaris(scanner, "Pilih pengurutan (1-4): ")
			if !lanjut {
				return
			}
			switch pilihUrut {
			case "1":
				selectionSortJudul(&data, jumlah, true)
			case "2":
				selectionSortJudul(&data, jumlah, false)
			case "3":
				insertionSortPengarang(&data, jumlah, true)
			case "4":
				insertionSortPengarang(&data, jumlah, false)
			default:
				fmt.Println("Pilihan tidak valid.")
				tungguEnter(scanner)
				continue
			}
			for i := 0; i < jumlah; i++ {
				daftarIndeks[i] = i
			}
			fmt.Println("Data berhasil diurutkan:")
			tampilkanBuku(&data, &daftarIndeks, jumlah)
			tungguEnter(scanner)
		case "7":
			bersihkanLayar()
			fmt.Println("=== PENGEMBALIAN BUKU & CEK DENDA (>7 HARI) ===")
			tampilkanPeminjaman(&transaksi, jumlahTransaksi)
			id, lanjut := bacaBilangan(scanner, "ID transaksi yang dikembalikan: ")
			if !lanjut {
				return
			}
			// Hitung otomatis jumlah hari berlalu dari tanggal transaksi
			hariBerlalu := 0
			for i := 0; i < jumlahTransaksi; i++ {
				if transaksi[i].id == id {
					hariBerlalu = int(time.Since(transaksi[i].tanggal).Hours() / 24)
					break
				}
			}
			berhasil, denda := kembalikanDenganDenda(&data, jumlah, &transaksi, &jumlahTransaksi, id, hariBerlalu)
			if !berhasil {
				fmt.Println("Transaksi tidak ditemukan.")
			} else {
				fmt.Printf("Buku berhasil dikembalikan.\n")
				if denda > 0 {
					fmt.Printf("Terlambat %d hari. Total denda: Rp%d\n", hariBerlalu-7, denda)
				} else {
					fmt.Printf("Tidak terlambat (maksimal 7 hari). Denda: Rp0\n")
				}
			}
			tungguEnter(scanner)
		case "0":
			bersihkanLayar()
			fmt.Println("Terima kasih telah menggunakan sistem perpustakaan.")
			return
		default:
			bersihkanLayar()
			fmt.Println("Pilihan menu tidak valid.")
			tungguEnter(scanner)
		}
	}
}
