# Tujuan

Operator dan manajemen sama-sama diprioritaskan di HP, tablet, dan desktop. Semua fungsi tetap tersedia sesuai hak akses. Operator perlu cepat mencatat hasil produksi. Manajemen perlu bisa menelusuri angka dashboard sampai ke order terkait. Di HP, Orders dibuka sebagai daftar ringkas. Pengguna bisa beralih ke tabel lengkap dengan seluruh 19 kolom.

## Pilihan order lintas filter

Checklist tetap tersimpan saat pencarian, tanggal, Work Center atau status berubah. Contohnya, pilih lima order KONY-92 lalu tiga KONY-81. Saat filter KONY-81 aktif, tampilkan “8 dipilih · 5 di luar filter”. Sediakan Lihat pilihan dan Batalkan semua. Pengguna bisa memeriksa dan melepas pilihan tersembunyi sebelum mengonfirmasi Hapus atau Reset.

## Input aktual berurutan

Form tambah dan edit menyediakan dua tombol. **Simpan** kembali ke daftar. **Simpan & Lanjut** membuka order berikutnya yang belum lengkap sesuai filter dan urutan aktif, termasuk di halaman berikutnya. Setiap order menampilkan data miliknya sendiri. MP dan jam kerja dari order sebelumnya tidak disalin.

## Detail WHE harian

Pilih tanggal pada grafik WHE untuk membuka popup. Tampilkan tanggal, Work Center, WHE, Loading Hours order dan aktivitas, Working Hours, MP unik serta jumlah order belum lengkap. Lihat Orders dan Lihat Aktivitas membuka data tanggal tersebut dengan filter mesin yang sama. Saat kembali, pertahankan rentang dashboard dan tanggal yang dipilih.

# Lingkup rencana

**Frontend.** Tinjau navigasi, tabel panjang, filter, pilihan banyak baris, formulir, review impor, dan dashboard Packing. Rencanakan interaksi kecil dan animasi yang memperjelas perubahan, termasuk dukungan sentuh, keyboard, dan preferensi pengurangan gerakan.

**Backend.** Susun rencana terpisah untuk masalah yang terbukti berasal dari Go, kontrak API, validasi, akses data, atau keamanan. Catat dampaknya pada pengguna dan cara memverifikasi perbaikannya.

**Audit pengujian.** Petakan alur pengguna ke tes unit, integrasi, dan E2E. Bedakan tes yang tersedia, hasil yang sudah diverifikasi, dan skenario yang belum tercakup.

# Temuan UI

Di repacking-orders-page.tsx, tabel lebar memakai area gulir 68vh dengan header tetap. Aksi baris berada di ujung kanan. Lompat ke order belum lengkap sudah menyorot baris selama lima detik, tetapi fokus keyboard belum ikut berpindah. Kegagalan memuat MP atau WHE juga kurang terlihat dibanding kegagalan daftar utama.

Dashboard sudah memakai grid responsif. Menu tabel sudah mendukung klik kanan dan Shift+F10. Pertahankan perilaku yang berguna ini saat menambah akses sentuh.

# Usulan tahapan frontend

## 1. Uji dua alur utama

Saat ini createMutation dan updateMutation menutup editor setelah sukses. Gunakan satu alur untuk kedua tombol dan kedua mutasi. Pakai kriteria belum lengkap yang sama dengan indikator Orders. Saat ini indikator memeriksa catatan aktual, Aktual Qty dan MP.

Usulan teknis untuk Lanjut adalah mencatat urutan ID setelah order aktif sebelum menyimpan. Setelah penyimpanan berhasil, cocokkan dengan data terbaru. Lewati order yang hilang, sudah lengkap atau keluar dari filter. Cara ini mencegah baris terlewat ketika order yang baru disimpan menghilang dari daftar. Jika tidak ada kandidat berikutnya, kembali ke daftar dan beri tahu pengguna.

Pertahankan pilihan tombol selama konfirmasi selisih berat. Jika penyimpanan gagal, pertahankan draf dan fokuskan pesan kesalahan. Jika penyimpanan berhasil tetapi pemuatan berikutnya gagal, tawarkan muat ulang tanpa mengirim ulang data. Saat berpindah order, umumkan Production baru dan arahkan fokus ke bagian yang perlu diisi.

