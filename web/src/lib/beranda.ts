import type { InfoModul, ResponStatus } from "./jenis";
import { cuplikanElemen, el, kartuModul, kosongkan, pesan, tandaiDemo } from "./dom";
import { pilihSumber } from "./pilih";
import { formatUkuran } from "./teks";

const sumber = pilihSumber();

function wajib<T extends HTMLElement>(id: string): T {
  const e = document.getElementById(id);
  if (!e) throw new Error(`elemen #${id} tidak ada`);
  return e as T;
}

function angka(label: string, nilai: string): HTMLElement {
  return el("span", { class: "angka" }, el("strong", {}, nilai), ` ${label}`);
}

function tampilStatus(r: ResponStatus): void {
  const s = r.status;
  const wadah = wajib<HTMLElement>("ringkasan-angka");
  kosongkan(wadah);
  wadah.append(
    angka("modul", String(s.modul)),
    angka("mata pelajaran", String(s.mapel.length)),
    angka("isi modul", formatUkuran(s.ukuran_asli)),
    angka("setelah dikompresi", formatUkuran(s.ukuran_zstd)),
  );
  if (r.sekolah) wajib<HTMLElement>("nama-sekolah").textContent = r.sekolah;
  if (s.konflik.length > 0) {
    wadah.append(pesan(`Ada ${s.konflik.length} modul dengan dua isi berbeda pada versi yang sama: ${s.konflik.join(", ")}.`, "galat"));
  }
}

let mapelAktif = "";
let faseAktif = "";

function chip(teks: string, aktif: boolean, klik: () => void): HTMLElement {
  const b = el("button", { type: "button", class: "chip", "aria-pressed": String(aktif) }, teks);
  b.addEventListener("click", klik);
  return b;
}

function tampilSaring(r: ResponStatus): void {
  const wadah = wajib<HTMLElement>("saring");
  kosongkan(wadah);
  const grupMapel = el("div", { class: "grup-chip", role: "group", "aria-labelledby": "label-mapel" });
  grupMapel.append(el("span", { class: "label-grup", id: "label-mapel" }, "Mata pelajaran"));
  grupMapel.append(chip("Semua mapel", mapelAktif === "", () => pilih("", faseAktif, r)));
  for (const m of r.status.mapel) grupMapel.append(chip(m, mapelAktif === m, () => pilih(m, faseAktif, r)));
  const grupFase = el("div", { class: "grup-chip", role: "group", "aria-labelledby": "label-fase" });
  grupFase.append(el("span", { class: "label-grup", id: "label-fase" }, "Fase"));
  grupFase.append(chip("Semua fase", faseAktif === "", () => pilih(mapelAktif, "", r)));
  for (const f of r.status.fase) grupFase.append(chip(`Fase ${f}`, faseAktif === f, () => pilih(mapelAktif, f, r)));
  wadah.append(grupMapel, grupFase);
}

function pilih(mapel: string, fase: string, r: ResponStatus): void {
  mapelAktif = mapel;
  faseAktif = fase;
  tampilSaring(r);
  void muatDaftar();
}

function tampilKartu(daftar: InfoModul[], judul: string, kartu: (i: InfoModul) => HTMLElement): void {
  const hasil = wajib<HTMLElement>("hasil");
  kosongkan(hasil);
  wajib<HTMLElement>("judul-hasil").textContent = judul;
  if (daftar.length === 0) {
    hasil.append(pesan("Tidak ada modul yang cocok. Coba kata lain atau hapus saringan."));
    return;
  }
  const ul = el("ul", { class: "daftar-modul" });
  for (const i of daftar) ul.append(kartu(i));
  hasil.append(ul);
}

async function muatDaftar(): Promise<void> {
  try {
    const d = await sumber.daftar(mapelAktif, faseAktif);
    tampilKartu(d, `Semua modul (${d.length})`, (i) => kartuModul(i));
  } catch (e) {
    wajib<HTMLElement>("hasil").replaceChildren(pesan(`Gagal memuat modul: ${(e as Error).message}`, "galat"));
  }
}

let urutan = 0;

async function cari(q: string): Promise<void> {
  const nomor = ++urutan;
  if (q.trim() === "") {
    await muatDaftar();
    return;
  }
  try {
    const h = await sumber.cari(q);
    if (nomor !== urutan) return;
    tampilKartu(h, `Hasil pencarian "${q.trim()}" (${h.length})`, (i) => {
      const x = h.find((y) => y.id === i.id && y.hash === i.hash);
      return kartuModul(i, x ? cuplikanElemen(x.cuplikan) : undefined);
    });
  } catch (e) {
    wajib<HTMLElement>("hasil").replaceChildren(pesan(`Pencarian gagal: ${(e as Error).message}`, "galat"));
  }
}

export async function mulaiBeranda(): Promise<void> {
  tandaiDemo(sumber);
  const kotak = wajib<HTMLInputElement>("kotak-cari");
  const form = wajib<HTMLFormElement>("form-cari");
  let tunda: ReturnType<typeof setTimeout> | undefined;
  kotak.addEventListener("input", () => {
    clearTimeout(tunda);
    tunda = setTimeout(() => void cari(kotak.value), 200);
  });
  form.addEventListener("submit", (ev) => {
    ev.preventDefault();
    clearTimeout(tunda);
    void cari(kotak.value);
  });
  try {
    const r = await sumber.status();
    tampilStatus(r);
    tampilSaring(r);
  } catch (e) {
    wajib<HTMLElement>("ringkasan-angka").replaceChildren(pesan(`Server tidak menjawab: ${(e as Error).message}`, "galat"));
  }
  const q = new URLSearchParams(location.search).get("q");
  if (q) {
    kotak.value = q;
    await cari(q);
  } else {
    await muatDaftar();
  }
}
