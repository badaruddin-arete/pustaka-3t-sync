import type { DetailModul } from "./jenis";
import { el, kosongkan, lencana, pesan, tandaiDemo } from "./dom";
import { pilihSumber } from "./pilih";
import { formatUkuran, labelFase, tanggalIndonesia, warnaMapel } from "./teks";

const sumber = pilihSumber();

function tampil(wadah: HTMLElement, semua: DetailModul[], d: DetailModul): void {
  kosongkan(wadah);
  const w = warnaMapel(d.info.mapel);
  document.title = `${d.info.judul} · Pustaka 3T`;
  const kepala = el(
    "section",
    { class: "kepala-modul", style: `--latar:${w.latar};--garis:${w.garis};--teks-mapel:${w.teks}` },
    el("span", { class: "mapel" }, d.info.mapel),
    el("h1", {}, d.info.judul),
    el("p", {}, d.info.ringkasan),
    el(
      "p",
      { class: "meta" },
      lencana(labelFase(d.info.fase)),
      lencana(`Versi ${d.info.versi}`),
      lencana(`Terbit ${tanggalIndonesia(d.info.diterbitkan)}`),
      lencana(formatUkuran(d.info.ukuran)),
    ),
  );
  wadah.append(kepala);
  if (semua.length > 1) {
    const pilihan = el("div", { class: "pesan galat", role: "group", "aria-label": "Pilih isi modul" });
    pilihan.append("Modul ini punya dua isi berbeda dengan versi sama. Pilih isi yang ingin dibaca: ");
    semua.forEach((v, i) => {
      const b = el("button", { type: "button", class: "chip", "aria-pressed": String(v === d) }, `Isi ${i + 1} (${v.info.hash.slice(0, 8)})`);
      b.addEventListener("click", () => tampil(wadah, semua, v));
      pilihan.append(b);
    });
    wadah.append(pilihan);
  }
  const bingkai = el("iframe", {
    class: "bingkai-modul",
    title: `Isi modul ${d.info.judul}`,
    src: sumber.urlBaca(d.info, d.info.utama),
    sandbox: "allow-scripts allow-popups",
    referrerpolicy: "no-referrer",
  });
  const daftar = el("ul", { class: "daftar-berkas" });
  for (const b of d.berkas) {
    daftar.append(
      el(
        "li",
        {},
        el("a", { href: sumber.urlBaca(d.info, b.jalur), target: "_blank", rel: "noopener" }, b.jalur),
        ` · ${formatUkuran(b.ukuran)}`,
      ),
    );
  }
  wadah.append(
    bingkai,
    el("details", { class: "berkas" }, el("summary", {}, `Berkas modul (${d.berkas.length})`), daftar),
  );
}

export async function mulaiBaca(): Promise<void> {
  tandaiDemo(sumber);
  const wadah = document.getElementById("modul");
  if (!wadah) return;
  const q = new URLSearchParams(location.search);
  const id = q.get("id") ?? "";
  if (id === "") {
    wadah.replaceChildren(pesan("Modul belum dipilih. Kembali ke beranda untuk memilih modul.", "galat"));
    return;
  }
  try {
    const semua = await sumber.ambil(id);
    const d = semua.find((x) => x.info.hash === q.get("h")) ?? semua[0];
    if (d) tampil(wadah, semua, d);
  } catch (e) {
    wadah.replaceChildren(pesan(`Modul tidak dapat dibuka: ${(e as Error).message}`, "galat"));
  }
}
