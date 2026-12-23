# Tubes AKA - Quickselect Top-K

Program untuk cari negara dengan pertambahan penduduk terbanyak pakai Quickselect. Di sini kami bandingkan versi iteratif sama rekursif.

Anggota:
- I Gusti Komang Handika Arya Diputra (103052500069)
- Muhammad Musa Al Ghifari (103052530009)

## Cara jalanin

Butuh Go (minimal versi 1.21). Taruh file .go dan .csv di satu folder, lalu ketik di terminal:

    go run quickselect_topk.go World_Population.csv

Setelah itu isi tahun awal, tahun akhir, dan K. Misalnya 1990, 2024, 10.

## Isi menu

1. Top-K iteratif
2. Top-K rekursif
3. Bandingkan running time (tabel + grafik)
4. Ganti tahun / K
0. Keluar

Di menu 1 dan 2 nanti diminta input size. Kalau mau pakai data asli saja, isi 217.

Di menu 3, tekan Enter kalau mau pakai ukuran default (1 sampai 5000). Skenarionya ada rata-rata, terburuk, dan terbaik. Hasilnya otomatis disimpan ke file hasil_....csv.

## Catatan

- Data dari World Bank (diunduh lewat Kaggle).
- Data asli cuma 217, jadi kalau n lebih dari itu datanya sintetis.
- Running time bisa beda-beda tiap laptop.
