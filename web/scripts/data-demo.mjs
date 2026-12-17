// Menyusun data mode demo (GitHub Pages) dari folder contoh/modul.
// Pemakaian: node scripts/data-demo.mjs [folder-modul] [folder-keluaran]
// Butuh Node 22.15 atau lebih baru (zlib Zstandard).
import { createHash } from "node:crypto";
import { cp, mkdir, readFile, readdir, rm, stat, writeFile } from "node:fs/promises";
import { join, relative, sep } from "node:path";
import { zstdCompressSync } from "node:zlib";
import { fileURLToPath } from "node:url";

const akar = fileURLToPath(new URL("..", import.meta.url));
const sumber = process.argv[2] ?? join(akar, "..", "contoh", "modul");
const keluaran = process.argv[3] ?? join(akar, "dist-demo", "demo");
const terbit = process.env.SOURCE_DATE_EPOCH
  ? new Date(Number(process.env.SOURCE_DATE_EPOCH) * 1000)
  : new Date("2026-12-16T00:00:00Z");

const MIME = {
  ".html": "text/html; charset=utf-8",
  ".css": "text/css; charset=utf-8",
  ".js": "text/javascript; charset=utf-8",
  ".md": "text/markdown; charset=utf-8",
  ".svg": "image/svg+xml",
  ".png": "image/png",
  ".jpg": "image/jpeg",
  ".json": "application/json",
  ".txt": "text/plain; charset=utf-8",
};

const mime = (jalur) => MIME[jalur.slice(jalur.lastIndexOf(".")).toLowerCase()] ?? "application/octet-stream";
const sha = (data) => createHash("sha256").update(data).digest("hex");

/** Sama dengan pustaka.AmbilTeks di Go. */
function ambilTeks(teks, jenis) {
  let s = teks;
  if (jenis === "html") {
    s = s.replace(/<(head|script|style|template|noscript)\b[^>]*>[\s\S]*?<\/(head|script|style|template|noscript)\s*>/gi, " ");
    s = s.replace(/<!--[\s\S]*?-->/g, " ").replace(/<[^>]*>/g, " ");
    s = s.replace(/&nbsp;/g, " ").replace(/&amp;/g, "&").replace(/&lt;/g, "<").replace(/&gt;/g, ">").replace(/&quot;/g, '"').replace(/&#39;/g, "'");
  } else if (jenis === "markdown") {
    s = s.replace(/[#*_`>|[\]()~-]+/g, " ");
  }
  return s.replace(/\s+/g, " ").trim();
}

async function berkasDi(folder) {
  const hasil = [];
  for (const e of await readdir(folder, { withFileTypes: true, recursive: true })) {
    if (!e.isFile() || e.name.startsWith(".")) continue;
    const penuh = join(e.parentPath, e.name);
    const jalur = relative(folder, penuh).split(sep).join("/");
    if (jalur === "modul.json" || jalur.split("/").some((b) => b.startsWith("."))) continue;
    hasil.push(jalur);
  }
  return hasil.sort();
}

const modul = [];
let ukuranAsli = 0;
let ukuranZstd = 0;
const objek = new Set();
for (const nama of (await readdir(sumber)).sort()) {
  const folder = join(sumber, nama);
  if (nama.startsWith(".") || !(await stat(folder)).isDirectory()) continue;
  const meta = JSON.parse(await readFile(join(folder, "modul.json"), "utf8"));
  const berkas = [];
  const teks = [];
  for (const jalur of await berkasDi(folder)) {
    const data = await readFile(join(folder, jalur));
    const m = mime(jalur);
    const h = sha(data);
    berkas.push({ jalur, sha256: h, ukuran: data.length, mime: m });
    if (!objek.has(h)) {
      ukuranAsli += data.length;
      ukuranZstd += zstdCompressSync(data).length;
    }
    objek.add(h);
    const jenis = m.startsWith("text/html") ? "html" : m.startsWith("text/markdown") ? "markdown" : "";
    if (jenis) teks.push(ambilTeks(data.toString("utf8"), jenis));
  }
  const hash = sha(JSON.stringify({ id: meta.id, versi: meta.versi, berkas: berkas.map((b) => [b.jalur, b.sha256]) }));
  modul.push({
    detail: {
      info: {
        id: meta.id,
        hash,
        versi: meta.versi,
        judul: meta.judul,
        mapel: meta.mapel,
        fase: meta.fase,
        ringkasan: meta.ringkasan,
        utama: meta.utama ?? "index.html",
        diterbitkan: terbit.toISOString().replace(".000Z", "Z"),
        jumlah_berkas: berkas.length,
        ukuran: berkas.reduce((n, b) => n + b.ukuran, 0),
        konflik: false,
      },
      berkas,
    },
    teks: teks.join("\n"),
  });
  await mkdir(join(keluaran, "modul"), { recursive: true });
  await rm(join(keluaran, "modul", meta.id), { recursive: true, force: true });
  await cp(folder, join(keluaran, "modul", meta.id), { recursive: true });
}

const urut = (xs) => [...new Set(xs)].sort((a, b) => a.localeCompare(b));
const data = {
  status: {
    sekolah: "Demo GitHub Pages",
    versi: "demo",
    status: {
      modul: modul.length,
      varian: modul.length,
      objek: objek.size,
      ukuran_asli: ukuranAsli,
      ukuran_zstd: ukuranZstd,
      konflik: [],
      mapel: urut(modul.map((m) => m.detail.info.mapel)),
      fase: urut(modul.map((m) => m.detail.info.fase)),
      riwayat: [],
    },
  },
  modul,
};
await writeFile(join(keluaran, "data.json"), `${JSON.stringify(data, null, 2)}\n`);
console.log(`Data demo: ${modul.length} modul ditulis ke ${relative(process.cwd(), keluaran) || "."}`);
