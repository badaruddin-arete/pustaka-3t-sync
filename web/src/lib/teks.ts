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

/**
 * Jenjang sekolah menurut fase Kurikulum Merdeka. Warnanya mengikuti seragam
 * nasional (SD merah, SMP biru, SMA/SMK abu-abu) sehingga mudah dikenali guru
 * dan siswa. Kontras setiap warna terhadap putih memenuhi WCAG AA.
 */
export const JENJANG = {
  SD: { nama: "SD", warna: "#B42318" },
  SMP: { nama: "SMP", warna: "#1D4E89" },
  SMA: { nama: "SMA/SMK", warna: "#4F5B66" },
  LAIN: { nama: "Lainnya", warna: "#6B7280" },
} as const;

export type Jenjang = (typeof JENJANG)[keyof typeof JENJANG];

/** Memetakan fase A–F ke jenjang; fase tak dikenal menjadi "Lainnya". */
export function jenjangFase(fase: string): Jenjang {
  switch (fase.trim().toUpperCase()) {
    case "A":
    case "B":
    case "C":
      return JENJANG.SD;
    case "D":
      return JENJANG.SMP;
    case "E":
    case "F":
      return JENJANG.SMA;
    default:
      return JENJANG.LAIN;
  }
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
