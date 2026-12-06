# 01 · Kontrak bisnis Packing

## Identitas dan cakupan

- raw_ax dari ERP tetap utuh. Tanggal mengikuti tanggal kerja pabrik. Production Order, Item Number, Item Packing, Qty dan Work Center berasal dari raw_ax. Perlakukan kode sebagai string agar nol di depan bertahan. ID sumber yang stabil menjadi kunci pemilihan. Jangan menganggap nama, indeks halaman atau nomor Production saja unik.
- Mesin harus terdaftar, aktif dan memenuhi klasifikasi Packing. 29, 80, 81, 82 dan 92 adalah contoh umum. Untuk 73/79 serta mesin campuran lain, masukkan hanya penugasan berstatus Packing. Minta klasifikasi bila ambigu. Pairing boleh null. Jangan membuat daftar angka sebagai pengganti master.
- Tampilkan kode mesin kanonik uppercase. Bandingkan variasi spasi, kapital dan tanda hubung. Pertahankan perbedaan prefix KONY dan SBA. Angka polos perlu konfirmasi ke master. Jangan mengarang prefix.
- Nama tampilan selalu dari ERP, termasuk gr/gram. Normalisasi satuan dan kemiripan teks hanya untuk pencarian kandidat. Standar melekat pada pasangan item dan mesin. Simpan sumber keputusan tanpa menulis ulang raw_ax.

## Aturan perhitungan wajib

Gunakan presisi penuh dalam agregasi. Bulatkan saat menampilkan. Jam di sini adalah jam-orang. Gunakan ID MP stabil dan unik. Jangan menghitung nama yang sama sebagai bukti identitas.

| Besaran | Aturan |
| --- | --- |
| MP aktual order | Jumlah ID MP berbeda yang ditugaskan pada order |
| MP Minimum | Acuan standar Cycle Time. Beri peringatan jika kru aktual kurang. Tetap boleh simpan |
| CT Aktual (s) | Estimasi yang dipertahankan dari aplikasi, CT Standard × MP Minimum ÷ MP aktual. Kosong bila pembagi nol. Jangan pakai estimasi ini untuk loading |
| Loading Hours order | Qty ERP × CT Standard dalam detik × MP aktual order ÷ 3.600. Hitung setiap order sumber sekali |
| Loading Hours aktivitas | Waktu standar dalam detik × MP standar aktivitas × jumlah kejadian ÷ 3.600 |
| Working Hours harian | Jumlah jam reguler + lembur seluruh MP Packing yang tercatat hadir pada tanggal itu, sekali per ID. Termasuk MP yang belum mendapat order |
| WHE harian (%) | 100 × (total loading order + total loading aktivitas Packing pada tanggal itu) ÷ Working Hours harian |
| WHE periode (%) | Pertahankan agregasi tertimbang. 100 × jumlah loading hari dengan pembagi valid ÷ jumlah Working Hours hari yang sama. Jangan rata-ratakan persentase. Tampilkan hari yang dikecualikan dan status sementara |
| Plan (kg) | Qty ERP × Berat/Kms |
| Aktual (kg) | Utamakan berat hasil timbang bila diisi. Jika kosong gunakan Aktual Qty × Berat/Kms bila keduanya tersedia |
| Loss Packing (kg) | max(Plan − Aktual, 0) |
| Kelebihan (kg) | max(Aktual − Plan, 0) |
| Loss/Kms (kg) | Pertahankan definisi aplikasi, Loss Packing ÷ Qty ERP jika Qty positif. Jelaskan pembagi di bantuan |

**Dua cakupan filter.** Tanggal inklusif memengaruhi semua metrik. Filter mesin memengaruhi order, aktivitas dan metrik kg yang relevan. Seluruh WHE, pembilangnya, Working Hours dan MP hadir tetap mencakup semua Packing pada tanggal yang dipilih. Jangan menampilkan rasio mesin sebagai WHE harian. Baris Orders tanggal sama menampilkan nilai harian yang sama. Jangan menjumlahkan ulang nilai tersebut per baris.

**Kehadiran.** Satu catatan per tanggal lokal dan ID MP. Form baru mengusulkan 8 jam reguler dan 0 lembur. Catatan yang belum dibuat tidak boleh otomatis dianggap hadir. Jam diubah di Kehadiran. Pemilihan MP di Orders dan Aktivitas memakai kehadiran tanggal pekerjaan. Aktivitas dapat mencatat nama pelaksana. Nama itu tidak menambah jam atau mengubah loading standar aktivitas. Persiapan material berada di luar CT produk. Jika satu persiapan dipakai untuk empat order, catat satu kejadian. Aktivitas tanpa mesin tetap berkontribusi pada total harian jika berstatus Packing.

## Nilai hilang dan status

1. Jika MP aktual kosong, loading order belum tersedia. Keluarkan dari pembilang. Jangan pakai MP Minimum sebagai pengganti. Tampilkan WHE sementara beserta jumlah order tanpa MP dan tautan perbaikan.
2. Jika Working Hours nol atau belum ada, WHE tidak tersedia. Tampilkan alasan dan akses Kehadiran. Jangan menampilkan 0% untuk pembagi nol. Nilai 0% dengan pembagi positif sah. Jangan membatasi WHE di 100%.
3. Jika CT hilang, loading order itu tidak tersedia. Tampilkan masalah master tersendiri. Usulan aman adalah menandai WHE sementara bila ada kontribusi yang belum bisa dihitung. Hitung order unik meskipun memiliki beberapa masalah.
4. Aktual Qty kosong tidak menghalangi loading jika Qty ERP, CT dan MP tersedia. Bedakan kelengkapan input, kelengkapan master, dan kelengkapan WHE. Pertahankan perilaku simpan parsial yang diizinkan API. Nilai kosong dan nol berbeda. Jangan menganggap seluruh plan sebagai loss sebelum ada aktual.
5. Pertahankan peringatan dan konfirmasi eksplisit untuk aktual melebihi plan atau loss minimal 10% dari plan positif sesuai kode saat audit. Pemeriksaan juga berlaku di server. Hindari selisih semu akibat floating point. Untuk plan dan aktual 2.200 kg, loss harus 0.
6. Hitung ulang setelah penugasan, kehadiran, aktivitas, reset, pengeluaran order, koreksi master atau impor berubah. Gunakan satu definisi untuk daftar, detail, popup dan dashboard. Riwayat standar yang sudah disimpan harus ditinjau sebelum penghitungan ulang retroaktif.

## Contoh kontrol utama

Pada tanggal yang sama A memiliki Qty 120, CT 60 s, MP Minimum 4 dan MP aktual 3. B memiliki Qty 90, CT 80 s dan MP aktual 4. Dua MP bekerja pada kedua order. Lima MP hadir masing-masing 8 jam. Satu aktivitas memerlukan 1.800 s × 2 MP standar × 2 kejadian.

- A menghasilkan 6 jam dan CT Aktual 80 s. B menghasilkan 8 jam. Aktivitas menghasilkan 2 jam.
- Working Hours = 40. WHE = 100 × 16 ÷ 40 = 40%. Nilai tetap sama ketika hanya mesin A yang dipilih.
- Kosongkan penugasan B dengan Kehadiran tetap utuh. WHE sementara = 100 × 8 ÷ 40 = 20%. Satu order perlu MP.
- Tambah MP keenam yang hadir 8 jam tanpa tugas pada kondisi lengkap. Working Hours menjadi 48. WHE menjadi 33,33%.
