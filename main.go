package main

import (
	"fmt"
	"prediksi-kopi/handlers"
	"prediksi-kopi/services"
)

func main() {

	for {

		fmt.Println("\n=== Sistem Prediksi Produksi Kopi ===")
		fmt.Println("1. Input Data Prediksi")
		fmt.Println("2. Lihat Data Prediksi")
		fmt.Println("3. Total Prediksi")
		fmt.Println("4. Keluar")

		var pilih int

		fmt.Print("Pilih menu: ")
		fmt.Scan(&pilih)

		switch pilih {

		case 1:
			handlers.InputPrediksi()

		case 2:
			services.LihatPrediksi()

		case 3:
			services.TotalPrediksi()

		case 4:
			fmt.Println("Program selesai")
			return

		default:
			fmt.Println("Menu tidak tersedia")
		}

	}
}