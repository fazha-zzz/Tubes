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

// dataAwal mengembalikan data awal peminjaman buku dan jumlahnya.
func dataAwal() (arrayBuku, int) {
	var data arrayBuku
	data[0] = Peminjaman{"001", "Anak Kecil", 20, "Joko", time.Now()}
	data[1] = Peminjaman{"002", "Laskar Pelangi", 12, "Andrea Hirata", time.Now()}
	data[2] = Peminjaman{"003", "Bumi", 8, "Tere Liye", time.Now()}
	data[3] = Peminjaman{"004", "Bulan", 8, "andi", time.Now()}
	return data, 4
}



func indeksBuku(data *arrayBuku, jumlah int, id string) int {
	for i := 0; i < jumlah; i++ {
		if strings.EqualFold(data[i].idbuku, strings.TrimSpace(id)) {
			return i
		}
	}
	return -1
}




func pinjamanBuku(data *arrayBuku, jumlahBuku int, transaksi *arrayTransaksi, jumlahTransaksi *int, id, peminjam string, jumlah int) bool {
	// mencari kondisi apakah memenuhi syarat untuk melakukan peminjaman buku. Jika tidak memenuhi syarat, fungsi akan mengembalikan nilai false. Jika memenuhi syarat, fungsi akan menambahkan transaksi peminjaman buku ke dalam array transaksi dan mengurangi jumlah buku yang tersedia di array data.
	idx := indeksBuku(data, jumlahBuku, id)
	if idx == -1 || *jumlahTransaksi >= NMAX || jumlah <= 0 ||
		strings.TrimSpace(peminjam) == "" || data[idx].jumlahBuku < jumlah {
		return false
	}

	// kondisi mencari seluluh id transaksi yang ada artinya memeriksa apakah ID transaksi saat ini lebih besar atau sama dengan ID yang sedang disimpan di variabel idTransaksi.
	idTransaksi := 1
	for i := 0; i < *jumlahTransaksi; i++ {
		if transaksi[i].id >= idTransaksi {
			idTransaksi = transaksi[i].id + 1 // jika id transaksi saat ini lebih besar atau sama dengan id yang sedang disimpan di variabel idTransaksi, maka idTransaksi akan diupdate menjadi id transaksi saat ini ditambah 1.
		}
	}
	// jadi transaksi berikutnya adalaha yang terbaru

	// menambahkan transaksi peminjaman buku ke dalam array transaksi dan mengurangi jumlah buku yang tersedia di array data.
	transaksi[*jumlahTransaksi] = TransaksiPeminjaman{
		id:       idTransaksi,
		idbuku:   data[idx].idbuku,
		peminjam: strings.TrimSpace(peminjam),
		jumlah:   jumlah,
		tanggal:  time.Now(),
	}
	data[idx].jumlahBuku -= jumlah // ini bagian mengurangi jumlah buku
	*jumlahTransaksi++             // dan ini bagian menambahkan jumlah transaksinya
	return true
}

func kembalikanBuku(data *arrayBuku, jumlahBuku int, transaksi *arrayTransaksi, jumlahTransaksi *int, idTransaksi int) bool {
	// mencari transaksi peminjaman buku berdasarkan idTransaksi. Jika ditemukan,
	// maka fungsi ini akan mengambalikan  jumlah buku yang dipinjam dan
	// transaksi pada peminjaman buku akan dihapus. Jika tidak ditemukan, maka nilai kembali adalah false
	for i := 0; i < *jumlahTransaksi; i++ {
		if transaksi[i].id != idTransaksi {
			continue // jika idtransaksi tidak sama dengan idtransaksi yang kita cari maka akan dilanjutkan hingga menemukan apa yang dicari
		}
		// ini bagian mencari indeks buku yang dipinjam berdasarkan idbuku pada transaksi peminjaman buku. Jika tidak ditemukan, fungsi akan mengembalikan nilai false.
		idxBuku := indeksBuku(data, jumlahBuku, transaksi[i].idbuku)
		if idxBuku == -1 {
			return false
		}
		data[idxBuku].jumlahBuku += transaksi[i].jumlah // ini bagian mengembalikan jumlah buku yang dipinjam
		// ini bagian menghapus transaksi pada peminjaman buku dari array transaksi dengan cara menggeser elemen-elemen setelah transaksi yang dihapus ke kiri.
		for j := i; j < *jumlahTransaksi-1; j++ {
			transaksi[j] = transaksi[j+1]
		}
		*jumlahTransaksi--
		transaksi[*jumlahTransaksi] = TransaksiPeminjaman{} // ini bagian menghapus transaksi pada peminjaman buku dari array transaksi dengan cara mengosongkan elemen terakhir pada array transaksi.
		return true
	}
	return false
}

func tampilkanBuku(data *arrayBuku, indeks []int) {
	// yah taulah ini buat nampilin data buku
	if len(indeks) == 0 {
		fmt.Println("Data tidak ditemukan.")
		return
	}
	fmt.Println("+------+---------------------------+----------------------+--------+------------+")
	fmt.Printf("| %-4s | %-25s | %-20s | %-6s | %-10s |\n", "ID", "Judul", "Pengarang", "Jumlah", "Tanggal")
	fmt.Println("+------+---------------------------+----------------------+--------+------------+")
	for _, i := range indeks {
		buku := data[i]
		fmt.Printf("| %-4s | %-25s | %-20s | %-6d | %-10s |\n",
			buku.idbuku, buku.judulBuku, buku.pengarang, buku.jumlahBuku,
			buku.tanggal.Format("2006-01-02"))
	}
	fmt.Println("+------+---------------------------+----------------------+--------+------------+")
}

func tampilMenu() {
	fmt.Println("\n+==============================================+")
	fmt.Println("|       SISTEM PEMINJAMAN BUKU PERPUSTAKAAN    |")
	fmt.Println("+==============================================+")
	fmt.Println("|  1. Tampilkan Buku                           |")
	fmt.Println("|  2. Daftar Peminjaman                        |")
	fmt.Println("|  3. Pinjam Buku                              |")
	fmt.Println("|  4. Kembalikan Buku                          |")
	fmt.Println("|  0. Keluar                                   |")
	fmt.Println("+==============================================+")
}

func bacaBaris(scanner *bufio.Scanner, prompt string) (string, bool) {
	fmt.Print(prompt)
	if !scanner.Scan() {
		return "", false
	}
	return strings.TrimSpace(scanner.Text()), true
}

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

func main() {
	data, jumlah := dataAwal()
	var transaksi arrayTransaksi
	jumlahTransaksi := 0
	scanner := bufio.NewScanner(os.Stdin)

	for {
		tampilMenu()

		pilihan, lanjut := bacaBaris(scanner, "Pilih menu: ")
		if !lanjut {
			return
		}
		switch pilihan {
		case "1":
			indeks := make([]int, jumlah)
			for i := range indeks {
				indeks[i] = i
			}
			tampilkanBuku(&data, indeks)
		case "2":
			tampilkanPeminjaman(&transaksi, jumlahTransaksi)
		case "3":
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
		case "4":
			id, lanjut := bacaBilangan(scanner, "ID transaksi peminjaman: ")
			if !lanjut {
				return
			}
			if id == 0 || !kembalikanBuku(&data, jumlah, &transaksi, &jumlahTransaksi, id) {
				fmt.Println("Transaksi tidak ditemukan atau buku tidak tersedia.")
			} else {
				fmt.Println("Buku berhasil dikembalikan dan stok diperbarui.")
			}
		case "0":
			return
		default:
			fmt.Println("Pilihan menu tidak valid.")
		}
	}
}
