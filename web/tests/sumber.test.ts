import { describe, expect, it } from "vitest";
import { GalatSumber, sumberDemo, sumberServer } from "../src/lib/sumber";
import { ambilPalsu, dataDemo, detail, info, status } from "./fixture";

describe("sumberServer", () => {
  it("memanggil API dengan parameter yang dienkode", async () => {
    const { ambil, panggilan } = ambilPalsu({
      "/api/status": [200, status()],
      "/api/modul": [200, [info()]],
      "/api/modul/a%20b": [200, [detail()]],
      "/api/cari": [200, []],
    });
    const s = sumberServer("/", ambil);
    expect(s.demo).toBe(false);
    expect((await s.status()).sekolah).toBe("SD Negeri Contoh");
    expect(await s.daftar("IPA", "C")).toHaveLength(1);
    expect(await s.daftar()).toHaveLength(1);
    expect(await s.ambil("a b")).toHaveLength(1);
    expect(await s.cari("air & hujan")).toEqual([]);
    expect(panggilan).toContain("/api/modul?mapel=IPA&fase=C");
    expect(panggilan).toContain("/api/cari?q=air+%26+hujan");
    expect(s.urlBaca(info(), "gambar/siklus air.svg")).toBe(`/baca/${"a".repeat(64)}/gambar/siklus%20air.svg`);
    expect(s.urlRingkasan()).toBe("/api/ringkasan");
  });

  it("meneruskan pesan galat dari server", async () => {
    const { ambil } = ambilPalsu({ "/api/modul/x": [404, { galat: "modul tidak ditemukan" }] });
    const galat = await sumberServer("/", ambil).ambil("x").catch((e: unknown) => e);
    expect(galat).toBeInstanceOf(GalatSumber);
    expect((galat as GalatSumber).kode).toBe(404);
    expect((galat as GalatSumber).message).toBe("modul tidak ditemukan");
  });

  it("memberi pesan umum bila badan galat bukan JSON", async () => {
    const { ambil } = ambilPalsu({ "/api/status": [500, "rusak"] });
    await expect(sumberServer("/", ambil).status()).rejects.toThrow("Server menjawab 500");
  });

  it("memakai fetch global sebagai bawaan", () => {
    expect(sumberServer("/").urlRingkasan()).toBe("/api/ringkasan");
  });
});

describe("sumberDemo", () => {
  const base = "/pustaka-3t-sync/";
  const buat = () => ambilPalsu({ [`${base}demo/data.json`]: [200, dataDemo()] });

  it("memuat data sekali dan menyaring", async () => {
    const { ambil, panggilan } = buat();
    const s = sumberDemo(base, ambil);
    expect(s.demo).toBe(true);
    expect((await s.status()).status.modul).toBe(2);
    expect((await s.daftar()).map((i) => i.mapel)).toEqual(["IPA", "Matematika"]);
    expect(await s.daftar("Matematika", "")).toHaveLength(1);
    expect(await s.daftar("", "Z")).toHaveLength(0);
    expect(await s.ambil("matematika-pecahan")).toHaveLength(1);
    expect((await s.cari("hujan"))[0]?.id).toBe("ipa-siklus-air");
    expect(panggilan).toHaveLength(1);
    expect(s.urlBaca(info(), "index.html")).toBe(`${base}demo/modul/ipa-siklus-air/index.html`);
    expect(s.urlRingkasan()).toBeNull();
  });

  it("menolak modul yang tidak ada", async () => {
    const { ambil } = buat();
    await expect(sumberDemo(base, ambil).ambil("tidak-ada")).rejects.toThrow("modul tidak ditemukan");
  });

  it("memakai fetch global sebagai bawaan", () => {
    expect(sumberDemo(base).urlRingkasan()).toBeNull();
  });
});
