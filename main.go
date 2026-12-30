package main

import "fmt"

func main() {
	var namaPemesan, namaRute, namaKelas, input, nominal string
	var kodeRute, kodeKelas, jumlahTiket, totalTiketTerjual int
	var hargaSatuan, totalBayar, uangBayar, kembalian, totalPendapatan float64
	var isMember bool
	var pilihanMember, ulang rune

	totalTiketTerjual = 0
	totalPendapatan = 0
	ulang = 'y'

	// Mengulang transaksi selama pengguna memilih y
	for ulang == 'y' || ulang == 'Y' {
		fmt.Println("\n=== SISTEM PEMESANAN TIKET WHOOSH ===")
		fmt.Print("Masukkan nama pemesan (tanpa spasi): ")
		fmt.Scan(&namaPemesan)

		// Validasi rute dengan while
		kodeRute = 0
		for kodeRute < 1 || kodeRute > 3 {
			fmt.Println("\nPilih rute:")
			fmt.Println("1. Halim - Padalarang")
			fmt.Println("2. Halim - Tegalluar")
			fmt.Println("3. Tegalluar - Halim")
			fmt.Print("Pilihan: ")
			fmt.Scan(&kodeRute)

			if kodeRute < 1 || kodeRute > 3 {
				fmt.Println("Kode rute tidak valid. Pilih angka 1 sampai 3.")
			} else {
				fmt.Println("Kode rute valid.")
			}
		}

		// Validasi kelas dengan pola repeat-until
		for {
			fmt.Println("\nPilih kelas:")
			fmt.Println("1. First Class")
			fmt.Println("2. Business Class")
			fmt.Println("3. Economy")
			fmt.Print("Pilihan: ")
			fmt.Scan(&kodeKelas)

			if kodeKelas >= 1 && kodeKelas <= 3 {
				break
			}
			fmt.Println("Kode kelas tidak valid. Pilih angka 1 sampai 3.")
		}

		// Menentukan rute dan harga dengan nested if
		if kodeRute == 1 {
			namaRute = "Halim - Padalarang"

			if kodeKelas == 1 {
				namaKelas = "First Class"
				hargaSatuan = 600000
			} else {
				if kodeKelas == 2 {
					namaKelas = "Business Class"
					hargaSatuan = 450000
				} else {
					namaKelas = "Economy"
					hargaSatuan = 250000
				}
			}
		} else {
			if kodeRute == 2 {
				namaRute = "Halim - Tegalluar"
			} else {
				namaRute = "Tegalluar - Halim"
			}

			if kodeKelas == 1 {
				namaKelas = "First Class"
				hargaSatuan = 600000
			} else {
				if kodeKelas == 2 {
					namaKelas = "Business Class"
					hargaSatuan = 450000
				} else {
					namaKelas = "Economy"
					hargaSatuan = 250000
				}
			}
		}

		// Validasi jumlah tiket dengan pola repeat-until
		for {
			fmt.Print("\nMasukkan jumlah tiket (1 sampai 5): ")
			fmt.Scan(&jumlahTiket)

			if jumlahTiket >= 1 && jumlahTiket <= 5 {
				break
			}
			fmt.Println("Jumlah tiket harus antara 1 sampai 5.")
		}

		// Memastikan jawaban member hanya y atau n
		for {
			fmt.Print("\nApakah memiliki kartu member? (y/n): ")
			fmt.Scan(&input)
			pilihanMember = []rune(input)[0]

			if pilihanMember == 'y' || pilihanMember == 'Y' {
				isMember = true
				break
			} else if pilihanMember == 'n' || pilihanMember == 'N' {
				isMember = false
				break
			} else {
				fmt.Print("\nMasukkan y/Y sebagai Ya dan n/N sebagai Tidak.")
			}
		}

		totalBayar = hargaSatuan * float64(jumlahTiket)

		if isMember {
			totalBayar = totalBayar - (totalBayar * 0.10)
			fmt.Println("Diskon member 10% diberikan.")
		} else {
			fmt.Println("Tidak ada diskon member.")
		}

		fmt.Printf("Total yang harus dibayar: Rp %.2f\n", totalBayar)

		// Validasi pembayaran dengan while
		uangBayar = 0
		
		for uangBayar < totalBayar {
    		fmt.Print("Masukkan nominal pembayaran: Rp ")
    		fmt.Scan(&nominal)

    		uangBayar = 0
    		valid := true

    		for _, karakter := range nominal {
        		if karakter >= '0' && karakter <= '9' {
            		uangBayar = uangBayar*10 + float64(karakter-'0')
       		    } else if karakter != '.' && karakter != ',' {
           		valid = false
            		break
        		}
    		}

    		if !valid || nominal == "" {
        		fmt.Println("Input tidak valid. Masukkan angka.")
        		uangBayar = 0
        		continue
    		}

    		if uangBayar < totalBayar {
			fmt.Println("Uang pembayaran kurang. Silakan masukkan ulang.")
		    } else {
			fmt.Println("Pembayaran berhasil.")
		    }
		}
		kembalian = uangBayar - totalBayar
		totalTiketTerjual += jumlahTiket
		totalPendapatan += totalBayar

		// Mencetak tiket
		fmt.Println("\n========================================")
		fmt.Println("           E-TIKET WHOOSH")
		fmt.Println("========================================")
		fmt.Println("Nama pemesan  :", namaPemesan)
		fmt.Println("Rute          :", namaRute)
		fmt.Println("Kelas         :", namaKelas)
		fmt.Printf("Harga tiket   : Rp %.2f\n", hargaSatuan)
		fmt.Println("Jumlah tiket  :", jumlahTiket)
		fmt.Println("----------------------------------------")
		fmt.Printf("Total bayar   : Rp %.2f\n", totalBayar)
		fmt.Printf("Kembalian     : Rp %.2f\n", kembalian)
		fmt.Println("========================================")

		for {
			fmt.Print("\nApakah ingin memesan lagi? (y/n): ")
			fmt.Scan(&input)
			ulang = 0
			if len(input) == 1 {
				ulang = rune(input[0])
			}

			if ulang == 'y' || ulang == 'Y' || ulang == 'n' || ulang == 'N' {
				break
			} else {
				fmt.Println("Masukkan y/Y sebagai Ya atau n/N sebagai Tidak.")
			}
		}
	}

	fmt.Println("\n========================================")
	fmt.Println("    REKAPITULASI PENJUALAN HARI INI")
	fmt.Println("========================================")
	fmt.Println("Total tiket terjual:", totalTiketTerjual)
	fmt.Printf("Total pendapatan: Rp %.2f\n", totalPendapatan)
	fmt.Println("========================================")

}
