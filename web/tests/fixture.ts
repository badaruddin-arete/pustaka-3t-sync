import type { DataDemo, DetailModul, InfoModul, ResponStatus } from "../src/lib/jenis";

export function info(sebagian: Partial<InfoModul> = {}): InfoModul {
  return {
    id: "ipa-siklus-air",
    hash: "a".repeat(64),
    versi: "1.0.0",
    judul: "Siklus Air di Sekitar Kita",
    mapel: "IPA",
    fase: "C",
    ringkasan: "Menguap, mengembun, lalu turun sebagai hujan.",
    utama: "index.html",
    diterbitkan: "2026-12-16T00:00:00Z",
    jumlah_berkas: 2,
    ukuran: 2048,
    konflik: false,
    ...sebagian,
  };
}

export function detail(sebagian: Partial<InfoModul> = {}): DetailModul {
  return {
    info: info(sebagian),
    berkas: [
      { jalur: "index.html", sha256: "b".repeat(64), ukuran: 1500, mime: "text/html; charset=utf-8" },
      { jalur: "gambar/siklus air.svg", sha256: "c".repeat(64), ukuran: 548, mime: "image/svg+xml" },
    ],
  };
}

export function status(sebagian: Partial<ResponStatus["status"]> = {}): ResponStatus {
  return {
    sekolah: "SD Negeri Contoh",
    versi: "1.0.0",
    status: {
      modul: 2,
      varian: 2,
      objek: 4,
      ukuran_asli: 4096,
      ukuran_zstd: 1500,
      konflik: [],
      mapel: ["IPA", "Matematika"],
      fase: ["B", "C"],
      riwayat: [],
      ...sebagian,
    },
  };
}

export function dataDemo(): DataDemo {
  return {
    status: status(),
    modul: [
      { detail: detail(), teks: "Air laut menguap karena panas matahari lalu menjadi awan dan turun sebagai hujan." },
      {
        detail: detail({
          id: "matematika-pecahan",
          hash: "d".repeat(64),
          judul: "Pecahan Senilai",
          mapel: "Matematika",
          fase: "B",
          ringkasan: "Membandingkan pecahan dengan potongan kue.",
        }),
        teks: "Pecahan senilai menunjukkan bagian yang sama besar. Satu per dua sama dengan dua per empat.",
      },
    ],
  };
}

/** Membuat fungsi ambil palsu dari peta URL ke [status, badan]. */
export function ambilPalsu(peta: Record<string, [number, unknown]>) {
  const panggilan: string[] = [];
  const ambil = (url: string): Promise<Response> => {
    panggilan.push(url);
    const jawab = peta[url.split("?")[0] ?? url] ?? [404, { galat: "tidak ditemukan" }];
    const badan = typeof jawab[1] === "string" ? jawab[1] : JSON.stringify(jawab[1]);
    return Promise.resolve(new Response(badan, { status: jawab[0], headers: { "Content-Type": "application/json" } }));
  };
  return { ambil, panggilan };
}
