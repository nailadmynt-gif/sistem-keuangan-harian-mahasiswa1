package main

import "fmt"

type Transaksi struct {
	Tanggal    string
	Keterangan string
	Jenis      string
	Nominal    float64
}

var daftarTransaksi []Transaksi

var namaMahasiswa string
var saldoAwal float64
var saldoAkhir float64
var totalPemasukan float64
var totalPengeluaran float64

func tambahPemasukan() {
	var tanggal, keterangan string
	var nominal float64

	fmt.Println("\n=== TAMBAH PEMASUKAN ===")

	fmt.Print("Masukkan tanggal: ")
	fmt.Scan(&tanggal)

	fmt.Print("Masukkan keterangan: ")
	fmt.Scan(&keterangan)

	fmt.Print("Masukkan nominal: Rp ")
	fmt.Scan(&nominal)

	if nominal <= 0 {
		fmt.Println("Nominal harus lebih besar dari 0!")
	} else {
		transaksi := Transaksi{
			Tanggal:    tanggal,
			Keterangan: keterangan,
			Jenis:      "Pemasukan",
			Nominal:    nominal,
		}

		daftarTransaksi = append(daftarTransaksi, transaksi)
		totalPemasukan += nominal
		saldoAkhir += nominal

		fmt.Println("Pemasukan berhasil ditambahkan!")
	}
}

func tambahPengeluaran() {
	var tanggal, keterangan string
	var nominal float64

	fmt.Println("\n=== TAMBAH PENGELUARAN ===")

	fmt.Print("Masukkan tanggal: ")
	fmt.Scan(&tanggal)

	fmt.Print("Masukkan keterangan: ")
	fmt.Scan(&keterangan)

	fmt.Print("Masukkan nominal: Rp ")
	fmt.Scan(&nominal)

	if nominal <= 0 {
		fmt.Println("Nominal harus lebih besar dari 0!")
	} else if nominal > saldoAkhir {
		fmt.Println("Saldo tidak mencukupi!")
	} else {
		transaksi := Transaksi{
			Tanggal:    tanggal,
			Keterangan: keterangan,
			Jenis:      "Pengeluaran",
			Nominal:    nominal,
		}

		daftarTransaksi = append(daftarTransaksi, transaksi)
		totalPengeluaran += nominal
		saldoAkhir -= nominal

		fmt.Println("Pengeluaran berhasil ditambahkan!")
	}
}

func tampilkanTotalPemasukan() {
	fmt.Println("\n=== TOTAL PEMASUKAN ===")
	fmt.Printf("Total pemasukan: Rp %.2f\n", totalPemasukan)
}

func tampilkanTotalPengeluaran() {
	fmt.Println("\n=== TOTAL PENGELUARAN ===")
	fmt.Printf("Total pengeluaran: Rp %.2f\n", totalPengeluaran)
}

func cekSaldo() {
	fmt.Println("\n=== SALDO AKHIR ===")
	fmt.Printf("Saldo awal  : Rp %.2f\n", saldoAwal)
	fmt.Printf("Pemasukan   : Rp %.2f\n", totalPemasukan)
	fmt.Printf("Pengeluaran : Rp %.2f\n", totalPengeluaran)
	fmt.Printf("Saldo akhir : Rp %.2f\n", saldoAkhir)
}

func tampilkanRiwayat() {
	fmt.Println("\n=== RIWAYAT TRANSAKSI ===")

	if len(daftarTransaksi) == 0 {
		fmt.Println("Belum ada transaksi.")
	} else {
		for i, transaksi := range daftarTransaksi {
			fmt.Printf("\nTransaksi ke-%d\n", i+1)
			fmt.Println("Tanggal    :", transaksi.Tanggal)
			fmt.Println("Keterangan :", transaksi.Keterangan)
			fmt.Println("Jenis      :", transaksi.Jenis)
			fmt.Printf("Nominal    : Rp %.2f\n", transaksi.Nominal)
		}
	}
}

func tampilkanRingkasan() {
	fmt.Println("\n=== RINGKASAN KEUANGAN ===")
	fmt.Println("Nama mahasiswa :", namaMahasiswa)
	fmt.Printf("Saldo awal      : Rp %.2f\n", saldoAwal)
	fmt.Printf("Total pemasukan : Rp %.2f\n", totalPemasukan)
	fmt.Printf("Total pengeluaran: Rp %.2f\n", totalPengeluaran)
	fmt.Printf("Saldo akhir     : Rp %.2f\n", saldoAkhir)
	fmt.Println("Jumlah transaksi:", len(daftarTransaksi))
}

func tampilkanMenu() {
	fmt.Println("\n====================================")
	fmt.Println("   SISTEM KEUANGAN HARIAN MAHASISWA")
	fmt.Println("====================================")
	fmt.Println("1. Tambah Pemasukan")
	fmt.Println("2. Tambah Pengeluaran")
	fmt.Println("3. Total Pemasukan")
	fmt.Println("4. Total Pengeluaran")
	fmt.Println("5. Cek Saldo Akhir")
	fmt.Println("6. Riwayat Transaksi")
	fmt.Println("7. Ringkasan Keuangan")
	fmt.Println("0. Keluar")
	fmt.Println("====================================")
	fmt.Print("Pilih menu: ")
}

func main() {
	var pilihan int

	fmt.Println("=== SISTEM KEUANGAN HARIAN MAHASISWA ===")

	fmt.Print("Masukkan nama mahasiswa: ")
	fmt.Scan(&namaMahasiswa)

	fmt.Print("Masukkan saldo awal: Rp ")
	fmt.Scan(&saldoAwal)

	for saldoAwal < 0 {
		fmt.Println("Saldo awal tidak boleh negatif!")
		fmt.Print("Masukkan saldo awal kembali: Rp ")
		fmt.Scan(&saldoAwal)
	}

	saldoAkhir = saldoAwal

	for {
		tampilkanMenu()
		fmt.Scan(&pilihan)

		switch pilihan {
		case 1:
			tambahPemasukan()
		case 2:
			tambahPengeluaran()
		case 3:
			tampilkanTotalPemasukan()
		case 4:
			tampilkanTotalPengeluaran()
		case 5:
			cekSaldo()
		case 6:
			tampilkanRiwayat()
		case 7:
			tampilkanRingkasan()
		case 0:
			fmt.Println("\nTerima kasih telah menggunakan program!")
			return
		default:
			fmt.Println("Pilihan tidak valid! Silakan pilih menu 0-7.")
		}
	}
}