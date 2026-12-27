// Tubes Alpro - Kasus 8: Perpustakaan
package main

import (
	"bufio"
	"fmt"
	"os"
	"time"
)

const NMAX = 100

const (
	wrnReset  = "\033[0m"
	wrnHijau  = "\033[32m"
	wrnMerah  = "\033[31m"
	wrnKuning = "\033[33m"
	wrnCyan   = "\033[36m"
)

// cetakan 1 buku
type Buku struct {
	kode      string
	judul     string
	pengarang string
	stok      int
	status    string
	tgl       time.Time
}

// cetakan transaksi pinjam
type Pinjam struct {
	no       int
	kode     string
	peminjam string
	jml      int
	lama     int
	tgl      time.Time
}

type arrBuku [NMAX]Buku
type arrPinjam [NMAX]Pinjam

// +++ Fungsi bantu yang dibuat manual (untuk mengikuti aturan package yang ada di pdf) +++

// hapusSpasi: buang spasi di ujung string
// IS : string mungkin ada spasi kiri-kanan
// FS : string bersih tanpa spasi tepi
func hapusSpasi(s string) string {
	m := 0
	for m < len(s) && s[m] == ' ' {
		m++
	}
	a := len(s)
	for a > m && s[a-1] == ' ' {
		a--
	}
	return s[m:a]
}

// kecilHuruf: ubah 1 huruf besar jadi kecil
// IS : byte karakter apa aja
// FS : huruf A-Z jadi a-z, lainnya tetap
func kecilHuruf(c byte) byte {
	if c >= 'A' && c <= 'Z' {
		return c + 32
	}
	return c
}

// samaNoCase: bandingin 2 string tanpa peduli besar-kecil
func samaNoCase(a, b string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := 0; i < len(a); i++ {
		if kecilHuruf(a[i]) != kecilHuruf(b[i]) {
			return false
		}
	}
	return true
}

// keKecil: ubah semua string jadi huruf kecil
// IS : string apa aja siap
// FS : string baru huruf kecil semua
func keKecil(s string) string {
	b := []byte(s)
	for i := 0; i < len(b); i++ {
		b[i] = kecilHuruf(b[i])
	}
	return string(b)
}

// strKeInt: konversi string angka ke int manual
// return (nilai, ok) -> ok=false kalau bukan angka
func strKeInt(s string) (int, bool) {
	if len(s) == 0 {
		return 0, false
	}
	hasil := 0
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return 0, false
		}
		hasil = hasil*10 + int(s[i]-'0')
	}
	return hasil, true
}

// +++ Func Kegunaan +++

// bersih: clear terminal biar ga numpuk
func bersih() {
	fmt.Print("\033[H\033[2J")
}

// tunggu: pause sampai user tekan enter
// IS : output hasil lagi tampil di layar
// FS : user udah tekan ENTER, program lanjut
func tunggu(sc *bufio.Scanner) {
	fmt.Print("\nTekan ENTER buat lanjut...")
	sc.Scan()
}

// +++ Data Yang Ada / Data Awal +++

// bukuAwal: isi data dummy biar demo cepat
// IS : program baru mulai
// FS : return array isi 4 buku + jumlah 4
func bukuAwal() (arrBuku, int) {
	var d arrBuku
	d[0] = Buku{"001", "Anak Kecil", "Joko", 20, "Tersedia", time.Now()}
	d[1] = Buku{"002", "Laskar Pelangi", "Andrea Hirata", 12, "Tersedia", time.Now()}
	d[2] = Buku{"003", "Bumi", "Tere Liye", 8, "Tersedia", time.Now()}
	d[3] = Buku{"004", "Bulan", "andi", 8, "Tersedia", time.Now()}
	return d, 4
}

// +++ Search (cari) dan Sort (mengurutkan) +++

