# Bukti dari kode

Inventaris awal khusus Repacking. Jumlah deklarasi tes tidak menunjukkan persentase cakupan. Belum menjalankan suite atau menguji perangkat pada tahap perencanaan.

**Frontend.** repacking.test.tsx memuat 14 kasus dengan mock. Tambahkan pengujian urutan multi-sort, debounce dan respons terlambat, fokus dialog, pilihan lintas halaman, serta input kosong versus nol.

**Go.** Ada 20 fungsi tes di internal/repacking. Petakan tiap aturan ke kasus nyata. Uji MP berulang, konflik jam, MP standar dan aktual, durasi detik, pembagi nol, serta pembulatan kg.

**Integrasi.** integration/repacking_workflow_test.go dapat melewati tes jika TEST_DATABASE_URL kosong. Siapkan PostgreSQL sementara dengan migrasi asli. Uji impor berulang, raw_ax tetap utuh, klasifikasi 73/79, konfirmasi standar lintas mesin, penyimpanan aktual dan rekonsiliasi dashboard.

**E2E.** e2e/repacking.spec.ts memakai 1440 × 1000 dan alur pembuatan order yang perlu dicocokkan dengan impor ERP saat ini. Perbarui fixture dan selector berdasarkan peran serta label.

.github/workflows/ci.yml menjalankan Go race dan Vitest. Tambahkan pekerjaan wajib untuk integrasi dan Playwright. Gagalkan pekerjaan jika basis data uji tidak tersedia. Simpan trace kegagalan dengan data sintetis.

# Skenario penerimaan yang diusulkan

1. Operator mencari Production, memilih beberapa MP, mengisi aktual, melihat selisih, menyimpan lalu membuka ulang. Simulasikan koneksi putus. Input tetap tersedia dan tidak ada duplikasi. Uji Simpan dan Simpan & Lanjut pada tambah serta edit. Gunakan filter belum lengkap dan multi-sort. Simpan baris terakhir suatu halaman hingga hilang dari hasil. Pastikan order berikutnya tidak terlewat, MP tidak terbawa dan fokus berpindah. Uji akhir daftar, klik ganda, pembatalan konfirmasi selisih, serta kegagalan memuat ulang setelah penyimpanan sukses. Pastikan tidak terjadi penyimpanan ulang.

2. Manajemen mengganti tanggal dan mesin dengan cepat. Semua KPI dan grafik harus mengikuti filter terakhir. Buka order penyumbang lalu kembali tanpa kehilangan filter. Data gagal dimuat harus berbeda dari nol. Pilih tanggal lewat sentuhan dan keyboard. Cocokkan grafik, popup dan data tujuan untuk semua mesin dan satu mesin. Verifikasi tombol Kembali memulihkan rentang dan fokus. Uji MP berulang, aktivitas tanpa mesin, hari tanpa jam kerja, izin terbatas, dan data yang berubah saat popup terbuka. Contoh kontrol menggunakan 21,2 jam order + 2 jam aktivitas dan 32 jam kerja harus menghasilkan 72,5%.

3. Pilih lima KONY-92 dan tiga KONY-81. Verifikasi delapan dipilih dan lima di luar filter KONY-81, termasuk setelah ganti halaman, urutan dan tampilan. Uji hasil kosong, pencarian, tanggal, status, lepas satu dan batalkan semua. Checkbox header hanya mencerminkan hasil filter. Batalkan dialog dan pastikan tidak ada request mutasi. Pada data uji terpisah, verifikasi Hapus menargetkan delapan ID sumber dan Reset hanya menargetkan enam ID aktual jika dua belum diisi. Simulasikan satu kegagalan dan pastikan percobaan ulang hanya mengirim ID gagal.

4. Uji lebar 320, 390, 768, 1024 dan 1440 px, rotasi, keyboard virtual, zoom 200%, navigasi keyboard, pembaca layar dan reduced motion. Periksa Chromium dan WebKit serta perangkat sentuh nyata.

5. Catat hasil per alur, perangkat, versi, durasi tugas, kesalahan dan bukti visual. Pisahkan lulus, gagal, dilewati dan belum diuji.
