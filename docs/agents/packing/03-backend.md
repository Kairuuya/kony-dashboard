# 03 · Backend, kontrak dan migrasi

## Bukti audit awal

Path relatif ke apps/api/internal/repacking. Periksa ulang saat mulai karena nomor baris bisa berubah.

| Lokasi | Temuan | Tindakan |
| --- | --- | --- |
| model.go CalculateMetrics dan standardLoadingHours, repository.go calculateDailyMetrics | Loading memakai MP Minimum. Perhitungan per order dapat menghasilkan rasio lokal | Terapkan aturan [domain](01-domain.md). Ubah pula preview web di types.ts dan pengujian rumus lama |
| repository.go calculateDailyMetrics, GetDashboard | Jam memakai nilai tertinggi per ID dari order. Agregasi mengikuti filter mesin | Pisahkan agregasi harian seluruh tim dari metrik mesin. Gunakan Kehadiran |
| model.go DailyMetrics dan DailyPackingMetrics | loadingHours sudah termasuk aktivitas setelah addActivityLoading | Ekspos komponen dengan nama jelas. Jangan menjumlahkan aktivitas dua kali |
| activity_handler.go dan activity.go | Decode gagal dapat menghasilkan pesan umum walau validasi domain lebih spesifik | Uji JSON aktual, nama field durationSec, tipe, null, versi klien/server dan error per kolom. Penyebab insiden lama belum terbukti |
| handler.go, delete.go | Dua operasi penghapusan berbeda. Daftar dikirim penuh | Pertahankan perbedaan ID. Ukur ukuran respons dan latensi sebelum mengubah pagination |
| parser.go, import_preview.go, import_cycle_validation.go | Jalur impor dan review sudah ada | Perluas yang kurang, jangan membuat parser paralel |

## Kontrak yang dituju

Nama endpoint tambahan berikut adalah usulan relatif ke prefix API yang sudah ada. Cocokkan router, envelope error, autentikasi dan penamaan proyek. Dokumentasikan di api/openapi.yaml, jalankan pnpm gen:api dan cocokkan dengan apps/web/src/features/repacking/api.ts serta types.ts. Jangan mengedit tipe hasil generate secara manual.

| Operasi | Bentuk minimum dan semantik |
| --- | --- |
| GET /repacking/attendance?from=2026-10-31&to=2026-10-31 | Daftar tanggal inklusif, employeeId, nama, regularMinutes, overtimeMinutes, version. Tanggal kerja adalah DATE lokal |
| POST /repacking/attendance | Satu atau beberapa catatan baru. Validasi seluruh batch sebelum commit. Unik tanggal + ID. Bila catatan sudah ada, kembalikan konflik dan data terkini yang boleh dilihat. Jangan overwrite dari form cepat |
| PATCH /repacking/attendance/{id} | Koreksi dengan versi yang diharapkan. Catat pelaku, waktu dan perubahan. Balas konflik untuk versi lama |
| DELETE /repacking/attendance/{id} | Hanya bila diizinkan. Tolak jika masih dipakai sampai penugasan diperbaiki. Audit perubahan |
| POST /repacking/orders dan PATCH /repacking/orders/{id} | Pertahankan ID sumber, daftar ID MP, aktual opsional, hasil timbang dan konfirmasi. Verifikasi kehadiran sesuai tanggal. Hilangkan penulisan jam melalui order pada transisi |
| DELETE /repacking/orders/{id} | Reset berdasarkan ID entry aktual. Pertahankan sumber dan Kehadiran |
| DELETE /repacking/source-orders/{id} | Hapus dari Packing berdasarkan raw_ax_id. Gunakan mekanisme repacking_removed_orders dan hapus aktual terkait dalam transaksi. Jangan menghapus ERP |
| GET /repacking/dashboard | daily wajib memiliki komponen, status dan hitungan harian seluruh Packing. Metrik mesin dan kg boleh mengikuti filter WC |
| GET /theme dan PUT /theme/me | Baca dua lapis override yang diizinkan. Simpan preferensi akun dari sesi. Peta kosong mereset lapisan pribadi |
| PUT /admin/theme | Khusus admin. Validasi versi dan token, simpan atomik, audit. Reset global tidak menghapus preferensi pribadi |

