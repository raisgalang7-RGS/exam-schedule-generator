# Analisis Kompleksitas

## Permutasi
Untuk n elemen berbeda, terdapat n! susunan. Implementasi menggunakan backtracking dengan pilihan berkurang dari n hingga 1 pada setiap level. Jumlah daun pohon rekursi adalah n!.

Program menyalin n elemen untuk setiap hasil. Karena itu, kompleksitas waktu penuh untuk menghasilkan dan menyimpan seluruh urutan adalah O(n × n!). Jumlah permutasi atau banyaknya hasil adalah n!. Ruang bantu rekursi dan array penanda adalah O(n), sedangkan penyimpanan seluruh hasil adalah O(n × n!).

## Kombinasi
Jumlah keluaran berukuran r adalah C(n,r) = n! / (r!(n-r)!). Karena setiap keluaran disalin sepanjang r elemen, biaya keluaran penuh adalah O(r × C(n,r)), di luar biaya simpul backtracking.

## Pemeriksaan konflik
Setiap assignment dicatat ke map berdasarkan slot dan diperiksa kembali satu kali. Untuk k assignment dan s slot unik, waktu rata-rata O(k) dan ruang O(s).

## Catatan
Analisis menyebut biaya keluaran secara eksplisit. Notasi sederhana O(n!) sering dipakai untuk menyatakan pertumbuhan jumlah permutasi, tetapi implementasi yang juga menyalin setiap permutasi memiliki faktor n.
