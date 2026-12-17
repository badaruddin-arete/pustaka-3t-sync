#!/usr/bin/env node
// Mengunggah pembaruan ke repositori yang sudah ada di GitHub.
// Pemakaian:
//   node alat/perbarui.mjs               merapikan aset antarmuka lama, lalu commit dan push ke main
//   node alat/perbarui.mjs --uji-kering  hanya menampilkan perintah
import { existsSync, readFileSync, readdirSync, rmSync } from "node:fs";
import { join } from "node:path";
import { fileURLToPath } from "node:url";
import { NAMA_PENUH, PEMILIK, REPO, ALAMAT_PAGES, cobaJalankan, dijalankanLangsung, jalankanLangkah, uraiArgumen } from "./umum.mjs";

export const PESAN_COMMIT = "Tambah daftar lisensi pihak ketiga dan pemindaian celah keamanan";
export const FOLDER_UI = join("internal", "server", "ui");

/**
 * Mencari berkas di ui/aset yang tidak dirujuk berkas antarmuka lain yang masih dipakai.
 * Berkas seperti itu adalah sisa kompilasi lama dan akan dihapus Astro saat CI membangun ulang.
 * Pencarian diulang sampai stabil, sehingga aset lama yang hanya dirujuk aset lama lain ikut terpilih.
 * @param {Map<string, string>} berkas peta jalur relatif (pemisah "/") ke isi teks
 * @returns {string[]} jalur relatif berkas yatim, terurut
 */
export function asetYatim(berkas) {
  const tersisa = new Map(berkas);
  const yatim = [];
  for (;;) {
    const putaran = [...tersisa.keys()].filter((jalur) => {
      if (!jalur.startsWith("aset/")) return false;
      const nama = jalur.slice("aset/".length);
      return ![...tersisa].some(([lain, isi]) => lain !== jalur && isi.includes(nama));
    });
    if (putaran.length === 0) return yatim.sort();
    for (const jalur of putaran) {
      tersisa.delete(jalur);
      yatim.push(jalur);
    }
  }
}

/** Membaca seluruh berkas di folder antarmuka tertanam sebagai peta jalur ke isi. */
export function bacaFolderUi(akarUi) {
  const hasil = new Map();
  const telusuri = (dir, awalan) => {
    for (const entri of readdirSync(dir, { withFileTypes: true })) {
      const penuh = join(dir, entri.name);
      const relatif = awalan ? `${awalan}/${entri.name}` : entri.name;
      if (entri.isDirectory()) telusuri(penuh, relatif);
      else hasil.set(relatif, readFileSync(penuh, "latin1"));
    }
  };
  telusuri(akarUi, "");
  return hasil;
}

/** Langkah git untuk mengunggah pembaruan. */
export function langkahPerbarui(pesan = PESAN_COMMIT) {
  return [
    { judul: "Menandai semua perubahan", perintah: ["git", "add", "--all"] },
    { judul: "Mencatat perubahan", perintah: ["git", "commit", "-m", pesan] },
    { judul: "Mengunggah ke GitHub", perintah: ["git", "push", "origin", "main"] },
  ];
}

/** Pemeriksaan sebelum menjalankan; mengembalikan daftar masalah. */
export function periksaSiapPerbarui({ akar, gitAda, login, cabang, adaPerubahan }) {
  const masalah = [];
  const gomod = join(akar, "go.mod");
  if (!existsSync(gomod) || !readFileSync(gomod, "utf8").includes(`${PEMILIK}/${REPO}`)) {
    masalah.push("Jalankan dari folder pustaka-3t-sync.");
  } else if (!existsSync(join(akar, ".git"))) {
    masalah.push("Folder ini belum terhubung ke GitHub. Jalankan dulu: node alat/unggah.mjs");
  } else if (!existsSync(join(akar, FOLDER_UI, "index.html"))) {
    masalah.push("Antarmuka tertanam tidak lengkap. Ekstrak ulang zip pembaruan di folder ini.");
  }
  if (!gitAda) masalah.push("Git belum terpasang. Pasang dari https://git-scm.com lalu buka ulang terminal.");
  else if (cabang !== null && cabang !== "main") masalah.push(`Cabang aktif ${cabang}, bukan main. Jalankan: git switch main`);
  if (login === null) masalah.push("GitHub CLI belum masuk. Jalankan: gh auth login");
  else if (login !== PEMILIK) masalah.push(`GitHub CLI masuk sebagai ${login}, bukan ${PEMILIK}. Jalankan: gh auth switch`);
  if (masalah.length === 0 && !adaPerubahan) masalah.push("Tidak ada perubahan. Pastikan zip pembaruan sudah diekstrak di folder ini.");
  return masalah;
}

export const PESAN_AKHIR = `
Selesai. Pembaruan terkirim ke https://github.com/${NAMA_PENUH}
CI dan demo diperbarui otomatis dalam beberapa menit: ${ALAMAT_PAGES}`;

function utama() {
  const opsi = uraiArgumen(process.argv.slice(2));
  if (opsi.bantuan) {
    console.log("Pemakaian: node alat/perbarui.mjs [--uji-kering]");
    return;
  }
  const akar = fileURLToPath(new URL("..", import.meta.url));
  process.chdir(akar);
  const akarUi = join(akar, FOLDER_UI);
  const yatim = existsSync(akarUi) ? asetYatim(bacaFolderUi(akarUi)) : [];
  if (!opsi.ujiKering) {
    for (const jalur of yatim) rmSync(join(akarUi, ...jalur.split("/")));
    if (yatim.length > 0) console.log(`Menghapus ${yatim.length} berkas antarmuka lama.`);
    const masalah = periksaSiapPerbarui({
      akar,
      gitAda: cobaJalankan(["git", "--version"]) !== null,
      login: cobaJalankan(["gh", "api", "user", "--jq", ".login"]),
      cabang: cobaJalankan(["git", "branch", "--show-current"]),
      adaPerubahan: (cobaJalankan(["git", "status", "--porcelain"]) ?? "") !== "",
    });
    if (masalah.length > 0) {
      console.error("Belum bisa mengunggah:\n" + masalah.map((m) => `  - ${m}`).join("\n"));
      process.exitCode = 1;
      return;
    }
  } else if (yatim.length > 0) {
    console.log(`Berkas antarmuka lama yang akan dihapus: ${yatim.join(", ")}`);
  }
  console.log(opsi.ujiKering ? "Uji kering: perintah hanya ditampilkan, tidak dijalankan." : `Memperbarui ${NAMA_PENUH}.`);
  jalankanLangkah(langkahPerbarui(), { ujiKering: opsi.ujiKering });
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