// cariKode: sequential search by kode buku
// IS : array buku + kode yang dicari siap
// FS : return indeks kalau ketemu, -1 kalau ga ada
func cariKode(rak *arrBuku, n int, kode string) int {
	for i := 0; i < n; i++ {
		if samaNoCase(hapusSpasi(rak[i].kode), hapusSpasi(kode)) {
			return i
		}
	}
	return -1
}

// cariPengarang: tampilkan semua buku by pengarang (sequential)
// IS : array buku + nama pengarang siap
// FS : buku yang cocok ditampilin, atau pesan ga ketemu
func cariPengarang(rak *arrBuku, n int, png string) {
	ketemu := false
	fmt.Println(wrnKuning + "Hasil cari pengarang: " + png + wrnReset)
	for i := 0; i < n; i++ {
		if samaNoCase(hapusSpasi(rak[i].pengarang), hapusSpasi(png)) {
			fmt.Printf("- %s | %s | %s | stok %d | %s\n",
				rak[i].kode, rak[i].judul, rak[i].pengarang, rak[i].stok, rak[i].status)
			ketemu = true
		}
	}
	if !ketemu {
		fmt.Println(wrnMerah + "Buku pengarang itu ga ada." + wrnReset)
	}
}

// sortJdlSel: selection sort by judul
// naik=true ascending, false descending
// IS : array buku siap disortir
// FS : array urut judul naik/turun
func sortJdlSel(rak *arrBuku, n int, naik bool) {
	for i := 0; i < n-1; i++ {
		idx := i
		for j := i + 1; j < n; j++ {
			if naik {
				if keKecil(rak[j].judul) < keKecil(rak[idx].judul) {
					idx = j
				}
			} else {
				if keKecil(rak[j].judul) > keKecil(rak[idx].judul) {
					idx = j
				}
			}
		}
		// tukar posisi elemen pakai variabel bantu
		tmp := rak[i]
		rak[i] = rak[idx]
		rak[idx] = tmp
	}
}

// sortPngIns: insertion sort by pengarang
// IS : array buku siap disortir
// FS : array urut pengarang naik/turun
func sortPngIns(rak *arrBuku, n int, naik bool) {
	for i := 1; i < n; i++ {
		kunci := rak[i]
		j := i - 1
		for j >= 0 && ((naik && keKecil(rak[j].pengarang) > keKecil(kunci.pengarang)) ||
			(!naik && keKecil(rak[j].pengarang) < keKecil(kunci.pengarang))) {
			rak[j+1] = rak[j]
			j--
		}
		rak[j+1] = kunci
	}
}

// cariJdlBin: binary search by judul
// SYARAT: data HARUS udah urut naik berdasarkan judul
// IS : array buku udah urut judul naik
// FS : return indeks kalau ketemu, -1 kalau ga ada
func cariJdlBin(rak *arrBuku, n int, judul string) int {
	kiri := 0
	kanan := n - 1
	target := keKecil(hapusSpasi(judul))
	for kiri <= kanan {
		tengah := kiri + (kanan-kiri)/2
		jdTengah := keKecil(hapusSpasi(rak[tengah].judul))
		if jdTengah == target {
			return tengah
		}
		if jdTengah < target {
			kiri = tengah + 1
		} else {
			kanan = tengah - 1
		}
	}
	return -1
}

// +++ CRUD  (tambah, tampilkan, edit, hapus) Buku +++

// tambah: tambah buku baru
// IS : data buku baru siap diinput
// FS : kalau valid, buku masuk array, n++, return true
func tambah(rak *arrBuku, n *int, kode, jdl, png string, stok int) bool {
	if *n >= NMAX || hapusSpasi(kode) == "" || hapusSpasi(jdl) == "" || stok <= 0 {
		return false
	}
	if cariKode(rak, *n, kode) != -1 {
		return false // kode udah ada
	}
	rak[*n] = Buku{hapusSpasi(kode), hapusSpasi(jdl), hapusSpasi(png), stok, "Tersedia", time.Now()}
	(*n)++
	return true
}

