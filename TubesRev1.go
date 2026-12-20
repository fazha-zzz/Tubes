// Tugas Besar Alpro - Studi Kasus 8: Manajemen Peminjaman Buku Perpustakaan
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

// Struktur buat nampung data satu buku
type Peminjaman struct {
	idbuku     string
	judulBuku  string
	jumlahBuku int
	pengarang  string
	tanggal    time.Time
}

// Struktur buat nyatet transaksi kalau ada yang minjam
type TransaksiPeminjaman struct {
	id       int
	idbuku   string
	peminjam string
	jumlah   int
	tanggal  time.Time
}

// Alias array statis biar gak ribet nulis panjang terus
type arrayTransaksi [NMAX]TransaksiPeminjaman
type arrayBuku [NMAX]Peminjaman
type arrayIndeks [NMAX]int

// bersihkanLayar: buat bersihin terminal CLI
// I.S. : Layar masih penuh tampilan menu atau output sebelumnya
// F.S. : Layar jadi kosong dan kursor balik ke pojok kiri atas
func bersihkanLayar() {
	fmt.Print("\033[H\033[2J")
}

// tungguEnter: nahan program dulu biar user sempat baca hasil
// I.S. : Pesan hasil (berhasil/gagal) lagi ditampilin di layar
// F.S. : User udah nekan ENTER dan program siap lanjut ke menu berikutnya
func tungguEnter(scanner *bufio.Scanner) {
	fmt.Print("\nTekan ENTER buat lanjut...")
	scanner.Scan()
}

// dataAwal: nyiapin data buku dummy biar demo gak mulai dari nol
// I.S. : Program baru mulai, array buku belum diisi apa-apa
// F.S. : Balikin array isi 4 buku awal beserta jumlah bukunya (4)
func dataAwal() (arrayBuku, int) {
	var data arrayBuku
	data[0] = Peminjaman{"001", "Anak Kecil", 20, "Joko", time.Now()}
	data[1] = Peminjaman{"002", "Laskar Pelangi", 12, "Andrea Hirata", time.Now()}
	data[2] = Peminjaman{"003", "Bumi", 8, "Tere Liye", time.Now()}
	data[3] = Peminjaman{"004", "Bulan", 8, "andi", time.Now()}
	return data, 4
}

// indeksBuku: nyari posisi buku di array pakai ID (sequential search)
// I.S. : Data buku dan jumlahnya udah ada, ID yang mau dicari udah diinput
// F.S. : Balikin indeks posisi bukunya kalau ketemu, kalau gak ada balikin -1
func indeksBuku(data *arrayBuku, jumlah int, id string) int {
	for i := 0; i < jumlah; i++ {
		// Bandingin ID tanpa peduli huruf besar/kecil, spasi inputnya dirapihin dulu
		if strings.EqualFold(data[i].idbuku, strings.TrimSpace(id)) {
			return i
		}
	}
	return -1
}

