# Exam Schedule Generator

Proyek Tugas Besar: implementasi permutasi dan kombinasi untuk simulasi penyusunan jadwal ujian menggunakan Go (Golang).

## Dataset

Dataset yang digunakan adalah [Students Performance in Exams (Kaggle)](https://www.kaggle.com/datasets/spscientist/students-performance-in-exams).

Unduh file CSV dari Kaggle dan simpan sebagai:

```text
dataset/StudentsPerformance.csv
```

Dataset berisi informasi demografis dan skor Math, Reading, serta Writing. Dataset **tidak** memuat jadwal kuliah, pendaftaran mata kuliah, atau konflik ujian aktual. Karena itu, proyek ini menggunakan tiga mata pelajaran tersebut sebagai objek simulasi dan tidak mengklaim hasilnya sebagai jadwal akademik asli.

## Menjalankan program

Pastikan Go sudah terpasang. Dari direktori utama proyek:

```bash
go run ./src
```

Contoh dengan argumen:

```bash
go run ./src -subjects="Math,Reading,Writing" -slots="Monday-08:00,Monday-10:00,Monday-13:00"
```

Jika CSV belum disimpan di folder dataset, program tetap menampilkan hasil algoritma dan memberi informasi bahwa ringkasan dataset tidak tersedia.

## Pengujian

```bash
go test ./...
```

## Algoritma

- Permutasi: menghasilkan seluruh urutan berbeda dari n mata pelajaran. Ada n! keluaran. Kompleksitas waktu implementasi adalah O(n × n!) karena setiap hasil disalin dengan panjang n.
- Kombinasi: memilih r elemen dari n elemen tanpa memperhatikan urutan. Jumlah hasilnya C(n,r) = n! / (r!(n-r)!).
- Pemeriksaan konflik: menghitung penggunaan setiap slot dan menandai slot yang dipakai lebih dari satu mata pelajaran.

## Batasan model awal

Alokasi slot pada versi awal adalah simulasi berurutan dan mengulang slot bila jumlah mata pelajaran melebihi jumlah slot. Versi ini berfungsi untuk mendemonstrasikan pemeriksaan konflik, bukan mencari jadwal optimal. Model konflik akademik yang sesungguhnya membutuhkan data peserta/registrasi mata kuliah dan aturan kapasitas/waktu.

## Struktur

```text
dataset/
docs/
src/
  main.go
  scheduler/
    permutation.go
    combination.go
    conflict.go
    dataset.go
    helpers.go
    scheduler_test.go
results/
go.mod
README.md
```