// edit: ubah data buku by kode
// IS : kode buku + data baru siap
// FS : kalau kode ketemu, data diupdate, return true
func edit(rak *arrBuku, n int, kode, jdlBaru, pngBaru string, stokBaru int) bool {
	idx := cariKode(rak, n, kode)
	if idx == -1 || stokBaru < 0 {
		return false
	}
	if hapusSpasi(jdlBaru) != "" {
		rak[idx].judul = hapusSpasi(jdlBaru)
	}
	if hapusSpasi(pngBaru) != "" {
		rak[idx].pengarang = hapusSpasi(pngBaru)
	}
	rak[idx].stok = stokBaru
	if rak[idx].stok > 0 {
		rak[idx].status = "Tersedia"
	} else {
		rak[idx].status = "Dipinjam"
	}
	return true
}

// hapus: hapus buku by kode
// IS : kode yang mau dihapus siap
// FS : kalau ga lg dipinjam, elemen geser kiri, n--, return true
func hapus(rak *arrBuku, n *int, kode string, daftar *arrPinjam, nP int) bool {
	idx := cariKode(rak, *n, kode)
	if idx == -1 {
		return false
	}
	// cek buku lg dipinjam ga
	for i := 0; i < nP; i++ {
		if samaNoCase(hapusSpasi(daftar[i].kode), hapusSpasi(kode)) {
			return false
		}
	}
	for j := idx; j < *n-1; j++ {
		rak[j] = rak[j+1]
	}
	(*n)--
	rak[*n] = Buku{}
	return true
}

// +++ transaksi +++

// geserHapus: hapus transaksi di posisi pos, geser elemen setelahnya ke kiri
// IS : posisi valid
// FS : elemen bergeser, nP--, slot terakhir dikosongin
func geserHapus(daftar *arrPinjam, nP *int, pos int) {
	for j := pos; j < *nP-1; j++ {
		daftar[j] = daftar[j+1]
	}
	(*nP)--
	daftar[*nP] = Pinjam{}
}

// hitungDenda: hitung denda telat (Rp1000/hari)
// IS : tanggal pinjam + batas hari ada
// FS : return nominal denda
func hitungDenda(tgl time.Time, lama int) int {
	hari := int(time.Since(tgl).Hours() / 24)
	if hari < 1 {
		hari = 0
	}
	telat := hari - lama
	if telat < 0 {
		telat = 0
	}
	return telat * 1000
}

// pinjamBuku: proses pinjam
// IS : input user siap (kode, peminjam, jml, lama)
// FS : kalau valid, transaksi masuk, stok kurang, status updated, return true
func pinjamBuku(rak *arrBuku, nB int, daftar *arrPinjam, nP *int, kode, peminjam string, jml, lama int) bool {
	idx := cariKode(rak, nB, kode)
	if idx == -1 || *nP >= NMAX || jml <= 0 || lama < 1 || lama > 7 ||
		hapusSpasi(peminjam) == "" || rak[idx].stok < jml {
		return false
	}
	// bikin no transaksi baru = max + 1
	no := 1
	for i := 0; i < *nP; i++ {
		if daftar[i].no >= no {
			no = daftar[i].no + 1
		}
	}
	daftar[*nP] = Pinjam{no, rak[idx].kode, hapusSpasi(peminjam), jml, lama, time.Now()}
	rak[idx].stok -= jml
	if rak[idx].stok == 0 {
		rak[idx].status = "Dipinjam"
	} else {
		rak[idx].status = "Tersedia"
	}
	(*nP)++
	return true
}

// kembaliBuku: proses kembalikan buku by no transaksi
// IS : no transaksi siap
// FS : kalau ketemu, stok balik, transaksi dihapus, return (true, denda)
func kembaliBuku(rak *arrBuku, nB int, daftar *arrPinjam, nP *int, no int) (bool, int) {
	for i := 0; i < *nP; i++ {
		if daftar[i].no != no {
			continue
		}
		idx := cariKode(rak, nB, daftar[i].kode)
		if idx == -1 {
			return false, 0
		}
		rak[idx].stok += daftar[i].jml
		rak[idx].status = "Tersedia"
		d := hitungDenda(daftar[i].tgl, daftar[i].lama)
		geserHapus(daftar, nP, i)
		return true, d
	}
	return false, 0
}