Contoh DTO target untuk kasus QA-D2. Pertahankan nama lama bila ekuivalen. Field baru perlu kompatibilitas eksplisit. Nilai persen memakai skala 0–100 dan boleh lebih tinggi.

```json
{
  "date": "2026-10-31",
  "scope": "packing_day",
  "orderLoadingHours": 6,
  "activityLoadingHours": 2,
  "loadingHours": 8,
  "workingHours": 40,
  "uniqueMpCount": 5,
  "whePercent": 20,
  "wheStatus": "provisional",
  "missingMpOrderCount": 1,
  "missingStandardOrderCount": 0,
  "incompleteOrderCount": 1
}
```

Nilai wheStatus yang disarankan adalah complete, provisional dan unavailable. Jika pembagi tidak tersedia, whePercent bernilai null. Pertahankan alasan dan jumlah masalah walau status unavailable. Untuk periode sertakan jumlah hari sementara dan hari yang tidak dapat dihitung. Konsumen lama yang mengasumsikan number wajib ditangani sebelum mengirim null.

Contoh payload usulan catat cepat untuk tanggal pekerjaan.

```json
{"entries":[{"date":"2026-10-31","employeeId":"MP001","regularMinutes":480,"overtimeMinutes":120}]}
```

Gunakan daftar kosong untuk koleksi kosong. Normalisasi null legacy di batas klien sebelum some/map. Validasi ID, bilangan hingga, satuan, nilai negatif, rentang tanggal, duplikasi dan batas waktu harian yang disepakati pabrik. Jangan menjadikan batas simulasi sebagai kebijakan tanpa bukti. Bedakan omitted, null dan nol pada PATCH. Kembalikan kode stabil, pesan Bahasa Indonesia, kolom terkait dan request ID. Gunakan status sesuai konvensi repo, termasuk 401, 403 dan 409. Jangan membocorkan SQL, token atau data pribadi.

## Agregasi dan konsistensi

1. Bangun himpunan tanggal dari sumber order, aktivitas dan kehadiran. Sertakan hari dengan hanya satu sumber. Gunakan tanggal kalender pabrik tanpa pergeseran UTC.
2. Saring Packing, klasifikasi, status pengecualian dan tanggal. Agregasikan order per ID sumber lalu tanggal, aktivitas per kejadian lalu tanggal, kehadiran per ID lalu tanggal. Gabungkan hasil setelah agregasi untuk menghindari perkalian baris. Hindari N+1.
3. Hitung WHE dari cakupan harian itu. Hitung metrik mesin secara terpisah. Jangan membuat WHE harian dari penjumlahan per mesin. Pastikan Orders dan dashboard menggunakan layanan atau query bersama. Labeli cakupan pada DTO dan UI. Nilai yang tidak bisa dihitung tetap nullable.
4. Invalidate cache Orders, Kehadiran, Aktivitas dan dashboard yang relevan setelah mutasi. Jika tanggal berubah, invalidasi kedua tanggal. Setelah simpan cepat berhasil, jangan membatalkan Kehadiran ketika draf order dibatalkan.
5. Pertahankan pagination lokal jika memadai. Ukur p95, ukuran payload dan waktu interaksi pada volume perwakilan. Jika pindah ke server, pertahankan urutan stabil, total semua hasil, pemilihan lintas halaman dan kemampuan mengambil kandidat berikutnya di luar halaman aktif.
6. Batasi konkurensi aksi massal. Existing reset memakai Promise.allSettled tanpa batas. Gunakan per-ID result untuk berhasil, dilewati dan gagal. Jika menambah endpoint batch, validasi otorisasi per objek, batasi ukuran, tangani retry idempoten. Jangan mengubah target di tengah konfirmasi.

