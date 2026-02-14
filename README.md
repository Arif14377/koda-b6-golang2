# Belajar Tipe Data Struct dan Slice
Latihan slice partitioning membuat varibel dengan tipe data struct dan slice.

## main.go
Slice partitioning:
- buat variable slice untuk menampung partisi slice awal (sampai 66) dan partisi slice akhir (sisanya).
- panjang slice partisi awal adalah index angka 66 + 1
- panjang slice partisi akhir adalah panjang slice dikurang index angka 66 + 1 (sisa index)
1. cari angka 66 dengan looping
2. ambil index angka 66 untuk patokan membuat panjang slice partisi awal dan akhir
3. copy index ke 0 - index angka 66 + 1 (agar 66 ke copy) -> sebagai partisi awal
4. copy sisanya -> sebagai partisi akhir
5. gabungkan keduanya.