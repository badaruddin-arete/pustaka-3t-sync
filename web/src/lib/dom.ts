import type { InfoModul, Potongan } from "./jenis";
import type { Sumber } from "./sumber";
import { formatUkuran, jenjangFase, labelFase } from "./teks";

type Anak = Node | string | null | undefined | false;

/** Membuat elemen dengan teks aman. Tidak ada innerHTML di antarmuka ini. */
export function el<K extends keyof HTMLElementTagNameMap>(
  tag: K,
  atribut: Record<string, string> = {},
  ...anak: Anak[]
): HTMLElementTagNameMap[K] {
  const e = document.createElement(tag);
  for (const [k, v] of Object.entries(atribut)) e.setAttribute(k, v);
  for (const a of anak) {
    if (a === null || a === undefined || a === false) continue;
    e.append(a);
  }
  return e;
}

export function kosongkan(e: Element): void {
  e.replaceChildren();
}

export function base(): string {
  const b = import.meta.env.BASE_URL;
  return b.endsWith("/") ? b : `${b}/`;
}

export function cuplikanElemen(ps: Potongan[]): HTMLElement {
  const p = el("p", { class: "cuplikan" });
  for (const c of ps) p.append(c.sorot ? el("mark", {}, c.teks) : c.teks);
  return p;
}

export function lencana(teks: string, kelas = "lencana"): HTMLElement {
  return el("span", { class: kelas }, teks);
}

/** Baris katalog modul menuju halaman baca. Garis kiri menandai jenjang sekolah. */
export function kartuModul(info: InfoModul, tambahan?: HTMLElement): HTMLElement {
  const j = jenjangFase(info.fase);
  const href = `${base()}baca/?${new URLSearchParams({ id: info.id, h: info.hash }).toString()}`;
  const a = el(
    "a",
    { class: "kartu", href, style: `--garis:${j.warna}` },
    el(
      "div",
      { class: "kartu-kiri" },
      el("span", { class: "mapel" }, info.mapel),
      el("span", { class: "fase" }, `${j.nama}, ${labelFase(info.fase)}`),
    ),
    el(
      "div",
      { class: "kartu-isi" },
      el("h3", {}, info.judul),
      el("p", { class: "ringkas" }, info.ringkasan),
      tambahan ?? null,
    ),
    el(
      "div",
      { class: "meta" },
      lencana(`Versi ${info.versi}`),
      lencana(`${info.jumlah_berkas} berkas, ${formatUkuran(info.ukuran)}`),
      info.konflik ? lencana("Konflik versi", "lencana peringatan") : null,
    ),
  );
  return el("li", {}, a);
}

export function pesan(teks: string, jenis: "info" | "galat" = "info"): HTMLElement {
  return el("p", { class: `pesan ${jenis}`, role: jenis === "galat" ? "alert" : "status" }, teks);
}

export function tandaiDemo(sumber: Sumber): void {
  const pita = document.getElementById("pita-demo");
  if (pita && sumber.demo) pita.hidden = false;
}
