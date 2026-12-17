import { el, kosongkan, pesan, tandaiDemo } from "./dom";
import { pilihSumber } from "./pilih";

const sumber = pilihSumber();

const JENIS: Record<string, string> = { impor: "Diterima", kirim: "Dikirim" };

export async function mulaiSinkron(): Promise<void> {
  tandaiDemo(sumber);
  const unduh = document.getElementById("unduh-ringkasan") as HTMLAnchorElement | null;
  const url = sumber.urlRingkasan();
  if (unduh) {
    if (url) unduh.href = url;
    else unduh.hidden = true;
  }
  const wadah = document.getElementById("riwayat");
  if (!wadah) return;
  try {
    const r = await sumber.status();
    kosongkan(wadah);
    if (r.status.riwayat.length === 0) {
      wadah.append(pesan("Belum ada sinkronisasi. Impor paket pertama dari pusat gugus."));
      return;
    }
    const tbody = el("tbody");
    for (const e of r.status.riwayat) {
      tbody.append(
        el(
          "tr",
          {},
          el("td", {}, new Date(e.waktu).toLocaleString("id-ID")),
          el("td", {}, JENIS[e.jenis] ?? e.jenis),
          el("td", {}, e.keterangan),
          el("td", {}, `${e.baru} baru, ${e.diperbarui} diperbarui, ${e.konflik} konflik`),
        ),
      );
    }
    wadah.append(
      el(
        "table",
        {},
        el("thead", {}, el("tr", {}, el("th", {}, "Waktu"), el("th", {}, "Arah"), el("th", {}, "Keterangan"), el("th", {}, "Perubahan"))),
        tbody,
      ),
    );
  } catch (e) {
    wadah.replaceChildren(pesan(`Riwayat tidak dapat dimuat: ${(e as Error).message}`, "galat"));
  }
}