// +++ tampilan output awal saat menjalankan sistem + hiasannya bagaimana +++

// tampilBuku: tampilkan tabel semua buku
// IS : array buku + jumlah siap
// FS : tabel muncul di layar
func tampilBuku(rak *arrBuku, n int) {
	if n == 0 {
		fmt.Println("Data kosong.")
		return
	}
	fmt.Println(wrnCyan + "+------+---------------------------+----------------------+--------+------------+------------+" + wrnReset)
	fmt.Printf("| %-4s | %-25s | %-20s | %-6s | %-10s | %-10s |\n", "Kode", "Judul", "Pengarang", "Stok", "Status", "Tgl")
	fmt.Println(wrnCyan + "+------+---------------------------+----------------------+--------+------------+------------+" + wrnReset)
	for i := 0; i < n; i++ {
		b := rak[i]
		fmt.Printf("| %-4s | %-25s | %-20s | %-6d | %-10s | %-10s |\n",
			b.kode, b.judul, b.pengarang, b.stok, b.status, b.tgl.Format("2006-01-02"))
	}
	fmt.Println(wrnCyan + "+------+---------------------------+----------------------+--------+------------+------------+" + wrnReset)
}

// tampilSatu: tampilkan 1 buku
// IS : data 1 buku siap ditampilkan
// FS : info buku muncul di layar
func tampilSatu(b Buku) {
	fmt.Printf(wrnHijau+"Ketemu: %s | %s | %s | stok %d | %s\n"+wrnReset,
		b.kode, b.judul, b.pengarang, b.stok, b.status)
}

// menu: tampilkan menu utama
// IS : -
// FS : menu utama tampil di layar
func menu() {
	fmt.Println(wrnCyan + "\n+==============================================+" + wrnReset)
	fmt.Println(wrnCyan + "|       SISTEM PEMINJAMAN BUKU PERPUSTAKAAN    |" + wrnReset)
	fmt.Println(wrnCyan + "+==============================================+" + wrnReset)
	fmt.Println("|  1. Tampilkan Buku                           |")
	fmt.Println("|  2. Tambah Buku                              |")
	fmt.Println("|  3. Edit Buku                                |")
	fmt.Println("|  4. Hapus Buku                               |")
	fmt.Println("|  5. Cari Buku                                |")
	fmt.Println("|  6. Urutkan Buku                             |")
	fmt.Println("|  7. Pinjam Buku                              |")
	fmt.Println("|  8. Kembalikan Buku                          |")
	fmt.Println("|  9. Daftar Peminjaman                        |")
	fmt.Println("|  0. Keluar                                   |")
	fmt.Println(wrnCyan + "+==============================================+" + wrnReset)
}

// tampilPinjam: tabel daftar pinjam aktif
func tampilPinjam(daftar *arrPinjam, n int) {
	if n == 0 {
		fmt.Println("Belum ada peminjaman.")
		return
	}
	fmt.Println(wrnCyan + "+------+-------+---------------------------+--------+-------+------------+" + wrnReset)
	fmt.Printf("| %-4s | %-5s | %-25s | %-6s | %-5s | %-10s |\n", "No", "Kode", "Peminjam", "Qty", "Lama", "Tgl")
	fmt.Println(wrnCyan + "+------+-------+---------------------------+--------+-------+------------+" + wrnReset)
	for i := 0; i < n; i++ {
		t := daftar[i]
		fmt.Printf("| %-4d | %-5s | %-25s | %-6d | %-5d | %-10s |\n",
			t.no, t.kode, t.peminjam, t.jml, t.lama, t.tgl.Format("2006-01-02"))
	}
	fmt.Println(wrnCyan + "+------+-------+---------------------------+--------+-------+------------+" + wrnReset)
}

