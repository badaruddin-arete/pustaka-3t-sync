import { cariDemo } from "./demo";
import type { DataDemo, DetailModul, HasilCari, InfoModul, ResponStatus } from "./jenis";

/** Sumber data antarmuka: server pustaka di LAN, atau data statis mode demo. */
export interface Sumber {
  readonly demo: boolean;
  status(): Promise<ResponStatus>;
  daftar(mapel?: string, fase?: string): Promise<InfoModul[]>;
  ambil(id: string): Promise<DetailModul[]>;
  cari(q: string): Promise<HasilCari[]>;
  urlBaca(info: InfoModul, jalur: string): string;
  urlRingkasan(): string | null;
}

export class GalatSumber extends Error {
  constructor(
    message: string,
    readonly kode: number,
  ) {
    super(message);
    this.name = "GalatSumber";
  }
}

type Ambil = (url: string) => Promise<Response>;

function enkodeJalur(jalur: string): string {
  return jalur.split("/").map(encodeURIComponent).join("/");
}

async function json<T>(ambil: Ambil, url: string): Promise<T> {
  const r = await ambil(url);
  if (!r.ok) {
    let pesan = `Server menjawab ${r.status}`;
    try {
      const isi = (await r.json()) as { galat?: string };
      if (isi.galat) pesan = isi.galat;
    } catch {
      // Badan bukan JSON; pakai pesan umum.
    }
    throw new GalatSumber(pesan, r.status);
  }
  return (await r.json()) as T;
}

/** Sumber yang membaca API server Go. */
export function sumberServer(base: string, ambil: Ambil = (u) => fetch(u)): Sumber {
  const api = (p: string) => `${base}api/${p}`;
  return {
    demo: false,
    status: () => json(ambil, api("status")),
    daftar: (mapel = "", fase = "") =>
      json(ambil, api(`modul?${new URLSearchParams({ mapel, fase }).toString()}`)),
    ambil: (id) => json(ambil, api(`modul/${encodeURIComponent(id)}`)),
    cari: (q) => json(ambil, api(`cari?${new URLSearchParams({ q }).toString()}`)),
    urlBaca: (info, jalur) => `${base}baca/${info.hash}/${enkodeJalur(jalur)}`,
    urlRingkasan: () => api("ringkasan"),
  };
}

/** Sumber statis untuk GitHub Pages: memuat data contoh sekali. */
export function sumberDemo(base: string, ambil: Ambil = (u) => fetch(u)): Sumber {
  let data: Promise<DataDemo> | null = null;
  const muat = () => (data ??= json<DataDemo>(ambil, `${base}demo/data.json`));
  return {
    demo: true,
    status: async () => (await muat()).status,
    daftar: async (mapel = "", fase = "") =>
      (await muat()).modul
        .map((m) => m.detail.info)
        .filter((i) => (mapel === "" || i.mapel === mapel) && (fase === "" || i.fase === fase))
        .sort((a, b) => a.mapel.localeCompare(b.mapel) || a.fase.localeCompare(b.fase) || a.judul.localeCompare(b.judul)),
    ambil: async (id) => {
      const d = (await muat()).modul.filter((m) => m.detail.info.id === id).map((m) => m.detail);
      if (d.length === 0) throw new GalatSumber("modul tidak ditemukan", 404);
      return d;
    },
    cari: async (q) => cariDemo(await muat(), q),
    urlBaca: (info, jalur) => `${base}demo/modul/${encodeURIComponent(info.id)}/${enkodeJalur(jalur)}`,
    urlRingkasan: () => null,
  };
}
