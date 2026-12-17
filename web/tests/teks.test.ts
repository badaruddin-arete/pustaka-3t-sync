import fc from "fast-check";
import { describe, expect, it } from "vitest";
import {
  KATA_KUERI_MAKS,
  JENJANG,
  PANJANG_KATA_MAKS,
  formatUkuran,
  jenjangFase,
  kataKueri,
  labelFase,
  normal,
  potongUtf8,
  tanggalIndonesia,
} from "../src/lib/teks";

const bita = (s: string) => new TextEncoder().encode(s).length;

describe("potongUtf8", () => {
  it("tidak memutus karakter multibita", () => {
    expect(potongUtf8("é", 1)).toBe("");
    expect(potongUtf8("aé", 2)).toBe("a");
    expect(potongUtf8("abc", 10)).toBe("abc");
  });

  it("properti: hasil adalah awalan dan muat dalam batas", () => {
    fc.assert(
      fc.property(fc.string({ unit: "grapheme" }), fc.nat(64), (s, n) => {
        const p = potongUtf8(s, n);
        expect(s.startsWith(p)).toBe(true);
        expect(bita(p)).toBeLessThanOrEqual(Math.max(n, bita(s) <= n ? bita(s) : 0));
      }),
    );
  });
});

describe("kataKueri", () => {
  it("memecah, mengecilkan, dan membuang duplikat", () => {
    expect(kataKueri("Air  HUJAN, air! (siklus)")).toEqual(["air", "hujan", "siklus"]);
  });

  it("mengabaikan sintaks FTS5 berbahaya", () => {
    expect(kataKueri('"))) OR NEAR(')).toEqual(["or", "near"]);
    expect(kataKueri("***")).toEqual([]);
  });

  it("memotong kata panjang dan jumlah kata", () => {
    expect(kataKueri("x".repeat(100))[0]).toHaveLength(PANJANG_KATA_MAKS);
    const banyak = Array.from({ length: 30 }, (_, i) => `kata${i}`).join(" ");
    expect(kataKueri(banyak)).toHaveLength(KATA_KUERI_MAKS);
  });

  it("properti: kata unik, huruf kecil, hanya huruf atau angka, dalam batas", () => {
    fc.assert(
      fc.property(fc.string({ unit: "grapheme", maxLength: 300 }), (s) => {
        const k = kataKueri(s);
        expect(new Set(k).size).toBe(k.length);
        expect(k.length).toBeLessThanOrEqual(KATA_KUERI_MAKS);
        for (const w of k) {
          expect(w).toBe(w.toLowerCase());
          expect(w).toMatch(/^[\p{L}\p{Nd}]+$/u);
          expect(bita(w)).toBeLessThanOrEqual(PANJANG_KATA_MAKS);
        }
      }),
    );
  });

  it("properti: idempoten terhadap gabungan hasilnya sendiri", () => {
    fc.assert(
      fc.property(fc.string({ maxLength: 200 }), (s) => {
        const k = kataKueri(s);
        expect(kataKueri(k.join(" "))).toEqual(k);
      }),
    );
  });
});

describe("normal", () => {
  it("menghapus diakritik", () => {
    expect(normal("Éxposé Kopi")).toBe("expose kopi");
  });
});

describe("formatUkuran", () => {
  it("memakai koma desimal", () => {
    expect(formatUkuran(0)).toBe("0 B");
    expect(formatUkuran(512)).toBe("512 B");
    expect(formatUkuran(1536)).toBe("1,5 KB");
    expect(formatUkuran(5 * 1024 * 1024)).toBe("5,0 MB");
    expect(formatUkuran(3 * 1024 ** 4)).toBe("3072,0 GB");
    expect(formatUkuran(-1)).toBe("0 B");
    expect(formatUkuran(Number.NaN)).toBe("0 B");
  });

  it("properti: selalu angka lalu satuan yang dikenal", () => {
    fc.assert(
      fc.property(fc.double({ min: 0, max: 1e15, noNaN: true }), (n) => {
        expect(formatUkuran(n)).toMatch(/^\d+(,\d)? (B|KB|MB|GB)$/);
      }),
    );
  });
});

describe("jenjangFase", () => {
  it("memetakan fase ke jenjang sekolah", () => {
    expect(jenjangFase("A")).toBe(JENJANG.SD);
    expect(jenjangFase(" c ")).toBe(JENJANG.SD);
    expect(jenjangFase("D")).toBe(JENJANG.SMP);
    expect(jenjangFase("E")).toBe(JENJANG.SMA);
    expect(jenjangFase("F")).toBe(JENJANG.SMA);
    expect(jenjangFase("Z")).toBe(JENJANG.LAIN);
  });

  it("properti: selalu salah satu jenjang dengan warna heksadesimal", () => {
    const semua = Object.values(JENJANG);
    fc.assert(
      fc.property(fc.string(), (s) => {
        const j = jenjangFase(s);
        expect(semua).toContain(j);
        expect(j.warna).toMatch(/^#[0-9A-F]{6}$/);
      }),
    );
  });
});

describe("tanggal dan fase", () => {
  it("menulis tanggal Indonesia", () => {
    expect(tanggalIndonesia("2026-12-16T00:00:00Z")).toBe("16 Desember 2026");
    expect(tanggalIndonesia("bukan tanggal")).toBe("bukan tanggal");
  });

  it("memberi keterangan kelas", () => {
    expect(labelFase("C")).toBe("Fase C (kelas 5–6)");
    expect(labelFase("Z")).toBe("Fase Z");
  });
});