Gunakan data harian yang sama untuk grafik dan popup. Contoh ilustratif, 21,2 jam order ditambah 2 jam aktivitas menghasilkan 23,2 jam. Dengan 32 Working Hours, WHE sebesar 72,5%. Jika jam kerja belum tersedia, tampilkan alasan WHE belum dapat dihitung. API perlu melengkapi dua hitungan harian, yaitu MP unik dan order belum lengkap.

Usulan interaksi berupa dialog di desktop dan panel dari bawah di HP. Sediakan pilihan tanggal yang bisa dijangkau keyboard, termasuk hari tanpa titik WHE. Saat dialog ditutup, kembalikan fokus ke pemicu. Bawa tanggal dan mesin melalui parameter URL agar halaman tujuan dapat dimuat ulang. Gunakan hak akses yang sama dengan navigasi utama.

Ukur waktu dan kesalahan kedua tugas sebelum dan sesudah perubahan. Tinjau prototipe HP dan desktop sebelum menyebarkan pola ke halaman lain.

## 2. Tata letak dan komponen bersama

Usulan untuk HP adalah tombol Daftar dan Tabel di dekat filter. Gunakan komponen penyaji berbeda dengan data dan aksi yang sama. Tablet dapat menampilkan daftar dan detail berdampingan bila cukup lebar. Desktop mempertahankan 19 kolom dan header tetap. Batasi gulir horizontal pada tabel.

Satukan pencarian dan filter otomatis. Tampilkan filter aktif, prioritas multi-sort, jumlah pilihan dan cakupan pilih semua. Menu sentuh, klik kanan dan keyboard memakai daftar aksi serta izin yang sama. Bedakan Reset dan Hapus beserta dampaknya sebelum konfirmasi.

Saat ini useTableSelection mengosongkan ID ketika filter berubah. Usulan implementasi menyimpan rawAxId pada halaman Orders, terpisah dari filter dan mode tampilan. Pilih halaman ini dan Pilih semua hasil hanya mengubah ID dalam cakupannya. Hitung status checkbox header dari irisan pilihan dengan hasil filter. Jangan hitung order di halaman lain sebagai di luar filter.

Hapus memakai ID order sumber. Reset memakai ID catatan aktual dan mempertahankan order. Tampilkan daftar Production, mesin, jumlah di luar filter dan jumlah yang memenuhi syarat untuk aksi tersebut. Contoh jika enam dari delapan punya aktual, tombol berbunyi “Reset 6 catatan aktual”. Jelaskan dua yang dilewati. Kirim hanya ID yang dikonfirmasi. Jika sebagian gagal, tampilkan rinciannya dan izinkan percobaan ulang untuk yang gagal.

Pertahankan filter, urutan, halaman dan pilihan saat beralih Daftar atau Tabel. Pisahkan draf formulir dari data server agar pengguna dapat mencoba lagi tanpa mengetik ulang.

## 3. Interaksi dan aksesibilitas

Tampilkan status menyimpan, cegah klik ganda, tandai kolom bermasalah dan sediakan coba lagi. Gunakan pesan yang dibaca teknologi bantu. Setelah lompat, fokuskan order tujuan. Sediakan label status selain warna dan alternatif ketuk untuk hover.

Usulan transisi singkat 120–180 ms untuk menu, pergantian panel dan konfirmasi simpan. Hindari pergeseran tabel. Hormati reduced motion dengan indikator statis. Target sentuh utama 44 px, fokus terlihat, kontras WCAG AA dan angka rata kanan dengan digit berlebar tetap.

## 4. Perluas setelah dua alur lolos QA

Gunakan kembali pola pada Aktivitas, Master Work Center, Cycle Time, MP dan Review Impor. Pertahankan nama item raw_ax, satuan dan istilah yang konsisten. Uji satu alur lengkap per halaman, termasuk keadaan kosong, lambat, gagal dan akses terbatas.

# Dokumen pendukung

[Rencana backend dan API](https://chatgpt.com/space/page_97db3c77f2408191bc85d5fdb068a93b) memisahkan temuan kode dari risiko yang masih perlu diukur.

[Audit unit, integrasi dan E2E](https://chatgpt.com/space/page_bc47e7754ab481919b6f072a7d745f06) memuat bukti statis, kekurangan CI dan skenario penerimaan. Tes belum dijalankan dalam tahap perencanaan.

# Pertanyaan terbuka

Jika satu MP tercatat dengan jam kerja berbeda pada tanggal yang sama, bagaimana operator memastikan jam harian yang benar untuk Working Hours dan WHE?
