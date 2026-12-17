#!/usr/bin/env node
// Unggahan pertama pustaka-3t-sync ke GitHub dalam satu perintah.
// Pemakaian (dari folder hasil ekstrak zip):
//   node alat/unggah.mjs               menjalankan semua langkah
//   node alat/unggah.mjs --uji-kering  hanya menampilkan perintah
import { existsSync, readFileSync } from "node:fs";
import { join } from "node:path";
import { fileURLToPath } from "node:url";
import {
  ALAMAT_PAGES,
  NAMA_PENUH,
  PEMILIK,
  REPO,
  cobaJalankan,
  dijalankanLangsung,
  jalankanLangkah,
  uraiArgumen,
} from "./umum.mjs";

export const DESKRIPSI =
  "Server modul belajar luring dan sinkronisasi flashdisk/LAN untuk sekolah 3T: satu program Go, SQLite FTS5, paket Zstandard bertanda tangan.";

export const TOPIK = [
  "offline-first",
  "education",
  "indonesia",
  "golang",
  "sqlite",
  "fts5",
  "zstandard",
  "delay-tolerant-networking",
  "sneakernet",
  "astro",
];

/** Langkah sebelum dorongan pertama: repositori lokal dan repositori GitHub kosong. */
export function langkahAwal({ sudahGit, sudahAdaRemote }) {
  const l = [];
  if (!sudahGit) {
    l.push({ judul: "Membuat repositori Git lokal", perintah: ["git", "init", "-b", "main"] });
    l.push({ judul: "Menambahkan semua berkas", perintah: ["git", "add", "--all"] });
    l.push({
      judul: "Membuat commit awal",
      perintah: ["git", "commit", "-m", "Rilis awal pustaka-3t-sync v1.0.0"],
    });
  }
  if (!sudahAdaRemote) {
    l.push({
      judul: "Membuat repositori publik di GitHub",
      perintah: [
        "gh", "repo", "create", NAMA_PENUH, "--public", "--source", ".", "--remote", "origin",
        "--description", DESKRIPSI,
      ],
    });
  }
  return l;
}

/** Pengaturan repositori yang tidak bergantung pada isi. */
export function langkahPengaturan() {
  const api = (judul, ...argumen) => ({ judul, perintah: ["gh", "api", ...argumen], bolehGagal: true });
  return [
    {
      judul: "Mengisi alamat situs dan topik",
      perintah: [
        "gh", "repo", "edit", NAMA_PENUH, "--homepage", ALAMAT_PAGES,
        ...TOPIK.flatMap((t) => ["--add-topic", t]),
      ],
      bolehGagal: true,
      saatGagal: "Topik dapat diisi manual di halaman repositori.",
    },
    {
      ...api("Mengaktifkan GitHub Pages dari GitHub Actions", "-X", "POST", `repos/${NAMA_PENUH}/pages`, "-f", "build_type=workflow"),
      saatGagal: "Pages mungkin sudah aktif; langkah setelah unggah akan mencoba lagi.",
    },
    api("Mengaktifkan peringatan kerentanan", "-X", "PUT", `repos/${NAMA_PENUH}/vulnerability-alerts`),
    api("Mengaktifkan pembaruan keamanan otomatis", "-X", "PUT", `repos/${NAMA_PENUH}/automated-security-fixes`),
    api("Mengaktifkan pelaporan celah secara privat", "-X", "PUT", `repos/${NAMA_PENUH}/private-vulnerability-reporting`),
  ];
}

/** Dorongan pertama dan memastikan Pages berjalan. */
export function langkahDorong() {
  return [
    { judul: "Mengunggah kode ke GitHub", perintah: ["git", "push", "-u", "origin", "main"] },
    {
      judul: "Memastikan GitHub Pages aktif",
      perintah: ["gh", "api", "-X", "POST", `repos/${NAMA_PENUH}/pages`, "-f", "build_type=workflow"],
      bolehGagal: true,
      saatGagal: "Pages sudah aktif dari langkah sebelumnya.",
    },
    {
      judul: "Menerbitkan demo antarmuka ke Pages",
      perintah: ["gh", "workflow", "run", "pages.yml", "--repo", NAMA_PENUH, "--ref", "main"],
      bolehGagal: true,
      saatGagal: "Demo tetap terbit dari unggahan tadi; bila belum, buka tab Actions > Pages > Run workflow.",
    },
  ];
}

