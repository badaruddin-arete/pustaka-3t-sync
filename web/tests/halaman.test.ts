import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { dataDemo, detail, info, status } from "./fixture";

type Peta = Record<string, [number, unknown]>;

function pasangFetch(peta: Peta): string[] {
  const panggilan: string[] = [];
  vi.stubGlobal("fetch", (url: string) => {
    panggilan.push(url);
    const jawab = peta[url.split("?")[0] ?? url] ?? [404, { galat: "tidak ditemukan" }];
    return Promise.resolve(new Response(JSON.stringify(jawab[1]), { status: jawab[0] }));
  });
  return panggilan;
}

function bukaHalaman(html: string, cari = ""): void {
  document.body.innerHTML = `<small id="nama-sekolah"></small><p id="pita-demo" hidden></p>${html}`;
  window.history.replaceState(null, "", `/${cari}`);
}

const BERANDA = `<form id="form-cari"><input id="kotak-cari"></form>
<div id="ringkasan-angka"></div><div id="saring"></div><h2 id="judul-hasil"></h2><div id="hasil"></div>`;

async function tunggu(syarat: () => boolean): Promise<void> {
  await vi.waitFor(() => {
    if (!syarat()) throw new Error("belum");
  });
}

beforeEach(() => {
  vi.resetModules();
});

afterEach(() => {
  vi.unstubAllGlobals();
  vi.unstubAllEnvs();
  vi.useRealTimers();
});

describe("beranda", () => {
  it("menampilkan angka, saringan, kartu, dan konflik", async () => {
    const panggilan = pasangFetch({
      "/api/status": [200, status({ konflik: ["ipa-siklus-air"] })],
      "/api/modul": [200, [info(), info({ id: "m2", mapel: "Matematika", hash: "d".repeat(64) })]],
    });
    bukaHalaman(BERANDA);
    const { mulaiBeranda } = await import("../src/lib/beranda");
    await mulaiBeranda();
    expect(document.getElementById("nama-sekolah")?.textContent).toBe("SD Negeri Contoh");
    expect(document.querySelectorAll(".angka")).toHaveLength(4);
    expect(document.getElementById("ringkasan-angka")?.textContent).toContain("dua isi berbeda");
    expect(document.querySelectorAll("#hasil .kartu")).toHaveLength(2);
    expect(document.getElementById("judul-hasil")?.textContent).toBe("Semua modul (2)");

    const chipIPA = [...document.querySelectorAll<HTMLButtonElement>("#saring .chip")].find((b) => b.textContent === "IPA");
    chipIPA?.click();
    await tunggu(() => panggilan.some((u) => u.includes("mapel=IPA")));
    const chipFase = [...document.querySelectorAll<HTMLButtonElement>("#saring .chip")].find((b) => b.textContent === "Fase C");
    chipFase?.click();
    await tunggu(() => panggilan.some((u) => u.includes("mapel=IPA&fase=C")));
    [...document.querySelectorAll<HTMLButtonElement>("#saring .chip")].find((b) => b.textContent === "Semua fase")?.click();
    [...document.querySelectorAll<HTMLButtonElement>("#saring .chip")].find((b) => b.textContent === "Semua mapel")?.click();
    await tunggu(() => document.querySelector('#saring .chip[aria-pressed="true"]')?.textContent === "Semua mapel");
  });

  it("mencari lewat formulir dan ketikan, lalu kembali ke daftar", async () => {
    const cari = [{ ...info(), cuplikan: [{ teks: "hujan", sorot: true }], skor: 3 }];
    const panggilan = pasangFetch({ "/api/status": [200, status()], "/api/modul": [200, []], "/api/cari": [200, cari] });
    bukaHalaman(BERANDA);
    const { mulaiBeranda } = await import("../src/lib/beranda");
    await mulaiBeranda();
    expect(document.getElementById("hasil")?.textContent).toContain("Tidak ada modul");

    const kotak = document.getElementById("kotak-cari") as HTMLInputElement;
    kotak.value = "hujan";
    document.getElementById("form-cari")?.dispatchEvent(new Event("submit", { cancelable: true }));
    await tunggu(() => document.querySelector("#hasil mark")?.textContent === "hujan");
    expect(document.getElementById("judul-hasil")?.textContent).toBe('Hasil pencarian "hujan" (1)');

    vi.useFakeTimers();
    kotak.value = "";
    kotak.dispatchEvent(new Event("input"));
    await vi.advanceTimersByTimeAsync(250);
    vi.useRealTimers();
    await tunggu(() => document.getElementById("judul-hasil")?.textContent === "Semua modul (0)");
    expect(panggilan.filter((u) => u.startsWith("/api/cari"))).toHaveLength(1);
  });

  it("membaca kueri dari alamat dan melaporkan galat", async () => {
    pasangFetch({ "/api/status": [500, { galat: "basis data terkunci" }], "/api/cari": [500, { galat: "kueri gagal" }] });
    bukaHalaman(BERANDA, "?q=air");
    const { mulaiBeranda } = await import("../src/lib/beranda");
    await mulaiBeranda();
    expect(document.getElementById("ringkasan-angka")?.textContent).toContain("basis data terkunci");
    expect(document.getElementById("hasil")?.textContent).toContain("Pencarian gagal: kueri gagal");
    expect((document.getElementById("kotak-cari") as HTMLInputElement).value).toBe("air");
  });

  it("melaporkan galat daftar", async () => {
    pasangFetch({ "/api/status": [200, status()], "/api/modul": [503, {}] });
    bukaHalaman(BERANDA);
    const { mulaiBeranda } = await import("../src/lib/beranda");
    await mulaiBeranda();
    expect(document.getElementById("hasil")?.textContent).toContain("Gagal memuat modul: Server menjawab 503");
  });

  it("berhenti bila elemen wajib hilang", async () => {
    pasangFetch({});
    bukaHalaman("");
    const { mulaiBeranda } = await import("../src/lib/beranda");
    await expect(mulaiBeranda()).rejects.toThrow("elemen #kotak-cari tidak ada");
  });

  it("mode demo memuat data statis dan menampilkan pita", async () => {
    vi.stubEnv("PUBLIC_MODE", "demo");
    pasangFetch({ "/demo/data.json": [200, dataDemo()] });
    bukaHalaman(BERANDA, "?q=pecahan");
    const { mulaiBeranda } = await import("../src/lib/beranda");
    await mulaiBeranda();
    expect((document.getElementById("pita-demo") as HTMLElement).hidden).toBe(false);
    expect(document.querySelectorAll("#hasil .kartu")).toHaveLength(1);
  });
});

