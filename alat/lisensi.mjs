#!/usr/bin/env node
// Menyusun LISENSI-PIHAK-KETIGA.md dan web/public/lisensi-huruf.txt dari dependensi yang ikut terdistribusi.
// Pemakaian:
//   node alat/lisensi.mjs            menulis ulang kedua berkas
//   node alat/lisensi.mjs --periksa  gagal bila salah satu berkas belum mutakhir atau ada lisensi yang belum dikenali
// Membutuhkan Go dan web/node_modules (npm ci di folder web).
import { existsSync, readFileSync, readdirSync, writeFileSync } from "node:fs";
import { join } from "node:path";
import { fileURLToPath } from "node:url";
import { cobaJalankan, dijalankanLangsung, jalankan, uraiArgumen } from "./umum.mjs";

export const NAMA_BERKAS = "LISENSI-PIHAK-KETIGA.md";
export const MODUL_SENDIRI = "github.com/badaruddin-arete/pustaka-3t-sync";
export const BERKAS_HURUF_WEB = join("web", "public", "lisensi-huruf.txt");
export const PAKET_HURUF = join("web", "node_modules", "@fontsource-variable", "plus-jakarta-sans");
const POLA_BERKAS_LISENSI = /^(LICEN[CS]E|COPYING|NOTICE)/i;

/** Mengenali jenis lisensi dari teksnya; mengembalikan daftar SPDX, kosong bila tidak dikenali. */
export function kenaliLisensi(teks) {
  const hasil = [];
  if (/Redistribution\s+and\s+use\s+in\s+source\s+and\s+binary\s+forms/i.test(teks) && /Neither\s+the\s+name/i.test(teks)) hasil.push("BSD-3-Clause");
  if (/Apache License,?\s+Version 2\.0/i.test(teks)) hasil.push("Apache-2.0");
  if (/to\s+deal\s+in\s+the\s+Software\s+without\s+restriction/i.test(teks)) hasil.push("MIT");
  if (/SIL OPEN FONT LICENSE Version 1\.1/i.test(teks)) hasil.push("OFL-1.1");
  return hasil;
}

/**
 * Menyusun isi berkas dari daftar komponen.
 * @param {{nama: string, versi: string, tempat: string, berkas: {nama: string, isi: string}[]}[]} komponen
 */
export function susunBerkas(komponen) {
  const urut = [...komponen].sort((a, b) => a.nama.localeCompare(b.nama));
  const baris = [
    "# Lisensi pihak ketiga",
    "",
    "Kode pustaka-3t-sync dilisensikan di bawah Apache License 2.0 (lihat [`LICENSE`](LICENSE)); dokumentasi",
    "dan materi ajar contoh dilisensikan di bawah CC BY 4.0 (lihat [`LICENSE-CONTENT`](LICENSE-CONTENT)).",
    "Berkas ini mencantumkan komponen pihak ketiga yang ikut terdistribusi di dalam biner `pustaka`",
    "dan antarmuka web, beserta teks lisensinya sebagaimana disyaratkan lisensi masing-masing.",
    "",
    "Berkas ini disusun otomatis oleh `node alat/lisensi.mjs`. Jangan diubah manual.",
    "",
    "| Komponen | Versi | Lisensi | Terdistribusi di |",
    "| --- | --- | --- | --- |",
  ];
  for (const k of urut) {
    const jenis = [...new Set(k.berkas.flatMap((b) => kenaliLisensi(b.isi)))];
    baris.push(`| ${k.nama} | ${k.versi} | ${jenis.length ? jenis.join(", ") : "Belum dikenali"} | ${k.tempat} |`);
  }
  for (const k of urut) {
    baris.push("", `## ${k.nama} ${k.versi}`);
    for (const b of k.berkas) {
      const isi = b.isi.replace(/\r\n/g, "\n").trimEnd();
      const pagar = pagarKode(isi);
      baris.push("", `### ${b.nama}`, "", `${pagar}text`, isi, pagar);
    }
  }
  return `${baris.join("\n")}\n`;
}

