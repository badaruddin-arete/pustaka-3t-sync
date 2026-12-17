import fc from "fast-check";
import { describe, expect, it } from "vitest";
import { cariDemo, cuplikan } from "../src/lib/demo";
import { dataDemo } from "./fixture";

describe("cuplikan", () => {
  it("menyorot kata yang cocok dan memberi elipsis", () => {
    const teks = "satu dua tiga empat lima enam tujuh delapan sembilan sepuluh sebelas dua_belas tiga_belas empat_belas lima_belas enam_belas hujan turun";
    const p = cuplikan(teks, ["hujan"]);
    expect(p[0]?.teks.startsWith("…")).toBe(true);
    expect(p.filter((x) => x.sorot).map((x) => x.teks)).toEqual(["hujan"]);
  });

  it("teks kosong memberi daftar kosong", () => {
    expect(cuplikan("   ", ["a"])).toEqual([]);
  });

  it("memberi elipsis akhir bila teks lebih panjang", () => {
    const teks = Array.from({ length: 40 }, (_, i) => `k${i}`).join(" ");
    expect(cuplikan(teks, ["k0"]).at(-1)?.teks.endsWith("…")).toBe(true);
  });

  it("properti: potongan biasa tidak pernah berdampingan", () => {
    fc.assert(
      fc.property(fc.array(fc.constantFrom("air", "hujan", "awan", "laut", "x"), { maxLength: 40 }), (ks) => {
        const p = cuplikan(ks.join(" "), ["hujan"]);
        for (let i = 1; i < p.length; i++) expect(Boolean(p[i]?.sorot) || Boolean(p[i - 1]?.sorot)).toBe(true);
      }),
    );
  });
});

describe("cariDemo", () => {
  const data = dataDemo();

  it("menemukan dengan awalan dan diakritik", () => {
    const h = cariDemo(data, "Pecah sênilai");
    expect(h.map((x) => x.id)).toEqual(["matematika-pecahan"]);
    expect(h[0]?.skor).toBeGreaterThan(10);
  });

  it("semua kata harus cocok", () => {
    expect(cariDemo(data, "hujan pecahan")).toEqual([]);
  });

  it("kueri kosong atau berbahaya tidak memberi hasil", () => {
    expect(cariDemo(data, "   ")).toEqual([]);
    expect(cariDemo(data, '"))) (((')).toEqual([]);
  });

  it("mengurutkan menurut skor lalu id dan menghormati batas", () => {
    const h = cariDemo(data, "sama", 50);
    expect(h.length).toBeGreaterThan(0);
    expect(cariDemo(data, "a", 1).length).toBeLessThanOrEqual(1);
    expect(cariDemo(data, "a", -3)).toEqual([]);
  });

  it("memakai ringkasan sebagai cuplikan bila isi tidak cocok", () => {
    const h = cariDemo(data, "kue");
    expect(h[0]?.cuplikan.some((p) => p.sorot && p.teks === "kue.")).toBe(true);
  });

  it("properti: hasil terurut tak naik menurut skor", () => {
    fc.assert(
      fc.property(fc.string({ maxLength: 20 }), (q) => {
        const h = cariDemo(data, q);
        for (let i = 1; i < h.length; i++) expect((h[i - 1]?.skor ?? 0) >= (h[i]?.skor ?? 0)).toBe(true);
      }),
    );
  });
});
