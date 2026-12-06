# Prompt implementasi lintas model

Salin isi blok berikut ke chat implementor yang memiliki akses ke checkout ini.

```text
Implementasikan refactor Packing di repo kony-dashboard, branch repacking.
Baca AGENTS.md, docs/agents/AGENTS.md dan docs/agents/packing/README.md.
Baca seluruh dokumen bernomor 01 sampai 04 dan buka prototype.html.
Tidak perlu akses chat sebelumnya. Gunakan contoh domain dan QA sebagai kontrak.
Jika file tidak tersedia, minta checkout atau paket lengkap sebelum mengarang konteks.

Periksa status git dan perubahan lokal terlebih dahulu. Jangan menimpa pekerjaan pengguna.
Identifikasi fase pertama yang belum terbukti selesai. Ikuti dependensi P0 sampai P8.
Jika saya membatasi fase, patuhi batas tersebut. Jika tidak, lanjutkan berurutan selama aman.
Perbarui progres dan bukti di dokumen kerja tanpa menghapus keputusan produk.
Jangan menyalin data simulasi ke produksi. Jangan menjalankan tes atau migrasi destruktif
pada database aktif. Jangan mengubah workbook ERP atau menghapus raw_ax.
Jangan push, membuka PR, atau deploy tanpa instruksi.

Utamakan pengalaman operator dan manajemen. Pertahankan React, Go dan pola repo.
Grafik harus benar-benar memvisualisasikan data, responsif, interaktif dan aksesibel.
Pastikan MP aktual per order dan Kehadiran harian dipakai pada semua jalur hitung.
WHE selalu seluruh Packing per tanggal. Order tanpa MP menghasilkan WHE sementara.
Uji catat hadir langsung dari Orders dan Aktivitas tanpa kehilangan draf.
Tulis tes regresi, implementasikan perubahan, jalankan tes, periksa hasil visual.
Jangan meminta konfirmasi ulang untuk keputusan yang sudah tertulis.
Jika ada konflik penting, jelaskan bukti dan dampaknya. Teruskan pekerjaan independen.
Laporkan file yang berubah, hasil tes nyata, migrasi, risiko dan fase berikutnya.
Jangan menyatakan selesai berdasarkan prototipe, mock atau tes yang dilewati.
```

## Format laporan per fase

| Bidang | Isi |
| --- | --- |
| Fase dan status | ID, selesai / sebagian / terhalang |
| Implementasi | File, fungsi, kontrak yang berubah dan alasan |
| Verifikasi | ID QA, perintah, hasil, screenshot atau trace |
| Data | Target uji tersanitasi, migrasi, rekonsiliasi dan cara pulih |
| Sisa | Risiko, tes yang belum dijalankan dan langkah berikutnya |

Jika model tidak membaca AGENTS.md otomatis, berikan path README.md ini secara eksplisit. Ketika memindahkan paket, sertakan semua dokumen dan HTML. Untuk implementasi tetap gunakan checkout proyek yang memuat perubahan lokal terbaru.
