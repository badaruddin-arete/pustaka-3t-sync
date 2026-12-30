# pustaka-3t-sync

Cerita desainnya: [Arsitektur Tanpa Sinyal (MS-SI-001)](https://www.behance.net/gallery/260626511/Arsitektur-Tanpa-Sinyal-Apa-yang-Tetap-Bekerja) · [Makalah kerja](https://doi.org/10.5281/zenodo.25765418)

[![CI](https://github.com/badaruddin-arete/pustaka-3t-sync/actions/workflows/ci.yml/badge.svg)](https://github.com/badaruddin-arete/pustaka-3t-sync/actions/workflows/ci.yml)
[![Pages](https://github.com/badaruddin-arete/pustaka-3t-sync/actions/workflows/pages.yml/badge.svg)](https://github.com/badaruddin-arete/pustaka-3t-sync/actions/workflows/pages.yml)
[![codecov](https://codecov.io/gh/badaruddin-arete/pustaka-3t-sync/graph/badge.svg)](https://codecov.io/gh/badaruddin-arete/pustaka-3t-sync)
[![Lisensi kode: Apache-2.0](https://img.shields.io/badge/kode-Apache--2.0-blue.svg)](LICENSE)
[![Lisensi konten: CC BY 4.0](https://img.shields.io/badge/konten-CC%20BY%204.0-lightgrey.svg)](LICENSE-CONTENT)
[![Go 1.26+](https://img.shields.io/badge/Go-1.26%2B-00ADD8.svg?logo=go&logoColor=white)](go.mod)
[![Notion: pelacak riset](https://img.shields.io/badge/Notion-pelacak%20riset-000000?logo=notion&logoColor=white)](https://salt-pisces-192.notion.site/43895901f67181ea98d8d434a00a59d6)
[![DOI](https://zenodo.org/badge/DOI/10.5281/zenodo.25318458.svg)](https://doi.org/10.5281/zenodo.25318458)

Server modul belajar luring dan sinkronisasi lewat flashdisk atau jaringan lokal untuk sekolah di daerah 3T (terdepan, terluar, tertinggal).

## Ringkasan

`pustaka-3t-sync` adalah satu program bernama `pustaka` yang berjalan tanpa instalasi di Windows, Linux, dan macOS. Program ini:

1. **Menyajikan modul belajar di jaringan lokal sekolah.** Komputer guru menjalankan `pustaka layani`, lalu siswa membuka alamatnya di peramban ponsel atau laptop melalui Wi-Fi sekolah, tanpa internet.
2. **Mencari isi modul** dengan pencarian teks penuh SQLite FTS5 yang mengabaikan tanda diakritik dan mendukung awalan kata.
3. **Mengemas modul menjadi satu berkas `.p3t`** (format P3T1): setiap berkas disimpan sekali menurut hash SHA-256, dikompresi Zstandard, dan dapat ditandatangani penerbit gugus dengan Ed25519.
4. **Menyinkronkan antarsekolah tanpa server pusat.** Sekolah membawa ringkasan isinya ke pusat gugus, menerima paket delta yang hanya berisi modul yang belum dimiliki, lalu mengimpornya. Bila dua sekolah berada dalam satu jaringan, `pustaka tarik` melakukan hal yang sama lewat LAN.

| Komponen | Isi |
| --- | --- |
| `internal/inti` | Inti murni: versi semver, katalog CRDT, validasi jalur, manifest, penyusun kueri aman (tanpa I/O) |
| `internal/paket` | Format P3T1: penulis dan pembaca paket, Zstandard, kunci Ed25519, pemindai folder modul |
| `internal/pustaka` | Jembatan ke SQLite: skema, impor transaksional, ekspor delta, pencarian FTS5, riwayat |
| `internal/server` | Server HTTP: API JSON, pembaca modul berkotak pasir, antarmuka tertanam |
| `internal/cli`, `cmd/pustaka` | Program baris perintah `pustaka` |
| `web/` | Antarmuka peramban Astro (TypeScript ketat) yang ditanam ke dalam program |
| `contoh/modul/` | Lima modul contoh fiktif lintas mata pelajaran untuk demo dan pengujian |

Status: versi 1.1.0, prototipe untuk evaluasi. Belum diuji di sekolah nyata.

Demo antarmuka (data contoh, berjalan sepenuhnya di peramban): <https://badaruddin-arete.github.io/pustaka-3t-sync/>. Arsip Zenodo: [doi:10.5281/zenodo.25318458](https://doi.org/10.5281/zenodo.25318458).

## Masalah

Banyak sekolah di daerah 3T memiliki komputer atau laptop dan sebagian siswa memiliki ponsel, tetapi koneksi internet tidak ada, mahal, atau tidak stabil. Modul belajar digital umumnya didistribusikan lewat portal daring, sehingga sekolah tanpa internet tertinggal. Distribusi manual lewat flashdisk sudah lazim, tetapi menimbulkan tiga masalah:

1. **Salinan ganda dan versi tercampur.** Guru tidak tahu modul mana yang terbaru, dan berkas yang sama disalin berulang kali.
2. **Kapasitas pembawa terbatas.** Satu flashdisk harus melayani beberapa sekolah, sehingga yang dibawa sebaiknya hanya modul yang belum dimiliki sekolah tujuan.
3. **Tidak ada jaminan keaslian.** Berkas di flashdisk dapat rusak atau diubah tanpa terdeteksi.

Repositori ini menjawab rumusan berikut: bagaimana merancang server modul luring yang (a) dapat dijalankan guru tanpa instalasi dan tanpa internet, (b) menyinkronkan katalog antarsekolah melalui pembawa fisik maupun LAN dengan hanya mengirim selisih, (c) selalu konvergen tanpa koordinator pusat, dan (d) mendeteksi kerusakan serta pemalsuan paket.

## Mulai cepat

Unduh arsip untuk sistem operasi Anda dari halaman [Releases](https://github.com/badaruddin-arete/pustaka-3t-sync/releases), ekstrak, lalu buka Command Prompt di folder hasil ekstrak. Contoh di Windows:

```bat
pustaka kemas contoh\modul -o modul.p3t --penerbit "Gugus 3"
pustaka impor modul.p3t
pustaka layani
```

Program menampilkan alamat seperti `http://192.168.1.10:8080`. Siswa yang tersambung ke Wi-Fi yang sama membuka alamat itu di peramban.

Sinkronisasi lewat flashdisk antara sekolah B dan pusat gugus:

```bat
:: Di sekolah B
pustaka ringkasan -o E:\ringkasan-sd-b.json --sekolah "SD B"

:: Di pusat gugus
pustaka ekspor --untuk E:\ringkasan-sd-b.json -o E:\untuk-sd-b.p3t --kunci gugus.kunci

:: Kembali di sekolah B
pustaka impor E:\untuk-sd-b.p3t --percaya gugus.pub --wajib-ttd
```

Bila sekolah lain berada di jaringan yang sama: `pustaka tarik http://192.168.1.20:8080`.

### Perintah

| Perintah | Fungsi |
| --- | --- |
| `kemas <folder> -o paket.p3t` | Mengemas folder modul (setiap subfolder berisi `modul.json`) menjadi paket |
| `periksa <paket.p3t>` | Memeriksa keutuhan, tanda tangan, dan isi paket tanpa mengimpor |
| `impor <paket.p3t>` | Memasukkan paket ke basis data sekolah dalam satu transaksi |
| `ringkasan -o ringkasan.json` | Menulis daftar modul dan versi yang dimiliki sekolah |
| `ekspor -o paket.p3t [--untuk ringkasan.json]` | Membuat paket penuh, atau paket delta untuk sekolah pemilik ringkasan |
| `layani [--alamat :8080]` | Menyalakan server web di jaringan lokal |
| `tarik <alamat>` | Mengambil modul yang belum dimiliki dari server sekolah lain |
| `cari <kata>`, `daftar` | Mencari atau menampilkan modul dari baris perintah |
| `kunci-baru -o penerbit` | Membuat pasangan kunci Ed25519 penerbit |
| `versi` | Menampilkan versi program |

Basis data bawaan adalah `pustaka.db` di folder kerja, atau isi variabel `PUSTAKA_DB`. Rincian setiap perintah: `pustaka <perintah> --help`.

## Arsitektur

```mermaid
flowchart LR
  subgraph Inti["Inti murni (tanpa I/O)"]
    A1["inti: semver, katalog CRDT,<br/>validasi, kueri aman"]
    A2["paket: format P3T1,<br/>SHA-256, Zstandard, Ed25519"]
  end
  subgraph Jembatan["Jembatan"]
    B1["pustaka: SQLite STRICT + FTS5,<br/>impor transaksional, ekspor delta"]
  end
  subgraph Adapter["Adapter"]
    C1["cli: perintah pustaka"]
    C2["server: API JSON + CSP"]
    C3["web: antarmuka Astro"]
  end
  A1 --> A2
  A1 --> B1
  A2 --> B1
  B1 --> C1
  B1 --> C2
  C3 -- "ditanam saat kompilasi" --> C2
  C1 -- "layani" --> C2
```

Sinkronisasi lewat flashdisk (ringkasan dibawa ke gugus, paket delta dibawa kembali):

```mermaid
sequenceDiagram
  autonumber
  participant B as Sekolah B
  participant F as Flashdisk guru
  participant G as Pusat gugus
  B->>F: pustaka ringkasan (modul + versi + hash)
  F->>G: ringkasan-sd-b.json
  G->>G: PilihDelta(katalog gugus, ringkasan B)
  G->>F: pustaka ekspor --untuk (hanya modul yang belum dimiliki, ditandatangani)
  F->>B: untuk-sd-b.p3t
  B->>B: periksa SHA-256 dan tanda tangan
  B->>B: impor dalam satu transaksi, Gabung(katalog B, katalog paket)
  Note over B,G: Setelah pertukaran dua arah, katalog kedua pihak sama (properti P8 dan P11)
```

Rincian format P3T1, skema basis data, dan aturan penggabungan versi ada di [`docs/ARSITEKTUR.md`](docs/ARSITEKTUR.md).

## Dokumentasi Riset & Catatan Desain

Matriks literatur, keputusan rancangan, dan catatan pengujian disimpan di halaman pelacak Notion: [Repo #2 pustaka-3t-sync](https://salt-pisces-192.notion.site/43895901f67181ea98d8d434a00a59d6). Ringkasan yang relevan untuk kode ada di bawah ini.

### Literatur

Temuan diringkas dari abstrak dan halaman penerbit. Teks lengkap belum ditelaah. L1–L4 ditemukan melalui pencarian Consensus; L5 dipilih penyusun sebagai rujukan teknis SQLite dan diverifikasi di OpenAlex.

| No. | Rujukan | Temuan konseptual | Pemakaian di repositori |
| --- | --- | --- | --- |
| L1 | Purbo (2020), *TELKOMNIKA* 18(4), 1809–1818. [doi:10.12928/telkomnika.v18i4.13309](https://doi.org/10.12928/telkomnika.v18i4.13309) | Solusi internet luring: server lokal di sekolah menyajikan konten yang disalin sebelumnya kepada perangkat di jaringan lokal, disertai uji kinerja. | Model satu server lokal per sekolah (`pustaka layani`) yang diakses siswa lewat Wi-Fi tanpa internet. |
| L2 | Hillier (2018), *Distance Education* 39(1), 110–121. [doi:10.1080/01587919.2017.1418627](https://doi.org/10.1080/01587919.2017.1418627) | E-learning luring sebagai cara menjembatani kesenjangan digital di wilayah dengan konektivitas terbatas. | Antarmuka tetap utuh tanpa internet; semua aset ditanam dalam satu program. |
| L3 | Fall (2003), *SIGCOMM '03*, 27–34. [doi:10.1145/863955.863960](https://doi.org/10.1145/863955.863960) | Arsitektur *delay-tolerant networking*: pesan disimpan dan dibawa (*store-carry-forward*) ketika jalur ujung ke ujung tidak tersedia. | Paket `.p3t` sebagai unit yang dibawa flashdisk; paket bersifat mandiri dan dapat diperiksa tanpa koneksi ke pengirim. |
| L4 | Galati dkk. (2014), *IEEE GHTC 2014*, 699–705. [doi:10.1109/GHTC.2014.6970359](https://doi.org/10.1109/GHTC.2014.6970359) | DTN berbasis perangkat bergerak untuk wilayah pedesaan di negara berkembang. | Guru dan pengawas gugus sebagai pembawa data antarsekolah; ringkasan kecil dibawa lebih dulu agar paket hanya berisi selisih. |
| L5 | Gaffney dkk. (2022), *PVLDB* 15(12), 3535–3547. [doi:10.14778/3554821.3554842](https://doi.org/10.14778/3554821.3554842) | SQLite sebagai basis data tertanam satu berkas, tanpa server, banyak dipakai di perangkat tepi. | Basis data sekolah satu berkas `pustaka.db` dengan FTS5 dan mode WAL. |
| Standar | Collet & Kucherawy (Ed.) (2021), RFC 8878. [doi:10.17487/RFC8878](https://doi.org/10.17487/RFC8878) | Spesifikasi format bingkai Zstandard. | Setiap objek dalam paket adalah satu bingkai Zstandard. |

Celah yang diisi: L1 dan L2 membahas server luring per lokasi tetapi distribusi kontennya bergantung pada salinan penuh dari pusat, sedangkan L3 dan L4 membahas pembawaan data tanpa membahas katalog konten yang harus konvergen. Repositori ini menggabungkan keduanya: katalog modul per sekolah yang digabung sebagai CRDT, dengan paket delta yang dibawa secara fisik.

### Regulasi

| Rujukan | Isi yang relevan | Catatan |
| --- | --- | --- |
| UU No. 20 Tahun 2003 tentang Sistem Pendidikan Nasional, Pasal 5 ayat (1) | Setiap warga negara mempunyai hak yang sama untuk memperoleh pendidikan yang bermutu. | Dikutip dari pasal.id. Status UU ini tercatat "dicabut sebagian" oleh UU No. 1 Tahun 2023; cocokkan dengan teks resmi di JDIH BPK sebelum dirujuk dalam dokumen resmi. |
| UU No. 20 Tahun 2003, Pasal 32 ayat (2) | Pendidikan layanan khusus bagi peserta didik di daerah terpencil atau terbelakang. | Sama seperti di atas. |

Repositori ini tidak memuat statistik pendidikan atau konektivitas daerah 3T karena belum ada angka yang diverifikasi dari sumber primer.

## Pengujian

Seluruh pengujian berjalan di CI pada Linux, Windows, dan macOS dengan Go stabil, ditambah Go 1.26 sebagai versi minimum.

| Properti | Isi | Lokasi |
| --- | --- | --- |
| P1 | Urutan versi semver adalah praurutan total yang antisimetris dan transitif | `internal/inti/semver_test.go` |
| P2 | Mengurai lalu menulis ulang versi tidak mengubahnya | `internal/inti/semver_test.go` |
| P3 | Jalur yang lolos validasi tidak pernah keluar dari direktori data | `internal/inti/validasi_test.go` |
| P4 | Kueri hasil penyusun hanya berisi kata yang dikutip, tanpa operator FTS5 | `internal/inti/kueri_test.go` |
| P5 | Pemecahan kata kueri idempoten dan tanpa kata ganda | `internal/inti/kueri_test.go` |
| P6 | Gabung katalog komutatif, asosiatif, dan idempoten | `internal/inti/katalog_test.go` |
| P7 | Gabung tidak pernah menurunkan versi modul | `internal/inti/katalog_test.go` |
| P8 | Setelah menerapkan delta, katalog sekolah tujuan sama dengan katalog pengirim | `internal/inti/manifest_test.go` |
| P9 | Paket deterministik: isi yang sama menghasilkan bita yang sama | `internal/paket/paket_test.go` |
| P10 | Perubahan satu bita di posisi mana pun terdeteksi saat paket dibuka | `internal/paket/paket_test.go` |
| P11 | Dua sekolah yang bertukar paket delta melalui SQLite sungguhan berakhir dengan katalog sama | `internal/pustaka/pustaka_test.go` |

Properti diuji dengan [rapid](https://pkg.go.dev/pgregory.net/rapid) (Go) dan fast-check (antarmuka). Pembaca paket, penyusun kueri, dan ekstraksi teks juga diuji dengan *fuzzing* Go di CI.

| Bagian | Cakupan pernyataan |
| --- | --- |
| `internal/inti` | 99,7% |
| `internal/paket` | 93,4% |
| `internal/pustaka` | 87,6% |
| `internal/server` | 95,2% |
| `internal/cli` | 94,7% |
| Seluruh paket `internal/` | 94,2% |
| Antarmuka web (`web/src/lib`) | 99,68% |

CI gagal bila cakupan Go atau antarmuka turun di bawah 85%, bila `golangci-lint` menemukan masalah, atau bila antarmuka yang ditanam di `internal/server/ui` berbeda dari hasil `npm run build`.

Menjalankan pengujian secara lokal:

```bash
go test -race ./...
golangci-lint run ./...
cd web && npm ci && npm run check && npm test
```

## Batasan Teknis & Peta Jalan

1. **Tanpa enkripsi.** Paket dan lalu lintas LAN tidak dienkripsi; yang dijaga adalah keutuhan dan asal paket. Lihat [`SECURITY.md`](SECURITY.md).
2. **Tanpa akun.** `layani` dapat dibaca siapa pun di jaringan sekolah.
3. **Satu kunci tepercaya per impor.** Daftar beberapa kunci penerbit dan pencabutan kunci dijadwalkan untuk versi berikutnya.
4. **Konflik versi ditampilkan, bukan diselesaikan otomatis.** Bila dua penerbit mengeluarkan versi sama dengan isi berbeda, keduanya disimpan dan ditandai sampai versi yang lebih tinggi masuk.
5. **Belum ada uji lapangan.** Waktu sinkronisasi, ukuran paket nyata, dan kenyamanan guru belum diukur.

## Sitasi

Gunakan tombol **Cite this repository** di GitHub atau metadata di [`CITATION.cff`](CITATION.cff). DOI Zenodo: [10.5281/zenodo.25318458](https://doi.org/10.5281/zenodo.25318458).

## Lisensi

Hak cipta 2026 M. Badaruddin. Mulai versi 1.1.0, repositori ini memakai lisensi ganda:

| Cakupan | Lisensi | Berkas rujukan |
| --- | --- | --- |
| Kode sumber Go (`cmd/`, `internal/`), antarmuka web (`web/`), alat (`alat/`), konfigurasi, dan `.github/` | Apache License 2.0 | [`LICENSE`](LICENSE), [`NOTICE`](NOTICE) |
| `README.md`, dokumentasi di `docs/`, lima modul contoh di `contoh/modul/` (termasuk gambar SVG), dan materi non-kode asli lainnya | CC BY 4.0 | [`LICENSE-CONTENT`](LICENSE-CONTENT) |
| Pustaka Go pihak ketiga di dalam biner `pustaka` | Lisensi asli masing-masing (BSD-3-Clause, MIT, Apache-2.0) | [`LISENSI-PIHAK-KETIGA.md`](LISENSI-PIHAK-KETIGA.md) |
| Huruf Plus Jakarta Sans | SIL Open Font License 1.1 | [`LISENSI-PIHAK-KETIGA.md`](LISENSI-PIHAK-KETIGA.md) |

Komponen pihak ketiga tidak dilisensikan ulang di bawah CC BY 4.0 maupun Apache License 2.0. Daftarnya disusun dengan `node alat/lisensi.mjs` dan diperiksa CI pada setiap perubahan. Arsip versi 1.0.0 di Zenodo dirilis seluruhnya di bawah Apache License 2.0.
