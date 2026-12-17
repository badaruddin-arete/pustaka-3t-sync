import type { DataDemo, HasilCari, Potongan } from "./jenis";
import { kataKueri, normal } from "./teks";

const PANJANG_CUPLIKAN = 16;

interface Token {
  asli: string;
  normal: string;
}

function token(s: string): Token[] {
  return s
    .split(/\s+/u)
    .filter((t) => t !== "")
    .map((t) => ({ asli: t, normal: normal(t).replace(/[^\p{L}\p{Nd}]+/gu, "") }));
}

function cocok(t: Token, kata: string[]): boolean {
  return t.normal !== "" && kata.some((k) => t.normal.startsWith(k));
}

function hitung(teks: Token[], kata: string[]): number {
  return teks.reduce((n, t) => n + (cocok(t, kata) ? 1 : 0), 0);
}

/** Menyusun cuplikan sekitar kecocokan pertama, dengan kata yang cocok disorot. */
export function cuplikan(teks: string, kata: string[]): Potongan[] {
  const ts = token(teks);
  if (ts.length === 0) return [];
  const pertama = Math.max(0, ts.findIndex((t) => cocok(t, kata)));
  const awal = Math.max(0, pertama - 4);
  const jendela = ts.slice(awal, awal + PANJANG_CUPLIKAN);
  const hasil: Potongan[] = [];
  if (awal > 0) hasil.push({ teks: "…" });
  jendela.forEach((t, i) => {
    const pemisah = i === 0 ? "" : " ";
    if (cocok(t, kata)) {
      if (pemisah) hasil.push({ teks: pemisah });
      hasil.push({ teks: t.asli, sorot: true });
    } else {
      hasil.push({ teks: pemisah + t.asli });
    }
  });
  if (awal + PANJANG_CUPLIKAN < ts.length) hasil.push({ teks: "…" });
  // Gabungkan potongan biasa yang berdampingan.
  return hasil.reduce<Potongan[]>((acc, p) => {
    const akhir = acc.at(-1);
    if (akhir && !akhir.sorot && !p.sorot) akhir.teks += p.teks;
    else acc.push({ ...p });
    return acc;
  }, []);
}

/**
 * Mencari modul di data demo. Seperti FTS5 dengan kueri awalan: setiap kata
 * harus menjadi awalan suatu kata di judul, ringkasan, atau isi. Skor meniru
 * bobot bm25 server (judul 10, ringkasan 5, isi 1); makin besar makin relevan.
 */
export function cariDemo(data: DataDemo, masukan: string, batas = 50): HasilCari[] {
  const kata = kataKueri(masukan).map(normal);
  if (kata.length === 0) return [];
  const hasil: HasilCari[] = [];
  for (const { detail, teks } of data.modul) {
    const judul = token(detail.info.judul);
    const ringkasan = token(detail.info.ringkasan);
    const isi = token(teks);
    const semua = [...judul, ...ringkasan, ...isi];
    if (!kata.every((k) => semua.some((t) => t.normal.startsWith(k)))) continue;
    const skor = 10 * hitung(judul, kata) + 5 * hitung(ringkasan, kata) + hitung(isi, kata);
    const sumber = hitung(isi, kata) > 0 ? teks : detail.info.ringkasan;
    hasil.push({ ...detail.info, cuplikan: cuplikan(sumber, kata), skor });
  }
  hasil.sort((a, b) => b.skor - a.skor || a.id.localeCompare(b.id));
  return hasil.slice(0, Math.max(0, batas));
}
