# Master plan implementasi Packing

**Status** · Rencana final untuk implementor, 6 Desember 2026. Target branch `repacking`. Belum ada fase aplikasi yang dinyatakan selesai dalam dokumen ini.

Tujuan utama adalah mempercepat input operator dan membantu manajemen menelusuri angka produksi di HP, tablet dan desktop. Fokus pada modul Packing serta komponen bersama yang dipakainya. Pertahankan perilaku modul Production lain.

## Mulai di sini

Dokumen ini berdiri sendiri untuk GPT, Gemini, DeepSeek atau pengembang manusia. Tidak perlu akses ke chat, plugin atau komputer penulis. Jalankan dari root repo. Baca juga [aturan proyek](../AGENTS.md) dan instruksi root. Periksa branch, perubahan lokal, migrasi terbaru dan versi dependensi. Banyak fitur sudah ada sebagian. Gunakan kembali komponen dan lindungi pekerjaan lokal.

| Berkas | Fungsi |
| --- | --- |
| [01-domain.md](01-domain.md) | Aturan angka, identitas, sumber data, status dan contoh |
| [02-ui.md](02-ui.md) | Spesifikasi per layar, interaksi dan aksesibilitas |
| [03-backend.md](03-backend.md) | Rencana backend terpisah, API, migrasi, keamanan dan pemulihan |
| [04-qa.md](04-qa.md) | Audit awal dan tes penerimaan dengan hasil yang diharapkan |
| [prototype.html](prototype.html) | Buka langsung di browser. Sebelas layar interaktif dengan data sintetis |
| [handoff.md](handoff.md) | Prompt siap salin dan format laporan tiap fase |

**Wajib** berarti keputusan produk. Nama tipe, endpoint baru, susunan komponen dan durasi animasi adalah usulan teknis yang boleh disesuaikan dengan repo selama kontrak perilaku dan tes terpenuhi. Jika ada perbedaan, ikuti instruksi terbaru pengguna, lalu aturan domain dan penerimaan di sini. Laporkan konflik substantif. Jangan menyalin rumus lama dari implementasi atau mock tanpa memeriksanya.

Prototipe menunjukkan arah visual dan interaksi. Ia memakai satu akun admin lokal, penyimpanan browser, contoh impor tetap dan SVG buatan khusus. Ia tidak menjalankan API, autentikasi, parser Excel, migrasi, atau sinkronisasi lintas akun. Jangan gunakan data demo sebagai seed produksi. Bangun produk di React dan Go yang sudah ada. Gunakan grafik yang dirancang untuk data pabrik. Ikon atau kartu templat tidak boleh menggantikan grafik.

## Urutan pelaksanaan

Kerjakan satu fase yang dapat diverifikasi setiap kali. Tulis tes regresi yang relevan sebelum mengubah perilaku. Tandai kotak hanya setelah bukti tersedia. Jika suatu bagian sudah benar, catat bukti dan pertahankan.

| ID | Dependensi | Hasil yang harus bisa dicoba | Bukti minimum |
| --- | --- | --- | --- |
| P0 | — | Inventaris alur dan baseline. Jalankan tes yang tersedia dalam lingkungan terisolasi. Petakan endpoint dan versi migrasi. Rekam tampilan awal 390, 768 dan 1440 px. | Daftar gagal, dilewati dan risiko, fixture QA-D1 sampai D4 |
| P1 | P0 | Fondasi UI Industrial Blue, token, shell responsif, sidebar, dialog, fokus, toolbar dan tabel bersama. Terapkan pertama pada Orders. | QA-U1, U2. Tunjukkan desktop dan HP dengan dataset identik |
| P2 | P1 | Orders daftar/tabel, filter langsung, multi-sort, checklist lintas filter, menu dan konfirmasi aman. Perluas ke CRUD lain tanpa menghapus fitur khususnya. | QA-U2, U3, U4 termasuk gagal sebagian |
| P3 | P0 | Migrasi aditif Kehadiran, kontrak API dan izin. Bangun kalkulator harian baru berdampingan dengan jalur lama untuk rekonsiliasi. | QA-D1 sampai D4, B1, B2. Jangan alihkan pengguna sebelum P4–P5 siap |
| P4 | P1–P3 | Menu Kehadiran, catat hadir dari Orders dan Aktivitas, formulir aktual, Simpan & Lanjut. Terapkan rumus baru di preview dan baca ulang nilai server. | QA-U5, U6, D1, D2 |
| P5 | P3–P4 | Dashboard, grafik khusus, ringkasan rentang, WHE sementara, popup dan navigasi dua arah. Alihkan seluruh pembaca rumus bersama setelah rekonsiliasi. | QA-D1 sampai D4, U7. Angka Orders, API dan grafik cocok |
| P6 | P2, P4 | Master MP, Work Center, Cycle Time, Master Aktivitas, Review Impor dan riwayat. Pertahankan integritas ERP. | QA-I1, I2 dan U4 |
| P7 | P1, P3 untuk pola izin | Theme Studio, tema global dan pribadi, pratinjau, ekspor CSS, persistensi dan kontras. | QA-U8, B2 pada dua akun |
| P8 | P1–P7 | Regresi seluruh alur, lint, build, tes Go dan browser, audit visual, rekonsiliasi migrasi, dokumentasi rilis dan rollback. | Matriks QA terisi, bukti perangkat dan sisa risiko |

P3 dapat berjalan terpisah dari P1–P2. Jangan menunda seluruh pekerjaan UI sampai backend selesai. Gunakan fixture yang sesuai kontrak untuk pengembangan, lalu uji kembali dengan API asli. Untuk demo pertama, prioritaskan satu siklus utuh dari Kehadiran → Orders → WHE → detail harian.

## Batas perubahan

- Jangan reset database pengguna, mengganti akun, menjalankan migrasi destruktif atau mengubah Excel sumber. Jangan menyalin rahasia dari deploy/.env ke dokumen, log atau fixture.
- Pertahankan URL lama yang masih dipakai, role, data ERP, koreksi pengguna, dan status order yang pernah dikeluarkan. Jangan melakukan rewrite framework.
- Perubahan API harus disertai skema, tipe klien dan uji kontrak. Komponen bersama harus diuji juga pada konsumen di luar Packing.
- Jika menemukan ketidakjelasan, pilih perubahan kecil yang bisa dibatalkan. Catat asumsi. Eskalasi hanya keputusan yang memengaruhi angka, integritas data, izin atau cakupan secara material.
- Bedakan pekerjaan selesai, belum diuji, terhalang dan ditunda. Sertakan perintah aktual, hasil dan langkah berikutnya saat menyerahkan pekerjaan.
