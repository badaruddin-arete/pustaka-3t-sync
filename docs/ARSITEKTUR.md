# Arsitektur pustaka-3t-sync

Dokumen ini menjelaskan format paket P3T1, skema basis data sekolah, aturan penggabungan katalog, dan batas keamanan. Ringkasan umum ada di [`README.md`](../README.md).

## Lapisan

| Lapisan | Paket Go | Aturan |
| --- | --- | --- |
| Inti | `internal/inti`, `internal/paket` | Fungsi murni atau I/O lewat antarmuka `io.ReaderAt`/`io.Writer`. Tidak membaca jam sistem, tidak membuka berkas, tidak mengenal SQLite. |
| Jembatan | `internal/pustaka` | Satu-satunya lapisan yang menyentuh SQLite. Jam disuntikkan (`Pustaka.Jam`) agar pengujian deterministik. |
| Adapter | `internal/server`, `internal/cli`, `web/` | Mengubah permintaan HTTP dan argumen baris perintah menjadi panggilan jembatan. |

## Folder modul

Setiap modul adalah satu folder berisi `modul.json` dan berkas isinya:

```json
{
  "id": "matematika-pecahan",
  "versi": "1.1.0",
  "judul": "Pecahan dengan Kue Lapis",
  "mapel": "Matematika",
  "fase": "B",
  "ringkasan": "Memahami pecahan senilai ...",
  "utama": "index.html"
}
```

- `id`: huruf kecil, angka, dan tanda hubung.
- `versi`: Semantic Versioning 2.0.0.
- `fase`: A sampai F sesuai fase Kurikulum Merdeka.
- `utama`: berkas yang dibuka pertama kali di pembaca modul.

`pustaka kemas <folder>` menerima satu folder modul atau folder induk berisi beberapa folder modul.

## Format paket P3T1

```text
+------------------+---------------------------+------------------+---------------------+
| header 8 bita    | objek: N bingkai zstd     | manifest JSON    | penutup 148 bita    |
| "P3T1" v1 bendera| terurut menurut SHA-256   | kanonik          |                     |
+------------------+---------------------------+------------------+---------------------+

penutup: posisi manifest (u64 BE) | panjang manifest (u64 BE) | SHA-256 isi (32)
         | kunci publik Ed25519 (32) | tanda tangan Ed25519 (64) | "P3TE"
```

1. **Alamat isi.** Setiap berkas disimpan sekali menurut SHA-256 isi aslinya. Dua modul yang memakai `gaya.css` yang sama hanya membawa satu objek.
2. **Kanonik.** Objek diurutkan menurut hash, modul menurut `id` dan versi, dan JSON manifest ditulis dengan urutan kunci tetap. Isi yang sama selalu menghasilkan bita yang sama (properti P9), sehingga hash paket dapat dibandingkan antarsekolah.
3. **Keutuhan.** SHA-256 isi menutup seluruh bita dari awal berkas sampai kolom panjang manifest. Pembaca menghitung ulang hash tersebut, lalu memeriksa hash setiap objek setelah dekompresi (properti P10).
4. **Tanda tangan.** Bila bit 0 bendera dipasang, penutup memuat kunci publik dan tanda tangan Ed25519 atas `"pustaka-3t-sync/P3T1\x00" || SHA-256 isi`. Awalan domain mencegah tanda tangan dipakai ulang untuk format lain. Bila bendera tidak dipasang, kedua kolom wajib nol.
5. **Batas.** Paket maksimum 4 GiB − 1 bita, manifest 64 MiB, satu objek 256 MiB setelah dekompresi.

## Skema basis data sekolah

```mermaid
erDiagram
  modul ||--o{ berkas : memuat
  objek ||--o{ berkas : "dirujuk oleh"
  modul ||--|| modul_fts : "diindeks di"
  modul {
    TEXT id PK
    TEXT hash_manifest PK
    TEXT versi
    TEXT judul
    TEXT mapel
    TEXT fase
  }
  berkas {
    TEXT modul_id PK
    TEXT hash_manifest PK
    TEXT jalur PK
    TEXT sha256 FK
    TEXT mime
  }
  objek {
    TEXT sha256 PK
    INTEGER ukuran_asli
    BLOB data_zstd
  }
  modul_fts {
    TEXT judul
    TEXT ringkasan
    TEXT isi
  }
```