## Skema dan migrasi aman

- Inspeksi db/migrations sebelum menambah nomor berikut. Pada audit terakhir ada 00026. Jangan menimpa migrasi yang pernah berjalan. Ikuti mekanisme migrasi repo.
- Tambah tabel kehadiran dengan PK, work_date DATE, FK employee_id ke ID master stabil, regular_minutes, overtime_minutes, version, created/updated dan actor. Unik (work_date, employee_id). Satu row aktif mewakili hadir. Pertahankan histori dan lindungi referensi. Nilai default form hanya diterapkan setelah konfirmasi.
- Tambah penyimpanan override global dan per user, versi, pemilik, timestamps dan audit. Pilih JSON tervalidasi atau tabel per token. Larang CSS bebas, url(), ekspresi dan nama properti di luar allowlist. Ekspor CSS dari nilai yang telah divalidasi.
- Ambil baseline per tanggal dan mesin di salinan terisolasi. Inventarisasi jam lama, ID kosong, tanggal kosong, konflik 8/8/10, penugasan berulang dan order tanpa MP. Simpan sumber kandidat dan status review. Jangan menganggap jam tertinggi sebagai kebenaran, membagi lembur otomatis, atau menciptakan kehadiran untuk seluruh master MP.
- Backfill idempoten. Cocokkan kandidat dengan bukti kehadiran bila tersedia. Riwayat order tidak mencakup semua MP hadir. Tandai hari yang belum terverifikasi. Jangan mencampur dua rumus tanpa tanda. Pertahankan nilai lama agar perbedaan bisa dijelaskan.
- Urutan rilis yang disarankan adalah skema aditif → API kompatibel → klien baru → rekonsiliasi hasil lama dan baru → alihkan pembaca bersama → hentikan field jam order lama. Lindungi dari klien lama yang mencoba menimpa jam. Simpan laporan selisih per hari dan sebab perubahan. Jangan menerapkan migrasi pada data aktif dalam tahap perencanaan.
- Rollback dengan menghentikan penulisan baru bila perlu, mengembalikan pembaca kompatibel dan menjaga semua catatan baru serta snapshot. Jangan menjatuhkan tabel baru atau menjalankan down destruktif pada produksi. Buktikan pemulihan pada salinan sebelum rilis.

## Keamanan dan impor

Pertahankan pola Go chi RequireAuth dan RequireRole. Admin dan production_manager mengubah operasi Packing sesuai hak yang sudah berlaku. Viewer tidak mendapat mutasi operasional. Semua role dapat mengatur tema sendiri. Periksa izin di server untuk setiap objek dan operasi. Hormati kebijakan sesi dan proteksi CSRF repo. Cache pribadi terpisah per akun, dibersihkan saat keluar. Jangan membuka halaman admin untuk memberi akses tema pribadi.

Pertahankan batas unggahan dan cek format, ukuran hasil ekstraksi, header wajib, angka, tanggal serial Excel dan sel kosong. Review mengikat keputusan pada workbook dan baris yang tepat. Validasi ulang saat commit jika master berubah. Normalisasi kandidat tanpa menimpa nama ERP. Pertahankan spesifikasi kemasan dan varian penting. Perubahan mesin atau standar memerlukan keputusan eksplisit. Catat keputusan, sumber, target, hasil dan jumlah gagal. Impor ulang tidak boleh menduplikasi order atau menghidupkan pengecualian tanpa keputusan pengguna.

Catat request ID, operasi, durasi, jumlah dan kategori kegagalan. Lindungi nama MP, isi workbook, cookie dan kredensial. Gunakan context, error wrapping, transaksi singkat dan rollback saat gagal. Uji race dan akses negatif.
