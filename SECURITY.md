# Kebijakan Keamanan

## Versi yang didukung

| Versi | Dukungan perbaikan keamanan |
| --- | --- |
| 1.1.x | Ya |
| 1.0.x | Ya |
| < 1.0 | Tidak |

## Sifat data

`pustaka-3t-sync` menyimpan modul belajar (HTML, gambar, catatan guru) dan katalog versi per sekolah. Program tidak menyimpan data siswa, nilai, akun, atau kata sandi. Satu-satunya rahasia adalah berkas kunci privat penerbit (`*.kunci`) yang dibuat dengan `pustaka kunci-baru`; berkas itu ditulis dengan izin `0600` dan diabaikan oleh `.gitignore`.

## Model ancaman

| Ancaman | Dampak | Perlindungan pada v1.x | Rencana |
| --- | --- | --- | --- |
| Paket `.p3t` diubah di flashdisk atau rusak saat disalin | Modul berisi konten keliru atau berkas tidak terbaca | Footer menyimpan SHA-256 atas seluruh bita sebelum footer, dan setiap objek diperiksa terhadap hash SHA-256 di manifest. Perubahan satu bita di posisi mana pun ditolak (properti P10). Impor berjalan dalam satu transaksi SQLite sehingga paket yang gagal tidak meninggalkan sisa | Tidak ada |
| Paket palsu atas nama penerbit gugus | Modul dari pihak tidak dikenal masuk ke sekolah | Tanda tangan Ed25519 opsional atas hash isi paket dengan awalan domain `pustaka-3t-sync/P3T1`. `impor --percaya publik.pub --wajib-ttd` dan `tarik --wajib-ttd` menolak paket tanpa tanda tangan atau dengan kunci lain. Sidik jari kunci dicatat di riwayat impor | Daftar beberapa kunci tepercaya per sekolah dan pencabutan kunci |
| Paket berukuran ekstrem atau bom dekompresi | Memori atau disk komputer sekolah habis | Paket dibatasi 4 GiB − 1 bita (muat di FAT32), manifest 64 MiB, satu objek 256 MiB setelah dekompresi, dan ringkasan sinkron 16 MiB. Batas diperiksa sebelum data diurai; dekompresor berhenti begitu keluaran melewati batas | Batas yang dapat diatur per sekolah |
| Jalur berkas jahat di manifest (`../`, jalur absolut, huruf drive) | Berkas di luar direktori data tertimpa | Jalur divalidasi sebelum dipakai dan tidak pernah dipetakan ke sistem berkas; isi disimpan di SQLite dan dibaca lewat hash (properti P3) | Tidak ada |
| Skrip di dalam modul membaca API pustaka atau halaman lain | Modul jahat mengubah tampilan atau membocorkan katalog | Berkas modul di `/baca/{hash}/...` dilayani dengan CSP `sandbox allow-scripts allow-popups` sehingga dokumen berasal dari *origin* buram dan tidak dapat memanggil API. Antarmuka utama memakai CSP `script-src 'self'` tanpa skrip sebaris, `frame-ancestors 'none'`, `X-Content-Type-Options: nosniff`, dan `Referrer-Policy: no-referrer`. `style-src` mengizinkan atribut gaya sebaris hanya untuk variabel warna mata pelajaran | Daftar izin jenis berkas per penerbit |
| Kueri pencarian yang menyisipkan operator FTS5 | Galat basis data atau kueri yang sangat mahal | Kueri pengguna dipecah menjadi kata, setiap kata dikutip ulang, dan jumlah kata serta panjang kueri dibatasi (properti P4–P5). Kueri SQL lain memakai parameter terikat | Tidak ada |
| Basis data rusak saat listrik padam | Katalog sekolah hilang | SQLite mode WAL dengan transaksi per impor; berkas keluaran (paket, ringkasan, kunci) ditulis ke berkas sementara lalu diganti nama secara atomik | Tidak ada |
| Penyadapan di jaringan lokal | Pihak di LAN yang sama dapat membaca modul yang dikirim | Tidak ada enkripsi pada v1.x: `layani` memakai HTTP biasa karena sekolah tidak memiliki sertifikat TLS. Keutuhan isi tetap dijaga oleh hash dan tanda tangan | Mode TLS dengan sertifikat yang dibuat sendiri dan sidik jari yang dicocokkan manual |
| Server sekolah lain mengirim jawaban jahat saat `tarik` | Isi palsu atau jawaban sangat besar | Jawaban dibatasi ukuran paket maksimum, ditulis ke berkas sementara, lalu diperiksa seperti paket dari flashdisk. Batas waktu sambungan 15 detik dan header jawaban 5 menit | Tercakup oleh tanda tangan |

## Batasan Teknis & Peta Jalan

1. Paket dan lalu lintas LAN tidak dienkripsi. Program ini menjaga **keutuhan dan asal** paket, bukan kerahasiaan isi. Modul belajar umumnya bukan data rahasia.
2. Tanda tangan bersifat opsional agar sekolah tetap dapat bertukar modul buatan guru tanpa penerbit. Sekolah yang ingin hanya menerima modul gugus menyalakan `--wajib-ttd`.
3. `layani` tidak memiliki autentikasi; siapa pun di jaringan lokal dapat membaca modul dan meminta paket delta. Jalankan hanya di jaringan sekolah, bukan di internet publik.

## Pemeliharaan dependensi

Dependabot (`.github/dependabot.yml`) memeriksa modul Go, paket npm antarmuka, dan GitHub Actions setiap pekan. CI menjalankan `npm audit --audit-level=high`. Peringatan kerentanan dan pembaruan keamanan otomatis diaktifkan oleh skrip `alat/unggah.mjs`.

## Di luar cakupan

Keamanan sistem operasi komputer sekolah, kebijakan jaringan sekolah, dan kebenaran pedagogis isi modul.

## Melaporkan celah keamanan

Mohon jangan membuka *issue* publik untuk celah keamanan. Laporkan secara privat melalui **Security → Report a vulnerability** (GitHub Private Vulnerability Reporting) pada repositori ini. Sertakan:

1. Versi atau *commit* yang diuji.
2. Langkah reproduksi, termasuk paket `.p3t` contoh bila ada.
3. Dampak yang diperkirakan.

Penyusun akan mengonfirmasi penerimaan laporan dan membahas jadwal perbaikan melalui kanal yang sama.
