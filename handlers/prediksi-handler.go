package handlers

import (
	"fmt"
	"prediksi-kopi/models"
	"prediksi-kopi/services"
)

func InputPrediksi() {

	var p models.Prediksi

	fmt.Print("Curah Hujan: ")
	fmt.Scan(&p.CurahHujan)

	fmt.Print("Luas Lahan: ")
	fmt.Scan(&p.LuasLahan)

	fmt.Print("Jumlah Pupuk: ")
	fmt.Scan(&p.JumlahPupuk)

	fmt.Print("Usia Tanaman: ")
	fmt.Scan(&p.UsiaTanaman)

	fmt.Print("Citra Tanah (nama file gambar): ")
	fmt.Scan(&p.CitraTanah)

	services.TambahPrediksi(p)

	fmt.Println("Data prediksi berhasil ditambahkan")
}