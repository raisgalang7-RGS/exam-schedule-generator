# Status Proyek

## Sudah tersedia
- Modul Go untuk permutasi dan kombinasi berbasis backtracking.
- Alokasi slot waktu dan pemeriksaan slot yang dipakai berulang.
- Pembacaan CSV dataset dan ringkasan skor Math, Reading, Writing.
- Default mata pelajaran mengikuti kolom skor dataset saat CSV tersedia.
- Ekspor jadwal ke `results/hasil_jadwal.csv`.
- Lima unit test: permutasi, kombinasi, deteksi konflik, ekspor CSV, dan pembacaan/ringkasan CSV.
- GitHub Actions untuk menjalankan `go test ./...`.
- Dokumentasi metodologi, analisis kompleksitas, kerangka laporan, pembagian tugas, presentasi, dan status proyek.

## Verifikasi otomatis
GitHub Actions run untuk commit `2a7d9c2924c699bb49256c4abdb9f3bc4962b6aa` berstatus **success**:
https://github.com/raisgalang7-RGS/exam-schedule-generator/actions/runs/50771326661

## Masih perlu dilakukan sebelum pengumpulan
1. Unduh CSV dari sumber Kaggle dan simpan sebagai `dataset/StudentsPerformance.csv`.
2. Jalankan program lokal untuk mengisi statistik dataset aktual pada BAB V laporan.
3. Periksa hasil `results/hasil_jadwal.csv` dari skenario yang digunakan.
4. Isi nama mata kuliah dan dosen pengampu di halaman sampul.
5. Cocokkan format akhir dengan pedoman resmi dosen ketika tersedia.
6. Sepakati pembagian tugas dengan seluruh anggota kelompok.

## Catatan metodologi
Dataset berisi nilai siswa, bukan jadwal ujian atau registrasi mata kuliah. Karena itu, slot waktu dan aturan konflik merupakan input simulasi. Model konflik saat ini mengasumsikan tiga ujian diikuti oleh kohort yang sama dan menandai slot yang digunakan lebih dari sekali.
