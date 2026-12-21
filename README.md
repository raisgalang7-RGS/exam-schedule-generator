# Exam Schedule Generator

Proyek Tugas Besar untuk mata kuliah Algoritma dan Pemrograman: implementasi algoritma permutasi dan kombinasi untuk simulasi penyusunan jadwal ujian menggunakan Go (Golang).

## Anggota kelompok

- Rais Galang Saputra
- Muhammad Hafizh Zuhdi
- Thoriq Rahita

## Dataset

Sumber data: [Students Performance in Exams — Kaggle](https://www.kaggle.com/datasets/spscientist/students-performance-in-exams).

Dataset berisi 1.000 catatan siswa dan 8 atribut, yaitu gender, race/ethnicity, parental level of education, lunch, test preparation course, math score, reading score, dan writing score.

Unduh file CSV dari Kaggle dan simpan dengan nama:

```text
dataset/StudentsPerformance.csv
```

**Batas interpretasi:** dataset ini berisi skor pada tiga mata pelajaran, bukan jadwal ujian atau tabel registrasi mata kuliah. Baris data menunjukkan siswa memiliki skor pada Math, Reading, dan Writing sehingga ketiga mata pelajaran dipakai sebagai objek simulasi. Slot dan aturan jadwal merupakan input simulasi, bukan jadwal aktual dari sumber data.

CSV tidak disertakan pada commit awal. Metadata lisensi Kaggle perlu diperiksa langsung sebelum file dataset didistribusikan ulang. Repository mencantumkan tautan sumber aslinya.

## Menjalankan program

Pastikan Go versi 1.22 atau lebih baru sudah terpasang. Jalankan dari direktori utama:

```bash
go run ./src
```

Contoh dengan tiga mata pelajaran dan tiga slot:

```bash
go run ./src -subjects="Math,Reading,Writing" -slots="Monday-08:00,Monday-10:00,Monday-13:00" -r=2 -output="results/hasil_jadwal.csv"
```

Contoh simulasi bentrok dengan dua slot untuk tiga mata pelajaran:

```bash
go run ./src -subjects="Math,Reading,Writing" -slots="Monday-08:00,Monday-10:00" -r=2
```

Parameter:
- `-dataset`: lokasi file CSV.
- `-subjects`: daftar nama mata pelajaran dipisahkan koma (default diambil dari dataset).
- `-slots`: daftar slot waktu dipisahkan koma.
- `-r`: jumlah elemen yang dipilih pada kombinasi (default 2).
- `-output`: lokasi file CSV hasil simulasi (default `results/hasil_jadwal.csv`).

Jika CSV belum tersedia, program tetap menampilkan hasil permutasi, kombinasi, dan pemeriksaan slot, lalu memberi informasi bahwa ringkasan dataset belum dapat dibaca.

## Pengujian

```bash
go test ./...
```

Workflow GitHub Actions menjalankan unit test setiap ada push atau pull request. Hasil simulasi juga ditulis ke file `results/hasil_jadwal.csv` dengan kolom nomor jadwal, mata pelajaran, slot waktu, dan status bentrok.

## Algoritma

1. **Permutasi:** menghasilkan seluruh urutan berbeda dari n mata pelajaran. Banyak hasil adalah n!. Implementasi yang menyalin setiap susunan mempunyai kompleksitas waktu O(n × n!).
2. **Kombinasi:** memilih r elemen dari n elemen tanpa memperhatikan urutan. Banyak hasil adalah C(n,r) = n! / (r!(n-r)!).
3. **Pemeriksaan konflik:** menandai slot waktu yang dipakai lebih dari satu mata pelajaran.

## Batasan model awal

Alokasi slot dilakukan secara berurutan dan mengulang slot jika jumlah mata pelajaran melebihi jumlah slot. Model ini mendemonstrasikan cara mendeteksi bentrok pada input simulasi, bukan mencari jadwal akademik optimal. Jadwal kampus yang realistis memerlukan data mahasiswa yang mengambil setiap mata kuliah, durasi ujian, kapasitas ruang, dan aturan institusi.

## Struktur repository

```text
dataset/
  README.md
docs/
  analisis-kompleksitas.md
  metodologi.md
  laporan-tubes-outline.md
  pembagian-tugas.md
results/
  README.md
src/
  main.go
  scheduler/
    permutation.go
    combination.go
    conflict.go
    dataset.go
    helpers.go
    scheduler_test.go
    export.go
.github/
  workflows/
    go.yml
go.mod
README.md
```