describe("baca", () => {
  const BACA = '<article id="modul"></article>';

  it("menampilkan modul dengan bingkai bersandbox dan daftar berkas", async () => {
    pasangFetch({ "/api/modul/ipa-siklus-air": [200, [detail()]] });
    bukaHalaman(BACA, "?id=ipa-siklus-air");
    const { mulaiBaca } = await import("../src/lib/baca");
    await mulaiBaca();
    const bingkai = document.querySelector("iframe");
    expect(bingkai?.getAttribute("sandbox")).toBe("allow-scripts allow-popups");
    expect(bingkai?.getAttribute("src")).toBe(`/baca/${"a".repeat(64)}/index.html`);
    expect(document.querySelectorAll(".daftar-berkas li")).toHaveLength(2);
    expect(document.title).toContain("Siklus Air");
    expect(document.body.textContent).toContain("16 Desember 2026");
  });

  it("memberi pilihan isi bila versi sama berkonflik", async () => {
    const v2 = detail({ hash: "e".repeat(64), konflik: true });
    pasangFetch({ "/api/modul/ipa-siklus-air": [200, [detail({ konflik: true }), v2]] });
    bukaHalaman(BACA, `?id=ipa-siklus-air&h=${"e".repeat(64)}`);
    const { mulaiBaca } = await import("../src/lib/baca");
    await mulaiBaca();
    const tombol = [...document.querySelectorAll<HTMLButtonElement>("#modul .chip")];
    expect(tombol).toHaveLength(2);
    expect(tombol[1]?.getAttribute("aria-pressed")).toBe("true");
    tombol[0]?.click();
    expect(document.querySelector("iframe")?.getAttribute("src")).toContain("a".repeat(64));
  });

  it("melaporkan modul yang belum dipilih atau tidak ada", async () => {
    pasangFetch({});
    bukaHalaman(BACA);
    let m = await import("../src/lib/baca");
    await m.mulaiBaca();
    expect(document.body.textContent).toContain("Modul belum dipilih");

    vi.resetModules();
    bukaHalaman(BACA, "?id=hilang");
    m = await import("../src/lib/baca");
    await m.mulaiBaca();
    expect(document.body.textContent).toContain("Modul tidak dapat dibuka: tidak ditemukan");
  });

  it("diam bila wadah tidak ada", async () => {
    pasangFetch({});
    bukaHalaman("", "?id=x");
    const { mulaiBaca } = await import("../src/lib/baca");
    await expect(mulaiBaca()).resolves.toBeUndefined();
  });
});

describe("sinkron", () => {
  const SINKRON = '<a id="unduh-ringkasan" href="#">unduh</a><div id="riwayat"></div>';

  it("mengisi tautan ringkasan dan tabel riwayat", async () => {
    const riwayat = [
      { waktu: "2026-12-16T03:00:00Z", jenis: "impor", keterangan: "paket dari pusat", baru: 5, diperbarui: 0, konflik: 0 },
      { waktu: "2026-12-16T04:00:00Z", jenis: "lain", keterangan: "x", baru: 0, diperbarui: 1, konflik: 1 },
    ];
    pasangFetch({ "/api/status": [200, status({ riwayat })] });
    bukaHalaman(SINKRON);
    const { mulaiSinkron } = await import("../src/lib/sinkron");
    await mulaiSinkron();
    expect(document.getElementById("unduh-ringkasan")?.getAttribute("href")).toBe("/api/ringkasan");
    const baris = document.querySelectorAll("#riwayat tbody tr");
    expect(baris).toHaveLength(2);
    expect(baris[0]?.textContent).toContain("Diterima");
    expect(baris[1]?.textContent).toContain("lain");
  });

  it("menyembunyikan unduhan di mode demo dan memberi pesan riwayat kosong", async () => {
    vi.stubEnv("PUBLIC_MODE", "demo");
    pasangFetch({ "/demo/data.json": [200, dataDemo()] });
    bukaHalaman(SINKRON);
    const { mulaiSinkron } = await import("../src/lib/sinkron");
    await mulaiSinkron();
    expect((document.getElementById("unduh-ringkasan") as HTMLElement).hidden).toBe(true);
    expect(document.getElementById("riwayat")?.textContent).toContain("Belum ada sinkronisasi");
  });

  it("melaporkan galat dan diam tanpa wadah", async () => {
    pasangFetch({ "/api/status": [500, { galat: "mati" }] });
    bukaHalaman(SINKRON);
    let m = await import("../src/lib/sinkron");
    await m.mulaiSinkron();
    expect(document.getElementById("riwayat")?.textContent).toContain("Riwayat tidak dapat dimuat: mati");

    vi.resetModules();
    bukaHalaman("");
    m = await import("../src/lib/sinkron");
    await expect(m.mulaiSinkron()).resolves.toBeUndefined();
  });
});