- Semua tabel memakai `STRICT`; SQLite berjalan dalam mode WAL dengan kunci asing aktif.
- Kunci modul adalah pasangan `(id, hash_manifest)` sehingga dua varian versi yang sama dapat disimpan berdampingan ketika terjadi konflik.
- Objek tetap tersimpan dalam bentuk Zstandard; server mendekompresi saat berkas diminta. Objek yang tidak lagi dirujuk dihapus setelah modul diganti versi baru.
- `modul_fts` memakai tokenizer `unicode61 remove_diacritics 2` dan indeks awalan 2 dan 3 karakter. Isi HTML diindeks setelah tag, `<head>`, skrip, dan gaya dibuang.
- Tabel `riwayat` mencatat setiap impor, ekspor, dan pengiriman delta beserta sidik jari kunci penanda tangan.

## Katalog dan sinkronisasi

Katalog sekolah adalah pemetaan `id modul → (versi, himpunan hash manifest)`. Penggabungan dua katalog (`inti.Gabung`) mengikuti aturan:

| Keadaan | Hasil |
| --- | --- |
| Modul hanya ada di satu pihak | Diambil |
| Versi berbeda | Versi semver lebih tinggi menang |
| Versi sama, hash sama | Tetap satu |
| Versi sama, hash berbeda | Gabungan kedua hash, ditandai konflik |

Aturan ini membentuk semilattice gabung: komutatif, asosiatif, idempoten (P6), dan monoton terhadap versi (P7). Akibatnya urutan pertukaran paket antarsekolah tidak memengaruhi hasil akhir.

Impor paket mengikuti aturan yang sama terhadap isi basis data:

| Isi paket dibanding basis data | Tindakan |
| --- | --- |
| Modul baru | Disisipkan |
| Versi lebih rendah | Dilewati |
| Versi lebih tinggi | Menggantikan semua varian lama; objek tak terpakai dibersihkan |
| Versi sama, hash berbeda | Disimpan sebagai varian kedua dan ditandai konflik |

`inti.PilihDelta(katalog pengirim, ringkasan penerima)` memilih modul yang versinya lebih tinggi atau hash-nya belum dimiliki penerima. Setelah penerima mengimpor delta, katalognya sama dengan hasil `Gabung` (P8). Pengujian P11 menjalankan pertukaran dua arah acak di atas SQLite sungguhan.

```mermaid
sequenceDiagram
  autonumber
  participant B as pustaka tarik (Sekolah B)
  participant A as pustaka layani (Sekolah A)
  B->>B: Ringkasan katalog B
  B->>A: POST /api/paket-delta (ringkasan, maks 16 MiB)
  A->>A: PilihDelta(katalog A, ringkasan B)
  A-->>B: 200 paket P3T1, header X-Pustaka-Modul = jumlah modul
  B->>B: Simpan ke berkas sementara, periksa hash dan tanda tangan
  alt paket berisi modul
    B->>B: Impor dalam satu transaksi
  else paket kosong
    B->>B: Laporkan "Sudah mutakhir"
  end
```

## Server HTTP

| Rute | Isi |
| --- | --- |
| `GET /` , `/baca/`, `/sinkron/` | Antarmuka Astro yang ditanam dengan `embed` |
| `GET /api/status` | Nama sekolah, jumlah modul, versi program |
| `GET /api/modul`, `GET /api/modul/{id}` | Daftar dan rincian modul |
| `GET /api/cari?q=` | Pencarian FTS5 dengan cuplikan bersorot |
| `GET /api/ringkasan` | Ringkasan katalog sekolah |
| `POST /api/paket-delta` | Paket delta untuk ringkasan yang dikirim |
| `GET /baca/{hash}/{jalur}` | Berkas modul dengan CSP kotak pasir |

Antarmuka utama dilayani dengan CSP `script-src 'self'` tanpa skrip sebaris. Berkas modul dilayani dengan CSP `sandbox allow-scripts allow-popups`, sehingga skrip di dalam modul tetap berjalan tetapi tidak dapat membaca API pustaka.