export function rencana(keadaan) {
  return [...langkahAwal(keadaan), ...langkahPengaturan(), ...langkahDorong()];
}

/** Pemeriksaan sebelum menjalankan; mengembalikan daftar masalah. */
export function periksaPrasyarat({ akar, login, gitAda, namaGit, emailGit }) {
  const masalah = [];
  if (!existsSync(join(akar, "go.mod")) || !readFileSync(join(akar, "go.mod"), "utf8").includes(`${PEMILIK}/${REPO}`)) {
    masalah.push("Jalankan dari folder pustaka-3t-sync hasil ekstrak zip.");
  }
  if (!gitAda) masalah.push("Git belum terpasang. Pasang dari https://git-scm.com lalu buka ulang terminal.");
  else if (!namaGit || !emailGit) {
    masalah.push('Identitas Git belum diisi. Jalankan: git config --global user.name "Nama Anda" dan git config --global user.email alamat@surel');
  }
  if (login === null) masalah.push("GitHub CLI belum masuk. Jalankan: gh auth login");
  else if (login !== PEMILIK) masalah.push(`GitHub CLI masuk sebagai ${login}, bukan ${PEMILIK}. Jalankan: gh auth switch`);
  return masalah;
}

export const PESAN_AKHIR = `
Selesai. Repositori: https://github.com/${NAMA_PENUH}
Demo antarmuka (aktif setelah workflow Pages selesai): ${ALAMAT_PAGES}

Tiga langkah yang hanya bisa dilakukan lewat situs web:
  1. Social preview: Settings > General > Social preview > Edit > unggah docs/social-preview.png
  2. Zenodo: zenodo.org > masuk dengan GitHub > menu akun > GitHub > nyalakan ${NAMA_PENUH}
  3. Notion: pastikan halaman pelacak sudah dipublikasikan (Share > Publish)

Setelah CI hijau dan Zenodo menyala, buat rilis dengan:
  node alat/rilis.mjs`;

function utama() {
  const opsi = uraiArgumen(process.argv.slice(2));
  if (opsi.bantuan) {
    console.log("Pemakaian: node alat/unggah.mjs [--uji-kering]");
    return;
  }
  const akar = fileURLToPath(new URL("..", import.meta.url));
  process.chdir(akar);
  const keadaan = opsi.ujiKering
    ? { sudahGit: false, sudahAdaRemote: false }
    : {
        sudahGit: existsSync(join(akar, ".git")),
        sudahAdaRemote: cobaJalankan(["git", "remote", "get-url", "origin"]) !== null,
      };
  if (!opsi.ujiKering) {
    const masalah = periksaPrasyarat({
      akar,
      login: cobaJalankan(["gh", "api", "user", "--jq", ".login"]),
      gitAda: cobaJalankan(["git", "--version"]) !== null,
      namaGit: cobaJalankan(["git", "config", "user.name"]),
      emailGit: cobaJalankan(["git", "config", "user.email"]),
    });
    if (masalah.length > 0) {
      console.error("Belum bisa mengunggah:\n" + masalah.map((m) => `  - ${m}`).join("\n"));
      process.exitCode = 1;
      return;
    }
  }
  console.log(opsi.ujiKering ? "Uji kering: perintah hanya ditampilkan, tidak dijalankan." : `Mengunggah ${NAMA_PENUH}.`);
  jalankanLangkah(rencana(keadaan), { ujiKering: opsi.ujiKering });
  if (!opsi.ujiKering) console.log(PESAN_AKHIR);
}

if (dijalankanLangsung(import.meta.url)) {
  try {
    utama();
  } catch (err) {
    console.error(`\nGagal: ${err.message}`);
    process.exitCode = 1;
  }
}
