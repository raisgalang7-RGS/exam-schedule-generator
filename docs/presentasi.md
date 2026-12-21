# Rancangan Presentasi

Deck presentasi dibuat dalam 10 slide. Naskah pembicara tersedia dalam file `Naskah_Presentasi_TUBES.docx`.

1. Judul dan identitas kelompok.
2. Latar belakang bentrok jadwal ujian.
3. Tujuan proyek dan batasan model.
4. Profil dataset Students Performance in Exams.
5. Perbedaan permutasi dan kombinasi beserta perhitungannya.
6. Alur program dari input hingga ekspor CSV.
7. Struktur modul dan implementasi Go.
8. Enam urutan jadwal dan simulasi bentrok.
9. Kompleksitas algoritma dan hasil unit test.
10. Kesimpulan dan pengembangan berikutnya.

## Hal yang perlu disampaikan saat presentasi

- Permutasi memperhatikan urutan; kombinasi tidak memperhatikan urutan.
- Tiga mata pelajaran berbeda menghasilkan 3! = 6 permutasi.
- Pemilihan dua dari tiga mata pelajaran menghasilkan C(3,2) = 3 kombinasi.
- Dataset berisi skor, bukan kalender ujian. Slot waktu adalah input simulasi.
- Implementasi penuh yang menyalin semua permutasi memiliki waktu O(n × n!), sementara jumlah hasilnya n!.
- Untuk penjadwalan nyata diperlukan data relasi peserta-ujian, durasi, ruang, dan kapasitas.