// pinjamanBuku: proses peminjaman buku baru
// I.S. : Data buku, array transaksi, jumlah transaksi, ID buku, nama peminjam,
//        dan jumlah pinjam udah diisi dari input user
// F.S. : Kalau syaratnya aman, nambah 1 transaksi baru, stok buku ngurang,
//        jumlah transaksi nambah, terus balikin true.
//        Kalau gagal (ID salah, stok kurang, nama kosong, array penuh),
//        data gak berubah dan balikin false.
func pinjamanBuku(data *arrayBuku, jumlahBuku int, transaksi *arrayTransaksi, jumlahTransaksi *int, id, peminjam string, jumlah int) bool {
	// Cari dulu bukunya ada atau nggak
	idx := indeksBuku(data, jumlahBuku, id)

	// Cek semua syarat gagal sekaligus
	if idx == -1 || *jumlahTransaksi >= NMAX || jumlah <= 0 ||
		strings.TrimSpace(peminjam) == "" || data[idx].jumlahBuku < jumlah {
		return false
	}

	// Bikin ID transaksi baru: cari ID paling gede yang pernah ada, terus +1
	idTransaksi := 1
	for i := 0; i < *jumlahTransaksi; i++ {
		if transaksi[i].id >= idTransaksi {
			idTransaksi = transaksi[i].id + 1
		}
	}

	// Simpan transaksi di slot paling belakang, lalu stok buku dikurangi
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

// kembalikanBuku: proses pengembalian buku berdasarkan ID transaksi
// I.S. : Array transaksi aktif dan ID transaksi yang mau dikembaliin udah siap
// F.S. : Kalau transaksinya ketemu, stok buku nambah lagi, transaksi digeser/dihapus,
//        jumlah transaksi ngurang 1, terus balikin true.
//        Kalau ID transaksinya gak ada, balikin false.
func kembalikanBuku(data *arrayBuku, jumlahBuku int, transaksi *arrayTransaksi, jumlahTransaksi *int, idTransaksi int) bool {
	for i := 0; i < *jumlahTransaksi; i++ {
		// Skip kalau ID-nya beda
		if transaksi[i].id != idTransaksi {
			continue
		}

		// Cari buku yang dipinjam di transaksi ini
		idxBuku := indeksBuku(data, jumlahBuku, transaksi[i].idbuku)
		if idxBuku == -1 {
			return false
		}

		// Balikin stok bukunya
		data[idxBuku].jumlahBuku += transaksi[i].jumlah

		// Hapus transaksi dengan cara geser elemen kiri
		for j := i; j < *jumlahTransaksi-1; j++ {
			transaksi[j] = transaksi[j+1]
		}
		(*jumlahTransaksi)--
		transaksi[*jumlahTransaksi] = TransaksiPeminjaman{} // kosongin slot terakhir
		return true
	}
	return false
}

// tampilkanBuku: nampilin tabel buku sesuai daftar indeks
// I.S. : Array buku dan daftar indeks yang mau ditampilin udah disiapin
// F.S. : Tabel buku muncul di layar (atau pesan "Data tidak ditemukan" kalau kosong)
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

// tampilMenu: nampilin menu utama
// I.S. : -
// F.S. : Menu utama sistem muncul di layar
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

// bacaBaris: baca 1 baris ketikan user
// I.S. : Scanner siap, prompt udah ditentuin
// F.S. : Balikin teks input yang udah dibuang spasi tepinya + status true,
//        atau string kosong + false kalau input habis
func bacaBaris(scanner *bufio.Scanner, prompt string) (string, bool) {
	fmt.Print(prompt)
	if !scanner.Scan() {
		return "", false
	}
	return strings.TrimSpace(scanner.Text()), true
}

// bacaBilangan: baca angka bulat >= 0, diulang terus kalau salah input
// I.S. : Scanner siap, prompt udah ditentuin
// F.S. : Balikin angka bulat valid >= 0 + true, atau 0 + false kalau input habis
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

// tampilkanPeminjaman: nampilin tabel daftar transaksi yang lagi aktif
// I.S. : Array transaksi dan jumlah transaksi aktif udah siap
// F.S. : Tabel peminjaman muncul di layar (atau pesan kosong kalau belum ada)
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

// main: program utama, jalanin menu terus-terusan sampai user milih keluar
// I.S. : Program baru mulai, data awal belum dimuat ke array utama
// F.S. : Semua menu diproses sampai user pilih 0 atau input habis (EOF)
func main() {
	data, jumlah := dataAwal()
	var transaksi arrayTransaksi
	var daftarIndeks arrayIndeks
	jumlahTransaksi := 0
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
			// Isi daftar indeks 0..jumlah-1, terus tampilin semua buku
			for i := 0; i < jumlah; i++ {
				daftarIndeks[i] = i
			}
			bersihkanLayar()
			tampilkanBuku(&data, &daftarIndeks, jumlah)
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
				fmt.Println("Peminjaman gagal. Cek lagi ID, stok, jumlah, atau nama peminjamnya.")
			}
			tungguEnter(scanner)

		case "4":
			bersihkanLayar()
			id, lanjut := bacaBilangan(scanner, "ID transaksi peminjaman: ")
			if !lanjut {
				return
			}

			if id == 0 || !kembalikanBuku(&data, jumlah, &transaksi, &jumlahTransaksi, id) {
				fmt.Println("Transaksi tidak ditemukan atau bukunya bermasalah.")
			} else {
				fmt.Println("Buku berhasil dikembalikan, stok udah diperbarui.")
			}
			tungguEnter(scanner)

		case "0":
			bersihkanLayar()
			fmt.Println("Makasih udah pakai sistem perpustakaan ini.")
			return

		default:
			bersihkanLayar()
			fmt.Println("Pilihan menu tidak valid.")
			tungguEnter(scanner)
		}
	}
}