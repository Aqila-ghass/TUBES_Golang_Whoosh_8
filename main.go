package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func readLine(reader *bufio.Reader) string {
	text, err := reader.ReadString('\n')
	if err != nil {
		return ""
	}
	return strings.TrimSpace(text)
}

func readInt(reader *bufio.Reader) int {
	for {
		val, err := strconv.Atoi(readLine(reader))
		if err == nil {
			return val
		}
		fmt.Print("Error: Masukkan angka bulat yang valid: ")
	}
}

func readFloat(reader *bufio.Reader) float64 {
	for {
		raw := strings.ReplaceAll(readLine(reader), ",", ".")
		val, err := strconv.ParseFloat(raw, 64)
		if err == nil {
			return val
		}
		fmt.Print("Error: Masukkan nominal angka yang valid: ")
	}
}

func main() {
	reader := bufio.NewReader(os.Stdin)

	var (
		namaPemesan, namaRute, namaKelas, inputMember, ulang string
		kodeRute, kodeKelas, jumlahTiket, totalTiketTerjual  int
		hargaSatuan, totalBayar, uangBayar, kembalian        float64
		totalPendapatan                                      float64
		isMember                                             bool
	)

	totalTiketTerjual = 0
	totalPendapatan = 0.0
	ulang = "y"

	for ulang == "y" || ulang == "Y" {
		fmt.Println("=== SISTEM PEMESANAN TIKET KERETA CEPAT WHOOSH ===")
		fmt.Println("Rute: 1. Halim - Padalarang | 2. Halim - Tegalluar | 3. Tegalluar - Halim")
		fmt.Println("Kelas: 1. Premium Economy | 2. Business Class | 3. First Class")

		fmt.Print("Masukkan Nama Pemesan: ")
		namaPemesan = readLine(reader)

		// Validasi Rute
		kodeRute = 0
		for kodeRute < 1 || kodeRute > 3 {
			fmt.Print("Pilih Kode Rute (1-3): ")
			kodeRute = readInt(reader)
			if kodeRute < 1 || kodeRute > 3 {
				fmt.Println("Error: Kode rute tidak valid. Silakan pilih 1, 2, atau 3.")
			}
		}

		// Validasi Kelas
		kodeKelas = 0
		for kodeKelas < 1 || kodeKelas > 3 {
			fmt.Print("Pilih Kode Kelas (1-3): ")
			kodeKelas = readInt(reader)
			if kodeKelas < 1 || kodeKelas > 3 {
				fmt.Println("Error: Kode kelas tidak valid. Silakan pilih 1, 2, atau 3.")
			}
		}

		// Penentuan Rute dan Harga Dasar
		if kodeRute == 1 {
			namaRute = "Halim - Padalarang"
			if kodeKelas == 1 {
				namaKelas = "Premium Economy"
				hargaSatuan = 200000.0
			} else if kodeKelas == 2 {
				namaKelas = "Business Class"
				hargaSatuan = 450000.0
			} else {
				namaKelas = "First Class"
				hargaSatuan = 600000.0
			}
		} else if kodeRute == 2 {
			namaRute = "Halim - Tegalluar"
			if kodeKelas == 1 {
				namaKelas = "Premium Economy"
				hargaSatuan = 250000.0
			} else if kodeKelas == 2 {
				namaKelas = "Business Class"
				hargaSatuan = 450000.0
			} else {
				namaKelas = "First Class"
				hargaSatuan = 600000.0
			}
		} else {
			namaRute = "Tegalluar - Halim"
			if kodeKelas == 1 {
				namaKelas = "Premium Economy"
				hargaSatuan = 250000.0
			} else if kodeKelas == 2 {
				namaKelas = "Business Class"
				hargaSatuan = 450000.0
			} else {
				namaKelas = "First Class"
				hargaSatuan = 600000.0
			}
		}

		// Validasi Jumlah Tiket
		jumlahTiket = 0
		for jumlahTiket < 1 || jumlahTiket > 5 {
			fmt.Print("Masukkan Jumlah Tiket (Maksimal 5): ")
			jumlahTiket = readInt(reader)
			if jumlahTiket < 1 || jumlahTiket > 5 {
				fmt.Println("Error: Jumlah tiket harus antara 1 sampai 5.")
			}
		}

		// Cek Status Member
		fmt.Print("Apakah memiliki kartu member Whoosh? (y/n): ")
		inputMember = readLine(reader)
		if inputMember == "y" || inputMember == "Y" {
			isMember = true
		} else {
			isMember = false
		}

		// Perhitungan Total Bayar
		totalBayar = hargaSatuan * float64(jumlahTiket)
		if isMember {
			totalBayar = totalBayar - (totalBayar * 0.10)
			fmt.Println("Selamat! Anda mendapatkan diskon member 10%.")
		}

		fmt.Printf("Total yang harus dibayar: Rp %.2f\n", totalBayar)

		// Validasi Pembayaran
		uangBayar = 0.0
		for uangBayar < totalBayar {
			fmt.Print("Masukkan nominal uang pembayaran: Rp ")
			uangBayar = readFloat(reader)
			if uangBayar < totalBayar {
				fmt.Println("Error: Uang pembayaran kurang. Silakan masukkan nominal yang sesuai.")
			}
		}

		kembalian = uangBayar - totalBayar

		// Update Akumulator
		totalTiketTerjual += jumlahTiket
		totalPendapatan += totalBayar

		// Cetak Struk
		fmt.Println("=== E-TIKET KERETA CEPAT WHOOSH ===")
		fmt.Println("Nama Pemesan :", namaPemesan)
		fmt.Println("Rute         :", namaRute)
		fmt.Println("Kelas        :", namaKelas)
		fmt.Println("Jumlah Tiket :", jumlahTiket)
		fmt.Printf("Total Bayar  : Rp %.2f\n", totalBayar)
		fmt.Printf("Kembalian    : Rp %.2f\n", kembalian)
		fmt.Println("===================================")

		fmt.Print("Apakah ingin memesan tiket lagi? (y/n): ")
		ulang = readLine(reader)
	}

	// Rekapitulasi Harian
	fmt.Println("=== REKAPITULASI PENJUALAN HARI INI ===")
	fmt.Println("Total Tiket Terjual :", totalTiketTerjual)
	fmt.Printf("Total Pendapatan    : Rp %.2f\n", totalPendapatan)
	fmt.Println("Terima kasih telah menggunakan layanan Whoosh.")
}