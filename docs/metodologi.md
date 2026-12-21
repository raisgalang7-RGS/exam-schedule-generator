# Metodologi Proyek

## 1. Tujuan
Mendemonstrasikan permutasi dan kombinasi dalam simulasi penyusunan urutan ujian untuk mata pelajaran Math, Reading, dan Writing yang terdapat dalam dataset Students Performance in Exams.

## 2. Sumber data dan batas interpretasi
Sumber: https://www.kaggle.com/datasets/spscientist/students-performance-in-exams

Dataset berisi data siswa dan skor tiga mata pelajaran. Dataset tidak menyediakan jadwal ujian, durasi ujian, ruang, atau konflik aktual. Namun, setiap baris memuat skor Math, Reading, dan Writing untuk siswa yang sama. Pada simulasi awal, ketiga ujian diasumsikan diikuti oleh kohort siswa yang sama sehingga dua ujian tidak boleh memakai slot waktu yang sama. Jadwal dan slot tetap merupakan simulasi, bukan jadwal aktual dari sumber data.

## 3. Permutasi
Permutasi menghasilkan seluruh urutan mata pelajaran. Untuk n mata pelajaran berbeda, jumlah urutan adalah n!.

Contoh n = 3 menghasilkan enam urutan:
- Math, Reading, Writing
- Math, Writing, Reading
- Reading, Math, Writing
- Reading, Writing, Math
- Writing, Math, Reading
- Writing, Reading, Math

Implementasi menggunakan backtracking dan penanda elemen yang sudah dipakai. Kompleksitas waktu implementasi O(n × n!) karena setiap susunan disalin sepanjang n elemen. Jumlah hasilnya sendiri adalah n!.

## 4. Kombinasi
Kombinasi memilih r mata pelajaran dari n mata pelajaran tanpa memperhatikan urutan. Banyak hasilnya C(n,r) = n! / (r!(n-r)!).

## 5. Pemeriksaan bentrok
Setiap mata pelajaran dipasangkan dengan slot waktu simulasi. Slot dinyatakan bentrok jika digunakan oleh lebih dari satu mata pelajaran. Jika jumlah slot kurang dari jumlah mata pelajaran, alokasi awal mengulang slot sehingga bentrok dapat dideteksi. Hasil CSV menyimpan setiap pasangan mata pelajaran-slot beserta status bentrok.

## 6. Batasan
Pemasangan slot pada versi awal hanya simulasi untuk menguji pemeriksaan bentrok. Hasilnya bukan bukti konflik jadwal kampus yang sebenarnya. Model akademik nyata memerlukan data peserta/registrasi mata kuliah, waktu, durasi, ruang, dan kapasitas.
