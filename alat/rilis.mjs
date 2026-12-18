#!/usr/bin/env node
// Rilis pustaka-3t-sync dan pencatatan DOI Zenodo.
// Pemakaian:
//   node alat/rilis.mjs                         membuat tag v1.0.0; GitHub Actions membuat rilis dan biner
//   node alat/rilis.mjs --doi 10.5281/zenodo.N  mencatat DOI Zenodo di CITATION.cff, codemeta.json, dan README
//   tambahkan --uji-kering untuk hanya menampilkan perintah
import { readFileSync, writeFileSync } from "node:fs";
import { join } from "node:path";
import { fileURLToPath } from "node:url";
import { NAMA_PENUH, cobaJalankan, dijalankanLangsung, jalankanLangkah, uraiArgumen } from "./umum.mjs";

const POLA_DOI = /^10\.5281\/zenodo\.\d+$/;
const POLA_VERSI = /^\d+\.\d+\.\d+$/;

/** Membaca versi dari CITATION.cff. */
export function versiDariCitation(teks) {
  const m = /^version:\s*"?([^"\s]+)"?\s*$/m.exec(teks);
  if (!m || !POLA_VERSI.test(m[1])) throw new Error("versi di CITATION.cff tidak ditemukan atau tidak sah");
  return m[1];
}

/** Menyisipkan atau mengganti baris doi di CITATION.cff, tepat di bawah baris version. */
export function pasangDoiCitation(teks, doi) {
  const tanpa = teks.replace(/^doi:.*\n/m, "");
  if (!/^version:.*$/m.test(tanpa)) throw new Error("baris version tidak ada di CITATION.cff");
  return tanpa.replace(/^(version:.*)$/m, `$1\ndoi: "${doi}"`);
}

/** Mengisi identifier DOI di codemeta.json. */
export function pasangDoiCodemeta(teks, doi) {
  const data = JSON.parse(teks);
  data.identifier = `https://doi.org/${doi}`;
  return `${JSON.stringify(data, null, 2)}\n`;
}

/** Menambahkan lencana DOI di bawah lencana Notion dan memperbarui kalimat sitasi di README. */
export function pasangDoiReadme(teks, doi) {
  const lencana = `[![DOI](https://zenodo.org/badge/DOI/${doi}.svg)](https://doi.org/${doi})`;
  let hasil = teks.replace(/^\[!\[DOI\]\(https:\/\/zenodo\.org\/badge\/DOI\/[^)]*\)\]\([^)]*\)\n/m, "");
  const baris = hasil.split("\n");
  const i = baris.findIndex((b) => b.startsWith("[![Notion"));
  if (i < 0) throw new Error("lencana Notion tidak ditemukan di README");
  baris.splice(i + 1, 0, lencana);
  hasil = baris.join("\n");
  // Kalimat sitasi diisi saat DOI pertama kali dicatat dan diperbarui bila DOI diganti.
  hasil = hasil.replace(
    / (?:Lencana DOI Zenodo ditambahkan setelah rilis v[\d.]+ diarsipkan|Arsip Zenodo: \[doi:[^\]]+\]\([^)]*\))\./,
    ` Arsip Zenodo: [doi:${doi}](https://doi.org/${doi}).`,
  );
  hasil = hasil.replace(
    /(?:DOI Zenodo ditambahkan setelah rilis pertama diarsipkan|DOI Zenodo: \[[^\]]+\]\([^)]*\))\./,
    `DOI Zenodo: [${doi}](https://doi.org/${doi}).`,
  );
  return hasil;
}

/** Langkah membuat tag rilis; workflow rilis.yml membuat rilis GitHub dan biner. */
export function langkahTag(versi) {
  const tag = `v${versi}`;
  return [
    { judul: `Membuat tag ${tag}`, perintah: ["git", "tag", "-a", tag, "-m", `pustaka-3t-sync ${tag}`] },
    { judul: `Mengunggah tag ${tag} (memicu workflow Rilis)`, perintah: ["git", "push", "origin", tag] },
  ];
}

/** Langkah mengunggah perubahan DOI. */
export function langkahDoi(doi) {
  return [
    { judul: "Menambahkan berkas metadata", perintah: ["git", "add", "CITATION.cff", "codemeta.json", "README.md"] },
    { judul: "Membuat commit DOI", perintah: ["git", "commit", "-m", `Catat DOI Zenodo ${doi}`] },
    { judul: "Mengunggah ke GitHub", perintah: ["git", "push", "origin", "main"] },
  ];
}