/** Pagar blok kode yang lebih panjang dari deretan backtick terpanjang di dalam teks. */
export function pagarKode(teks) {
  const terpanjang = Math.max(0, ...(teks.match(/`+/g) ?? []).map((m) => m.length));
  return "`".repeat(Math.max(3, terpanjang + 1));
}

/** Komponen yang belum dikenali lisensinya. */
export function belumDikenali(komponen) {
  return komponen.filter((k) => k.berkas.flatMap((b) => kenaliLisensi(b.isi)).length === 0).map((k) => k.nama);
}

function bacaBerkasLisensi(dir) {
  return readdirSync(dir)
    .filter((n) => POLA_BERKAS_LISENSI.test(n))
    .sort()
    .map((n) => ({ nama: n, isi: readFileSync(join(dir, n), "utf8") }));
}

/** Mengumpulkan modul Go yang masuk ke biner ./cmd/pustaka beserta berkas lisensinya. */
function komponenGo() {
  const modul = jalankan(["go", "list", "-deps", "-f", "{{if not .Standard}}{{.Module.Path}}{{end}}", "./cmd/..."], { diam: true })
    .split("\n")
    .map((s) => s.trim())
    .filter((s) => s && s !== MODUL_SENDIRI);
  return [...new Set(modul)].map((nama) => {
    const [versi, dir] = jalankan(["go", "list", "-m", "-f", "{{.Version}}\t{{.Dir}}", nama], { diam: true }).split("\t");
    return { nama, versi, tempat: "biner `pustaka`", berkas: bacaBerkasLisensi(dir) };
  });
}

/** Huruf Plus Jakarta Sans yang tertanam di antarmuka web. */
function komponenHuruf(akar) {
  const dir = join(akar, PAKET_HURUF);
  if (!existsSync(dir)) throw new Error("web/node_modules belum ada. Jalankan dulu: cd web && npm ci");
  const versi = JSON.parse(readFileSync(join(dir, "package.json"), "utf8")).version;
  return {
    nama: "Plus Jakarta Sans (huruf)",
    versi,
    tempat: "antarmuka web dan biner `pustaka`",
    berkas: bacaBerkasLisensi(dir),
  };
}

function utama() {
  const opsi = uraiArgumen(process.argv.slice(2));
  if (opsi.bantuan) {
    console.log("Pemakaian: node alat/lisensi.mjs [--periksa]");
    return;
  }
  const akar = fileURLToPath(new URL("..", import.meta.url));
  process.chdir(akar);
  if (cobaJalankan(["go", "version"]) === null) throw new Error("Go belum terpasang.");
  const huruf = komponenHuruf(akar);
  const komponen = [...komponenGo(), huruf];
  const isiHuruf = huruf.berkas.map((b) => b.isi.replace(/\r\n/g, "\n").trimEnd()).join("\n\n") + "\n";
  const tujuanHuruf = join(akar, BERKAS_HURUF_WEB);
  const asing = belumDikenali(komponen);
  const isi = susunBerkas(komponen);
  const tujuan = join(akar, NAMA_BERKAS);
  if (opsi.periksa) {
    const masalah = [];
    if (asing.length) masalah.push(`Lisensi belum dikenali, tinjau manual: ${asing.join(", ")}`);
    if (!existsSync(tujuan) || readFileSync(tujuan, "utf8") !== isi) {
      masalah.push(`${NAMA_BERKAS} belum mutakhir. Jalankan: node alat/lisensi.mjs`);
    }
    if (!existsSync(tujuanHuruf) || readFileSync(tujuanHuruf, "utf8") !== isiHuruf) {
      masalah.push(`${BERKAS_HURUF_WEB} belum mutakhir. Jalankan: node alat/lisensi.mjs`);
    }
    if (masalah.length) {
      console.error(masalah.map((m) => `- ${m}`).join("\n"));
      process.exitCode = 1;
      return;
    }
    console.log(`${NAMA_BERKAS} mutakhir: ${komponen.length} komponen pihak ketiga.`);
    return;
  }
  writeFileSync(tujuan, isi);
  writeFileSync(tujuanHuruf, isiHuruf);
  console.log(`Menulis ${NAMA_BERKAS}: ${komponen.length} komponen pihak ketiga.`);
  if (asing.length) console.log(`Perhatian, lisensi belum dikenali: ${asing.join(", ")}`);
}

if (dijalankanLangsung(import.meta.url)) {
  try {
    utama();
  } catch (err) {
    console.error(`Gagal: ${err.message}`);
    process.exitCode = 1;
  }
}
