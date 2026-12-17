/** Fungsi murni untuk teks antarmuka. Semua dapat diuji tanpa peramban. */

export const KATA_KUERI_MAKS = 12;
export const PANJANG_KATA_MAKS = 48;
export const PANJANG_MASUK_MAKS = 512;

const pengode = new TextEncoder();

/** Memotong string menjadi paling banyak n bita UTF-8 tanpa memutus karakter. */
export function potongUtf8(s: string, n: number): string {
  if (pengode.encode(s).length <= n) return s;
  let hasil = "";
  let panjang = 0;
  for (const c of s) {
    const p = pengode.encode(c).length;
    if (panjang + p > n) break;
    hasil += c;
    panjang += p;
  }
  return hasil;
}

/**
 * Memecah masukan menjadi kata huruf kecil yang unik. Aturannya sama dengan
 * inti.KataKueri di Go sehingga mode demo dan server memberi hasil serupa.
 */
export function kataKueri(masukan: string): string[] {
  const potong = potongUtf8(masukan, PANJANG_MASUK_MAKS);
  const pisah = potong.split(/[^\p{L}\p{Nd}]+/u).filter((k) => k !== "");
  const hasil: string[] = [];
  const terlihat = new Set<string>();
  for (const mentah of pisah) {
    const k = potongUtf8(mentah.toLowerCase(), PANJANG_KATA_MAKS);
    if (k === "" || terlihat.has(k)) continue;
    terlihat.add(k);
    hasil.push(k);
    if (hasil.length === KATA_KUERI_MAKS) break;
  }
  return hasil;
}

/** Menghapus tanda diakritik dan mengecilkan huruf, seperti remove_diacritics FTS5. */
export function normal(s: string): string {
  return s.normalize("NFD").replace(/\p{M}+/gu, "").toLowerCase();
}

const SATUAN = ["B", "KB", "MB", "GB"] as const;

/** Menulis ukuran berkas dengan koma desimal, misalnya "1,5 MB". */
export function formatUkuran(n: number): string {
  if (!Number.isFinite(n) || n < 0) return "0 B";
  let f = n;
  let i = 0;
  while (f >= 1024 && i < SATUAN.length - 1) {
    f /= 1024;
    i++;
  }
  if (i === 0) return `${Math.round(n)} B`;
  return `${f.toFixed(1).replace(".", ",")} ${SATUAN[i]}`;
}

/** Palet warna mapel: cerah, kontras teks gelap memenuhi WCAG AA. */
export const PALET = [
  { latar: "#D0EBFF", garis: "#4DABF7", teks: "#0B3A66" },
  { latar: "#D3F9D8", garis: "#40C057", teks: "#1B4D2A" },
  { latar: "#FFF3BF", garis: "#FAB005", teks: "#5C3D00" },
  { latar: "#FFE3E3", garis: "#FA5252", teks: "#6B1414" },
  { latar: "#E5DBFF", garis: "#7950F2", teks: "#33186B" },
  { latar: "#C5F6FA", garis: "#15AABF", teks: "#0B4650" },
  { latar: "#FFE8CC", garis: "#FD7E14", teks: "#6B3100" },
  { latar: "#F3D9FA", garis: "#BE4BDB", teks: "#5A1A6B" },
] as const;

export type Warna = (typeof PALET)[number];

/** Memilih warna tetap untuk sebuah mapel dari hash FNV-1a namanya. */
export function warnaMapel(mapel: string): Warna {
  let h = 0x811c9dc5;
  for (const b of pengode.encode(normal(mapel.trim()))) {
    h ^= b;
    h = Math.imul(h, 0x01000193) >>> 0;
  }
  return PALET[h % PALET.length] as Warna;
}

const BULAN = [
  "Januari", "Februari", "Maret", "April", "Mei", "Juni",
  "Juli", "Agustus", "September", "Oktober", "November", "Desember",
] as const;

/** Mengubah tanggal RFC 3339 menjadi "16 Desember 2026" (UTC). */
export function tanggalIndonesia(rfc3339: string): string {
  const t = new Date(rfc3339);
  if (Number.isNaN(t.getTime())) return rfc3339;
  return `${t.getUTCDate()} ${BULAN[t.getUTCMonth()]} ${t.getUTCFullYear()}`;
}

/** Keterangan fase Kurikulum Merdeka untuk label kartu. */
export function labelFase(fase: string): string {
  const kelas: Record<string, string> = {
    A: "kelas 1–2", B: "kelas 3–4", C: "kelas 5–6", D: "kelas 7–9", E: "kelas 10", F: "kelas 11–12",
  };
  const k = kelas[fase];
  return k ? `Fase ${fase} (${k})` : `Fase ${fase}`;
}
