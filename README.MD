# Sistem Prediksi Produksi Kopi Bengkulu (Golang)

## Deskripsi Proyek

Sistem Prediksi Produksi Kopi Bengkulu merupakan aplikasi sederhana berbasis Golang yang digunakan untuk membantu melakukan prediksi produksi kopi berdasarkan beberapa faktor pertanian.

Sistem ini memanfaatkan beberapa parameter penting seperti:

- Curah hujan
- Luas lahan
- Jumlah pupuk
- Usia tanaman
- Citra tanah (image processing)

Data tersebut kemudian digunakan untuk melakukan analisis dan prediksi produksi kopi menggunakan metode **K-Nearest Neighbor (KNN)**.

Dengan adanya sistem ini, proses prediksi produksi kopi dapat dilakukan dengan lebih cepat dan terstruktur dibandingkan dengan perhitungan manual.

Project ini dibuat dengan pendekatan **struktur kode modular** agar lebih mudah dipahami, dikembangkan, dan dipelajari.

---

# Tujuan Proyek

Tujuan dari pengembangan sistem ini adalah:

- Membuat sistem prediksi produksi kopi berbasis data
- Mempelajari implementasi bahasa pemrograman Golang
- Mengimplementasikan algoritma **K-Nearest Neighbor (KNN)**
- Menerapkan konsep **pengolahan citra digital (image processing)**
- Membuat struktur project Golang yang rapi dan terorganisir

---

# Teknologi yang Digunakan

- Bahasa Pemrograman : Golang
- Algoritma : K-Nearest Neighbor (KNN)
- Teknologi Tambahan : Image Processing
- Arsitektur : Modular Structure
- Data Storage : In-Memory (sementara)

---

# Struktur Proyek

Struktur folder project dibuat sederhana namun mengikuti prinsip pemisahan tanggung jawab (**Separation of Concerns**).

prediksi-kopi/
│
├── main.go
│
├── models/
│ └── prediksi.go
│
├── services/
│ └── prediksi_service.go
│
├── handlers/
│ └── prediksi_handler.go
│
└── data/
└── data.go


---

# Penjelasan Struktur Folder

## main.go

File utama yang digunakan untuk menjalankan program.

Biasanya berfungsi untuk:

- Menjalankan aplikasi
- Mengatur menu program
- Menghubungkan handler dengan service

---

## models/

Folder ini berisi **struktur data (struct)** yang digunakan dalam sistem.

Contohnya:

- Struktur data prediksi produksi kopi
- Parameter input seperti curah hujan, luas lahan, jumlah pupuk, usia tanaman, dan citra tanah

Tujuan:

- Menyimpan definisi model data
- Menjadi blueprint data dalam aplikasi

---

## services/

Folder ini berisi **logika bisnis (business logic)** dari aplikasi.

Contohnya:

- Menambahkan data prediksi
- Menampilkan data prediksi
- Menghitung jumlah data prediksi
- Implementasi algoritma KNN untuk melakukan prediksi produksi kopi

Dengan memisahkan service, kode menjadi lebih **rapi, reusable, dan mudah dikembangkan**.

---

## handlers/

Folder ini berfungsi untuk menangani **input dari user**.

Handler bertugas untuk:

- Menerima input dari pengguna
- Memproses input data
- Memanggil fungsi pada service

Handler menjadi penghubung antara **user interface** dan **business logic**.

---

## data/

Folder ini digunakan untuk **penyimpanan data sementara (in-memory storage)**.

Biasanya digunakan untuk:

- Menyimpan data dalam bentuk array / slice
- Simulasi database
- Penyimpanan data selama program berjalan

Data akan hilang ketika aplikasi dihentikan.

---

# Alur Kerja Sistem

Secara sederhana alur sistem bekerja seperti berikut:

User → Handler → Service → Data


Penjelasan:

1. User memasukkan data ke sistem
2. Handler menerima input dari user
3. Handler memanggil service
4. Service menjalankan logika program
5. Data disimpan atau diproses oleh sistem

---

# Contoh Fitur Sistem

Beberapa fitur dasar yang terdapat dalam sistem ini:

- Input data prediksi produksi kopi
- Menampilkan data prediksi
- Menghitung jumlah data prediksi
- Analisis data menggunakan metode KNN
- Integrasi data citra tanah menggunakan image processing

---

# Pengembangan Selanjutnya

Beberapa pengembangan yang dapat dilakukan:

- Menambahkan database (MySQL / PostgreSQL)
- Membuat REST API
- Integrasi dengan aplikasi mobile
- Implementasi image processing yang lebih kompleks
- Visualisasi hasil prediksi produksi kopi

---

# Lisensi

Project ini dibuat untuk tujuan pembelajaran, penelitian, dan pengembangan sistem prediksi produksi kopi menggunakan Golang.

