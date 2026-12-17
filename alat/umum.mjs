// Fungsi bersama untuk skrip di folder alat.
// Skrip ini dijalankan pemilik repositori di komputernya sendiri.
import { execFileSync } from "node:child_process";
import { resolve } from "node:path";
import { fileURLToPath } from "node:url";

export const PEMILIK = "badaruddin-arete";
export const REPO = "pustaka-3t-sync";
export const NAMA_PENUH = `${PEMILIK}/${REPO}`;
export const ALAMAT_PAGES = `https://${PEMILIK}.github.io/${REPO}/`;

/** Mengurai argumen baris perintah menjadi { ujiKering, paksa, periksa, doi, versi, bantuan }. */
export function uraiArgumen(argv) {
  const hasil = { ujiKering: false, paksa: false, periksa: false, doi: "", versi: "", bantuan: false };
  for (let i = 0; i < argv.length; i++) {
    const a = argv[i];
    if (a === "--uji-kering") hasil.ujiKering = true;
    else if (a === "--paksa") hasil.paksa = true;
    else if (a === "--periksa") hasil.periksa = true;
    else if (a === "--bantuan" || a === "-h" || a === "--help") hasil.bantuan = true;
    else if (a === "--doi" || a === "--versi") {
      const nilai = argv[i + 1];
      if (!nilai || nilai.startsWith("--")) throw new Error(`${a} membutuhkan nilai`);
      hasil[a.slice(2)] = nilai;
      i++;
    } else throw new Error(`argumen tidak dikenal: ${a}`);
  }
  return hasil;
}

/** Menampilkan perintah dalam bentuk yang dapat disalin ke terminal. */
export function tampilkan(perintah) {
  return perintah
    .map((b) => (/^[\w@%+=:,./-]+$/.test(b) ? b : `"${b.replaceAll('"', '\\"')}"`))
    .join(" ");
}

/**
 * Menjalankan langkah satu per satu. Setiap langkah: { judul, perintah, bolehGagal, saatGagal }.
 * Pada uji kering, perintah hanya ditampilkan.
 */
export function jalankanLangkah(langkah, { ujiKering, jalan = jalankan, cetak = console.log } = {}) {
  const hasil = [];
  langkah.forEach((l, i) => {
    cetak(`\n[${i + 1}/${langkah.length}] ${l.judul}`);
    cetak(`  > ${tampilkan(l.perintah)}`);
    if (ujiKering) {
      hasil.push({ judul: l.judul, status: "uji-kering" });
      return;
    }
    try {
      jalan(l.perintah);
      hasil.push({ judul: l.judul, status: "berhasil" });
    } catch (err) {
      if (!l.bolehGagal) throw new Error(`Langkah "${l.judul}" gagal: ${err.message}`, { cause: err });
      cetak(`  ! ${l.saatGagal ?? "Langkah ini gagal dan dilewati."}`);
      hasil.push({ judul: l.judul, status: "dilewati" });
    }
  });
  return hasil;
}

/** Menjalankan perintah dan mengembalikan keluarannya sebagai teks. */
export function jalankan(perintah, { diam = false } = {}) {
  const [program, ...args] = perintah;
  return execFileSync(program, args, {
    encoding: "utf8",
    stdio: diam ? ["ignore", "pipe", "pipe"] : ["ignore", "pipe", "inherit"],
  }).trim();
}

/** Menjalankan perintah dan mengembalikan null bila gagal. */
export function cobaJalankan(perintah) {
  try {
    return jalankan(perintah, { diam: true });
  } catch {
    return null;
  }
}

/** Benar bila modul dijalankan langsung dengan `node alat/<nama>.mjs`. */
export function dijalankanLangsung(metaUrl, argv1 = process.argv[1], platform = process.platform) {
  if (!argv1) return false;
  const a = fileURLToPath(metaUrl);
  const b = resolve(argv1);
  return platform === "win32" ? a.toLowerCase() === b.toLowerCase() : a === b;
}