/** Pemeriksaan sebelum tag; mengembalikan daftar masalah. */
export function periksaSiapRilis({ bersih, cabang, lokal, jauh, tagAda, ci, paksa }) {
  const masalah = [];
  if (!bersih) masalah.push("Masih ada perubahan yang belum di-commit. Jalankan: git status");
  if (cabang !== "main") masalah.push(`Cabang aktif ${cabang}, bukan main.`);
  if (lokal !== jauh) masalah.push("Commit lokal belum sama dengan GitHub. Jalankan: git push");
  if (tagAda) masalah.push("Tag rilis sudah ada. Naikkan versi di CITATION.cff atau pakai --versi.");
  if (!paksa && ci !== "success") {
    masalah.push(
      ci === null
        ? "Status CI untuk commit ini belum ditemukan. Tunggu CI selesai, atau pakai --paksa."
        : `CI untuk commit ini berstatus ${ci}. Perbaiki dulu, atau pakai --paksa bila yakin.`,
    );
  }
  return masalah;
}

function statusCI(sha) {
  const keluaran = cobaJalankan([
    "gh", "run", "list", "--repo", NAMA_PENUH, "--workflow", "ci.yml", "--commit", sha,
    "--json", "status,conclusion", "--limit", "1",
  ]);
  if (!keluaran) return null;
  const [run] = JSON.parse(keluaran);
  if (!run) return null;
  return run.status === "completed" ? run.conclusion : run.status;
}

function utama() {
  const opsi = uraiArgumen(process.argv.slice(2));
  if (opsi.bantuan) {
    console.log("Pemakaian: node alat/rilis.mjs [--versi 1.0.0] [--paksa] [--uji-kering]\n       node alat/rilis.mjs --doi 10.5281/zenodo.NOMOR [--uji-kering]");
    return;
  }
  const akar = fileURLToPath(new URL("..", import.meta.url));
  process.chdir(akar);
  const baca = (n) => readFileSync(join(akar, n), "utf8");

  if (opsi.doi) {
    if (!POLA_DOI.test(opsi.doi)) throw new Error("DOI harus berbentuk 10.5281/zenodo.NOMOR");
    const berkas = {
      "CITATION.cff": pasangDoiCitation(baca("CITATION.cff"), opsi.doi),
      "codemeta.json": pasangDoiCodemeta(baca("codemeta.json"), opsi.doi),
      "README.md": pasangDoiReadme(baca("README.md"), opsi.doi),
    };
    if (opsi.ujiKering) {
      console.log("Uji kering: berkas berikut akan diubah: " + Object.keys(berkas).join(", "));
    } else {
      for (const [nama, isi] of Object.entries(berkas)) writeFileSync(join(akar, nama), isi);
      console.log(`DOI ${opsi.doi} dicatat di ${Object.keys(berkas).join(", ")}.`);
    }
    jalankanLangkah(langkahDoi(opsi.doi), { ujiKering: opsi.ujiKering });
    if (!opsi.ujiKering) console.log(`\nSelesai. Lencana DOI tampil di https://github.com/${NAMA_PENUH}`);
    return;
  }

  const versi = opsi.versi || versiDariCitation(baca("CITATION.cff"));
  if (!POLA_VERSI.test(versi)) throw new Error("versi harus berbentuk MAYOR.MINOR.PATCH, misalnya 1.0.0");
  if (!opsi.ujiKering) {
    cobaJalankan(["git", "fetch", "origin", "--tags"]);
    const lokal = cobaJalankan(["git", "rev-parse", "HEAD"]);
    const masalah = periksaSiapRilis({
      bersih: cobaJalankan(["git", "status", "--porcelain"]) === "",
      cabang: cobaJalankan(["git", "branch", "--show-current"]),
      lokal,
      jauh: cobaJalankan(["git", "rev-parse", "origin/main"]),
      tagAda: cobaJalankan(["git", "rev-parse", "--verify", "--quiet", `refs/tags/v${versi}`]) !== null,
      ci: lokal ? statusCI(lokal) : null,
      paksa: opsi.paksa,
    });
    if (masalah.length > 0) {
      console.error("Belum bisa merilis:\n" + masalah.map((m) => `  - ${m}`).join("\n"));
      process.exitCode = 1;
      return;
    }
  }
  console.log(opsi.ujiKering ? "Uji kering: perintah hanya ditampilkan, tidak dijalankan." : `Merilis v${versi}.`);
  jalankanLangkah(langkahTag(versi), { ujiKering: opsi.ujiKering });
  if (opsi.ujiKering) return;
  console.log(`
Tag v${versi} terkirim. Workflow Rilis membuat halaman rilis beserta biner Windows, Linux, macOS, dan SHA256SUMS:
  https://github.com/${NAMA_PENUH}/releases
Zenodo mengarsipkan rilis itu bila sakelarnya sudah menyala. Setelah DOI tampil di zenodo.org, salin DOI
konsep (yang berlaku untuk semua versi) lalu jalankan:
  node alat/rilis.mjs --doi 10.5281/zenodo.NOMOR`);
}

if (dijalankanLangsung(import.meta.url)) {
  try {
    utama();
  } catch (err) {
    console.error(`\nGagal: ${err.message}`);
    process.exitCode = 1;
  }
}
