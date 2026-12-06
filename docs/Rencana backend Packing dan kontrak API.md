# Temuan dan urutan pemeriksaan

Audit statis. Belum ada pengukuran latensi atau reproduksi kegagalan di server aktif. Perubahan berikut masih usulan.

## 1. Validasi aktivitas

Di apps/api/internal/repacking, activity_handler.go menangani kegagalan decoding dengan pesan umum. activity.go sudah memvalidasi durationSec. Reproduksi dengan payload dari formulir, cek versi API, lalu uji angka, string, null, dan Work Center kosong. Kembalikan kode stabil dan kesalahan per kolom tanpa membocorkan detail internal. Pertahankan detik di seluruh jalur.

## 2. Konsistensi WHE

repository.go mengambil jam tertinggi jika satu MP tercatat dengan jam berbeda pada tanggal sama. Konfirmasi kebijakan sebelum mengubah hasil. Cocokkan Orders dan Dashboard menggunakan ID MP unik per hari, aktivitas tambahan, beberapa mesin, dan pembagi nol. Jangan mengubah rumus berdasarkan halaman yang terlihat.

## Detail harian untuk popup WHE

DailyPackingMetrics di model.go sudah mengirim loadingHours yang mencakup aktivitas, activityLoadingHours, workingHours dan whePercent. Loading order diperoleh dengan mengurangi aktivitas dari total sebelum pembulatan. Saat Working Hours nol, tampilkan WHE tidak tersedia.

Usulan ekstensi respons daily berupa uniqueMpCount dan incompleteOrderCount. Hitung MP dari ID unik order yang membentuk Working Hours, tanpa nama pada aktivitas. Samakan kriteria belum lengkap dengan Orders, termasuk perbedaan nilai kosong dan nol. Jangan menebak MP dari Working Hours dibagi delapan atau memakai selisih jumlah planning dan aktual sebagai jumlah order belum lengkap. Uji kesamaan cakupan tanggal, mesin, dan klasifikasi Packing di kedua halaman tujuan.

## 3. Seleksi massal dan performa

handler.go mengirim seluruh Orders. Browser memfilter dan membagi halaman. Ukur ukuran respons, waktu render HP dan latensi persentil ke-95 pada volume realistis. Jika perlu, pindahkan filter, urutan stabil dengan ID pembeda, dan paginasi ke API. Hitung ringkasan dari seluruh cakupan filter.

Reset saat ini mengirim banyak permintaan lewat Promise.allSettled di frontend. Batasi konkurensi terlebih dahulu. Jika diperlukan endpoint massal, tetapkan cakupan ID, izin per objek, batas ukuran, hasil per ID dan perilaku saat permintaan diulang. Ulangi hanya kegagalan.

## 4. Keamanan dan verifikasi

Uji akses tanpa login, peran baca, modifikasi ID, upload rusak atau terlalu besar, serta pembatalan transaksi. Pastikan Reset dan Hapus memiliki efek berbeda sesuai konfirmasi. Hindari nama MP, token dan isi workbook dalam log. Gunakan ID permintaan untuk pelacakan.

Gunakan tes Go berbasis tabel, httptest, pemeriksaan race dan PostgreSQL terisolasi. Pertahankan kompatibilitas klien selama transisi. Perubahan API hanya dijadwalkan bila bukti mendukung.
