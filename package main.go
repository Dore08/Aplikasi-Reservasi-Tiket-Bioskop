package main

import "fmt"

func main() {
	var hari, kelas, kategori string
	var usia, penonton, i int
	var harga, total float64
	var diskon bool

	fmt.Print("Masukkan usia penonton (tahun): ")
	fmt.Scan(&usia)

	if usia <= 0 {
		fmt.Println("Error: usia penonton harus lebih dari 0 tahun.")
	} else {
		if usia <= 12 {
			kategori = "SU/Anak"
		} else if usia <= 17 {
			kategori = "Remaja"
		} else {
			kategori = "Dewasa"
		}

		fmt.Print("Masukkan kelas tempat duduk (reguler/eksekutif/vip): ")
		fmt.Scan(&kelas)

		if kelas == "reguler" {
			harga = 35000
		} else if kelas == "eksekutif" {
			harga = 50000
		} else if kelas == "vip" {
			harga = 75000
		} else {
			fmt.Println("Error: kelas tempat duduk tidak valid.")
		}

		if kelas == "reguler" || kelas == "eksekutif" || kelas == "vip" {
			fmt.Print("Masukkan hari tayang (biasa/libur): ")
			fmt.Scan(&hari)

			if hari == "libur" {
				harga = harga + (harga * 0.20)
			} else if hari != "biasa" {
				fmt.Println("Error: kategori hari tayang tidak valid.")
			}

			if hari == "biasa" || hari == "libur" {
				if usia <= 12 {
					harga = harga - (harga * 0.15)
				}

				fmt.Print("Masukkan jumlah penonton: ")
				fmt.Scan(&penonton)

				if penonton <= 0 {
					fmt.Println("Error: jumlah penonton harus lebih dari 0.")
				} else {
					total = 0
					for i = 1; i <= penonton; i++ {
						total = total + harga
					}

					if penonton >= 5 {
						diskon = true
						total = total - (total * 0.10)
					} else {
						diskon = false
					}

					fmt.Println("Kategori film:", kategori)
					fmt.Println("Status diskon rombongan:", diskon)
					fmt.Printf("Total biaya tiket bioskop: Rp %.2f\n", total)
				}
			}
		}
	}
}