// +++ Input dari User / Keyboard +++

// inputStr: baca 1 baris teks
// IS : scanner + prompt siap
// FS : return (teks bersih, true) atau ("", false) kalau EOF
func inputStr(sc *bufio.Scanner, prompt string) (string, bool) {
	fmt.Print(prompt)
	if !sc.Scan() {
		return "", false
	}
	return hapusSpasi(sc.Text()), true
}

// inputInt: baca angka bulat >= 0, diulang kalau salah
// IS : scanner + prompt siap
// FS : return (angka valid, true) atau (0, false) kalau EOF
func inputInt(sc *bufio.Scanner, prompt string) (int, bool) {
	for {
		teks, ok := inputStr(sc, prompt)
		if !ok {
			return 0, false
		}
		val, valid := strKeInt(teks)
		if valid {
			return val, true
		}
		fmt.Println(wrnMerah + "Harus angka bulat >= 0!" + wrnReset)
	}
}

// +++ program utama (main) +++

// main: program utama
// IS : program baru mulai
// FS : semua menu diproses sampai pilih 0 / EOF
func main() {
	buku, nB := bukuAwal()
	var pinjam arrPinjam
	nP := 0
	sc := bufio.NewScanner(os.Stdin)

	for {
		bersih()
		menu()

		pilih, ok := inputStr(sc, "Pilih menu: ")
		if !ok {
			return
		}

		switch pilih {
		case "1":
			bersih()
			tampilBuku(&buku, nB)
			tunggu(sc)

		case "2":
			bersih()
			if nB >= NMAX {
				fmt.Println(wrnMerah + "Array penuh! Udah 100 buku." + wrnReset)
				tunggu(sc)
				continue
			}
			kode, ok := inputStr(sc, "Kode buku baru: ")
			if !ok {
				return
			}
			jdl, ok := inputStr(sc, "Judul: ")
			if !ok {
				return
			}
			png, ok := inputStr(sc, "Pengarang: ")
			if !ok {
				return
			}
			stok, ok := inputInt(sc, "Stok: ")
			if !ok {
				return
			}
			if tambah(&buku, &nB, kode, jdl, png, stok) {
				fmt.Println(wrnHijau + "Buku berhasil ditambah." + wrnReset)
			} else {
				fmt.Println(wrnMerah + "Gagal. Cek kode unik/stok/array penuh." + wrnReset)
			}
			tunggu(sc)

		case "3":
			bersih()
			kode, ok := inputStr(sc, "Kode yang mau diedit: ")
			if !ok {
				return
			}
			jdlBaru, ok := inputStr(sc, "Judul baru (kosong=skip): ")
			if !ok {
				return
			}
			pngBaru, ok := inputStr(sc, "Pengarang baru (kosong=skip): ")
			if !ok {
				return
			}
			stokBaru, ok := inputInt(sc, "Stok baru: ")
			if !ok {
				return
			}
			if edit(&buku, nB, kode, jdlBaru, pngBaru, stokBaru) {
				fmt.Println(wrnHijau + "Buku berhasil diedit." + wrnReset)
			} else {
				fmt.Println(wrnMerah + "Gagal edit. Kode ga ketemu." + wrnReset)
			}
			tunggu(sc)

		case "4":
			bersih()
			kode, ok := inputStr(sc, "Kode yang mau dihapus: ")
			if !ok {
				return
			}
			if hapus(&buku, &nB, kode, &pinjam, nP) {
				fmt.Println(wrnHijau + "Buku berhasil dihapus." + wrnReset)
			} else {
				fmt.Println(wrnMerah + "Gagal hapus. Kode ga ketemu / buku lg dipinjam." + wrnReset)
			}
			tunggu(sc)

		case "5":
			bersih()
			p, ok := inputStr(sc, "Cari (1=pengarang, 2=judul): ")
			if !ok {
				return
			}
			if p == "1" {
				png, ok := inputStr(sc, "Nama pengarang: ")
				if !ok {
					return
				}
				cariPengarang(&buku, nB, png)
			} else if p == "2" {
				// binary search wajib data urut dulu
				sortJdlSel(&buku, nB, true)
				jdl, ok := inputStr(sc, "Judul: ")
				if !ok {
					return
				}
				idx := cariJdlBin(&buku, nB, jdl)
				if idx != -1 {
					tampilSatu(buku[idx])
				} else {
					fmt.Println(wrnMerah + "Buku judul itu ga ketemu." + wrnReset)
				}
			} else {
				fmt.Println(wrnMerah + "Pilihan ga valid." + wrnReset)
			}
			tunggu(sc)

		case "6":
			bersih()
			p, ok := inputStr(sc, "Sortir (1=SelJdlNaik, 2=SelJdlTurun, 3=InsPngNaik, 4=InsPngTurun): ")
			if !ok {
				return
			}
			if p == "1" {
				sortJdlSel(&buku, nB, true)
				fmt.Println(wrnHijau + "Sortir selection judul naik selesai." + wrnReset)
			} else if p == "2" {
				sortJdlSel(&buku, nB, false)
				fmt.Println(wrnHijau + "Sortir selection judul turun selesai." + wrnReset)
			} else if p == "3" {
				sortPngIns(&buku, nB, true)
				fmt.Println(wrnHijau + "Sortir insertion pengarang naik selesai." + wrnReset)
			} else if p == "4" {
				sortPngIns(&buku, nB, false)
				fmt.Println(wrnHijau + "Sortir insertion pengarang turun selesai." + wrnReset)
			} else {
				fmt.Println(wrnMerah + "Pilihan ga valid." + wrnReset)
				tunggu(sc)
				continue
			}
			tampilBuku(&buku, nB)
			tunggu(sc)

		case "7":
			bersih()
			kode, ok := inputStr(sc, "Kode buku: ")
			if !ok {
				return
			}
			peminjam, ok := inputStr(sc, "Nama peminjam: ")
			if !ok {
				return
			}
			jml, ok := inputInt(sc, "Jumlah pinjam: ")
			if !ok {
				return
			}
			lama, ok := inputInt(sc, "Lama pinjam (1-7 hari): ")
			if !ok {
				return
			}
			if pinjamBuku(&buku, nB, &pinjam, &nP, kode, peminjam, jml, lama) {
				fmt.Println(wrnHijau + "Pinjam berhasil." + wrnReset)
			} else {
				fmt.Println(wrnMerah + "Pinjam gagal. Cek kode/stok/lama(1-7)/nama." + wrnReset)
			}
			tunggu(sc)

		case "8":
			bersih()
			no, ok := inputInt(sc, "No transaksi: ")
			if !ok {
				return
			}
			if no == 0 {
				fmt.Println(wrnMerah + "No transaksi ga valid." + wrnReset)
			} else {
				ok2, denda := kembaliBuku(&buku, nB, &pinjam, &nP, no)
				if ok2 {
					fmt.Println(wrnHijau + "Buku dikembalikan, stok updated." + wrnReset)
					if denda > 0 {
						fmt.Printf(wrnKuning+"Denda telat: Rp%d\n"+wrnReset, denda)
					} else {
						fmt.Println(wrnHijau + "Tepat waktu, no denda." + wrnReset)
					}
				} else {
					fmt.Println(wrnMerah + "Transaksi ga ketemu." + wrnReset)
				}
			}
			tunggu(sc)

		case "9":
			bersih()
			tampilPinjam(&pinjam, nP)
			tunggu(sc)

		case "0":
			bersih()
			fmt.Println(wrnHijau + "Makasih, sampai jumpa!" + wrnReset)
			return

		default:
			bersih()
			fmt.Println(wrnMerah + "Menu ga valid." + wrnReset)
			tunggu(sc)
		}
	}
}
