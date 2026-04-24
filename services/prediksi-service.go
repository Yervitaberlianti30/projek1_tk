package services

import (
	"fmt"
	"prediksi-kopi/data"
	"prediksi-kopi/models"
)

func TambahPrediksi(p models.Prediksi) {
	data.DataPrediksi = append(data.DataPrediksi, p)
}

func LihatPrediksi() {

	if len(data.DataPrediksi) == 0 {
		fmt.Println("Belum ada data prediksi")
		return
	}

	for _, p := range data.DataPrediksi {

		fmt.Println("Curah Hujan:", p.CurahHujan)
		fmt.Println("Luas Lahan:", p.LuasLahan)
		fmt.Println("Jumlah Pupuk:", p.JumlahPupuk)
		fmt.Println("Usia Tanaman:", p.UsiaTanaman)
		fmt.Println("Citra Tanah:", p.CitraTanah)
		fmt.Println("-------------------")
	}
}

func TotalDataPrediksi() {

	total := len(data.DataPrediksi)

	fmt.Println("Total Prediksi:", total)
}