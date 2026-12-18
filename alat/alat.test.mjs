// Pengujian skrip unggah, rilis, dan perbarui. Jalankan: node --test alat/
import assert from "node:assert/strict";
import { execFileSync, spawnSync } from "node:child_process";
import { chmodSync, cpSync, existsSync, mkdtempSync, mkdirSync, readFileSync, readdirSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { delimiter, join } from "node:path";
import { test } from "node:test";
import { fileURLToPath, pathToFileURL } from "node:url";

import {
  langkahDoi,
  langkahTag,
  pasangDoiCitation,
  pasangDoiCodemeta,
  pasangDoiReadme,
  periksaSiapRilis,
  versiDariCitation,
} from "./rilis.mjs";
import { dijalankanLangsung, jalankanLangkah, tampilkan, uraiArgumen } from "./umum.mjs";
import { TOPIK, langkahAwal, periksaPrasyarat, rencana } from "./unggah.mjs";
import { PESAN_COMMIT, asetYatim, halamanKembar, langkahPerbarui, periksaHalaman, periksaSiapPerbarui } from "./perbarui.mjs";
import { BERKAS_HURUF_WEB, NAMA_BERKAS, belumDikenali, kenaliLisensi, pagarKode, susunBerkas } from "./lisensi.mjs";

const akar = fileURLToPath(new URL("..", import.meta.url));
const baca = (n) => readFileSync(join(akar, n), "utf8");

test("uraiArgumen mengenali bendera dan menolak argumen asing", () => {
  assert.deepEqual(uraiArgumen(["--uji-kering", "--doi", "10.5281/zenodo.7"]), {
    ujiKering: true, paksa: false, periksa: false, doi: "10.5281/zenodo.7", versi: "", bantuan: false,
  });
  assert.equal(uraiArgumen(["-h"]).bantuan, true);
  assert.throws(() => uraiArgumen(["--doi"]), /membutuhkan nilai/);
  assert.throws(() => uraiArgumen(["--versi", "--paksa"]), /membutuhkan nilai/);
  assert.throws(() => uraiArgumen(["--push"]), /tidak dikenal/);
});

test("tampilkan mengutip argumen yang berspasi", () => {
  assert.equal(tampilkan(["git", "commit", "-m", 'a "b" c']), 'git commit -m "a \\"b\\" c"');
});

test("jalankanLangkah berhenti pada langkah wajib yang gagal dan melewati yang boleh gagal", () => {
  const dijalankan = [];
  const jalan = (p) => {
    dijalankan.push(p[0]);
    if (p[0].startsWith("gagal")) throw new Error("x");
  };
  const cetak = () => {};
  const hasil = jalankanLangkah(
    [
      { judul: "a", perintah: ["ok"] },
      { judul: "b", perintah: ["gagal-boleh"], bolehGagal: true },
      { judul: "c", perintah: ["ok2"] },
    ],
    { jalan, cetak },
  );
  assert.deepEqual(hasil.map((h) => h.status), ["berhasil", "dilewati", "berhasil"]);
  assert.throws(
    () => jalankanLangkah([{ judul: "wajib", perintah: ["gagal"] }, { judul: "z", perintah: ["z"] }], { jalan, cetak }),
    /Langkah "wajib" gagal/,
  );
  assert.ok(!dijalankan.includes("z"));
  const kering = jalankanLangkah([{ judul: "a", perintah: ["gagal"] }], { ujiKering: true, jalan, cetak });
  assert.equal(kering[0].status, "uji-kering");
});

test("dijalankanLangsung membandingkan jalur tanpa peka huruf di Windows", () => {
  const url = pathToFileURL(join(akar, "alat", "unggah.mjs")).href;
  assert.equal(dijalankanLangsung(url, join(akar, "alat", "unggah.mjs"), "linux"), true);
  assert.equal(dijalankanLangsung(url, join(akar, "alat", "UNGGAH.mjs"), "win32"), true);
  assert.equal(dijalankanLangsung(url, undefined), false);
});

test("rencana unggah: tanpa git membuat repositori, dengan remote hanya mengatur dan mendorong", () => {
  const penuh = rencana({ sudahGit: false, sudahAdaRemote: false }).map((l) => l.perintah.slice(0, 3).join(" "));
  assert.deepEqual(penuh.slice(0, 4), ["git init -b", "git add --all", "git commit -m", "gh repo create"]);
  assert.ok(penuh.includes("git push -u"));
  assert.equal(langkahAwal({ sudahGit: true, sudahAdaRemote: true }).length, 0);
  const semua = rencana({ sudahGit: true, sudahAdaRemote: true });
  assert.ok(semua.every((l) => !l.perintah.includes("--force")), "tidak ada dorongan paksa");
  assert.ok(semua.filter((l) => !l.bolehGagal).every((l) => l.perintah[0] === "git"), "hanya langkah git yang wajib berhasil");
  assert.ok(TOPIK.every((t) => /^[a-z0-9][a-z0-9-]{0,49}$/.test(t)), "topik GitHub sah");
  const deskripsi = rencana({ sudahGit: false, sudahAdaRemote: false })[3].perintah.at(-1);
  assert.ok(deskripsi.length <= 350);
});

test("periksaPrasyarat menjelaskan setiap kekurangan", () => {
  const dasar = { akar, login: "badaruddin-arete", gitAda: true, namaGit: "M", emailGit: "m@contoh.id" };
  assert.deepEqual(periksaPrasyarat(dasar), []);
  assert.match(periksaPrasyarat({ ...dasar, login: null }).join(), /gh auth login/);
  assert.match(periksaPrasyarat({ ...dasar, login: "orang-lain" }).join(), /gh auth switch/);
  assert.match(periksaPrasyarat({ ...dasar, gitAda: false }).join(), /git-scm/);
  assert.match(periksaPrasyarat({ ...dasar, emailGit: null }).join(), /user.email/);
  assert.match(periksaPrasyarat({ ...dasar, akar: tmpdir() }).join(), /folder pustaka-3t-sync/);
});

test("versi dan DOI ditulis dengan benar ke metadata nyata repositori", () => {
  assert.equal(versiDariCitation(baca("CITATION.cff")), "1.1.0");
  assert.throws(() => versiDariCitation("title: x\n"), /tidak ditemukan/);

  const doi = "10.5281/zenodo.123";
  const cff = pasangDoiCitation(baca("CITATION.cff"), doi);
  assert.match(cff, /^version: "1\.1\.0"\ndoi: "10\.5281\/zenodo\.123"$/m);
  assert.equal(pasangDoiCitation(cff, "10.5281/zenodo.9").match(/^doi:/gm).length, 1, "doi diganti, tidak ganda");
  assert.equal(cff.match(/^doi:/gm).length, 1);
  assert.throws(() => pasangDoiCitation("title: x\n", doi), /version/);

  const meta = JSON.parse(pasangDoiCodemeta(baca("codemeta.json"), doi));
  assert.equal(meta.identifier, "https://doi.org/10.5281/zenodo.123");

  const readme = pasangDoiReadme(baca("README.md"), doi);
  const baris = readme.split("\n");
  const i = baris.findIndex((b) => b.startsWith("[![Notion"));
  assert.equal(baris[i + 1], "[![DOI](https://zenodo.org/badge/DOI/10.5281/zenodo.123.svg)](https://doi.org/10.5281/zenodo.123)");
  assert.match(readme, /Arsip Zenodo: \[doi:10\.5281\/zenodo\.123\]/);
  assert.match(readme, /DOI Zenodo: \[10\.5281\/zenodo\.123\]/);
  assert.doesNotMatch(readme, /ditambahkan setelah rilis/);
  const ulang = pasangDoiReadme(readme, "10.5281/zenodo.9");
  assert.equal(ulang.match(/\[!\[DOI\]/g).length, 1, "lencana tidak ganda");
  assert.match(ulang, /Arsip Zenodo: \[doi:10\.5281\/zenodo\.9\]/, "kalimat sitasi ikut diganti");
  assert.match(ulang, /DOI Zenodo: \[10\.5281\/zenodo\.9\]/);
  assert.doesNotMatch(ulang, /zenodo\.123/, "DOI lama tidak tersisa");
  assert.equal(pasangDoiReadme(ulang, "10.5281/zenodo.9"), ulang, "idempoten");
  assert.throws(() => pasangDoiReadme("# x\n", doi), /Notion/);
});

test("langkah rilis hanya membuat tag dan mendorongnya", () => {
  assert.deepEqual(langkahTag("1.2.3").map((l) => l.perintah), [
    ["git", "tag", "-a", "v1.2.3", "-m", "pustaka-3t-sync v1.2.3"],
    ["git", "push", "origin", "v1.2.3"],
  ]);
  assert.deepEqual(langkahDoi("10.5281/zenodo.1").at(-1).perintah, ["git", "push", "origin", "main"]);
});

test("periksaSiapRilis menahan rilis yang belum siap", () => {
  const siap = { bersih: true, cabang: "main", lokal: "a", jauh: "a", tagAda: false, ci: "success", paksa: false };
  assert.deepEqual(periksaSiapRilis(siap), []);
  assert.equal(periksaSiapRilis({ ...siap, bersih: false, cabang: "fitur", jauh: "b", tagAda: true }).length, 4);
  assert.match(periksaSiapRilis({ ...siap, ci: null }).join(), /belum ditemukan/);
  assert.match(periksaSiapRilis({ ...siap, ci: "failure" }).join(), /failure/);
  assert.deepEqual(periksaSiapRilis({ ...siap, ci: "failure", paksa: true }), []);
});

// Skenario ujung ke ujung: git sungguhan, gh tiruan yang mencatat argumen.
test("unggah.mjs berjalan utuh dengan git sungguhan dan gh tiruan", { skip: process.platform === "win32" }, () => {
  const kerja = mkdtempSync(join(tmpdir(), "unggah-"));
  try {
    const repo = join(kerja, "pustaka-3t-sync");
    mkdirSync(join(repo, "alat"), { recursive: true });
    for (const n of ["umum.mjs", "unggah.mjs"]) cpSync(join(akar, "alat", n), join(repo, "alat", n));
    writeFileSync(join(repo, "go.mod"), "module github.com/badaruddin-arete/pustaka-3t-sync\n");
    writeFileSync(join(repo, "README.md"), "# uji\n");
    const asal = join(kerja, "asal.git");
    execFileSync("git", ["init", "--bare", "-b", "main", asal], { stdio: "ignore" });

    const bin = join(kerja, "bin");
    mkdirSync(bin);
    const log = join(kerja, "gh.log");
    writeFileSync(
      join(bin, "gh"),
      `#!/bin/sh
echo "$*" >> "${log}"
case "$1 $2" in
  "api user") echo badaruddin-arete ;;
  "repo create") git remote add origin "${asal}" ;;
  "api -X") case "$*" in *private-vulnerability*) exit 1 ;; esac ;;
esac
`,
    );
    chmodSync(join(bin, "gh"), 0o755);
    const env = {
      ...process.env,
      PATH: `${bin}${delimiter}${process.env.PATH}`,
      GIT_AUTHOR_NAME: "Uji", GIT_AUTHOR_EMAIL: "uji@contoh.id",
      GIT_COMMITTER_NAME: "Uji", GIT_COMMITTER_EMAIL: "uji@contoh.id",
      GIT_CONFIG_GLOBAL: join(kerja, "gitconfig"), GIT_CONFIG_NOSYSTEM: "1",
    };
    writeFileSync(env.GIT_CONFIG_GLOBAL, "[user]\n\tname = Uji\n\temail = uji@contoh.id\n");

    const r = spawnSync(process.execPath, [join(repo, "alat", "unggah.mjs")], { cwd: kerja, env, encoding: "utf8" });
    assert.equal(r.status, 0, r.stderr + r.stdout);
    assert.match(r.stdout, /\[12\/12\]/);
    assert.match(r.stdout, /dilewati|Langkah ini gagal/);
    assert.match(r.stdout, /node alat\/rilis\.mjs/);
    const panggilan = readFileSync(log, "utf8");
    assert.match(panggilan, /repo create badaruddin-arete\/pustaka-3t-sync --public/);
    assert.match(panggilan, /workflow run pages\.yml/);
    const cabang = execFileSync("git", ["--git-dir", asal, "log", "--format=%s", "main"], { encoding: "utf8" }).trim();
    assert.equal(cabang, "Rilis awal pustaka-3t-sync v1.0.0");

    // Menjalankan ulang tidak membuat repositori lagi.
    writeFileSync(log, "");
    const ulang = spawnSync(process.execPath, [join(repo, "alat", "unggah.mjs")], { cwd: kerja, env, encoding: "utf8" });
    assert.equal(ulang.status, 0, ulang.stderr);
    assert.doesNotMatch(readFileSync(log, "utf8"), /repo create/);

    // gh yang masuk sebagai akun lain ditolak sebelum ada perubahan.
    writeFileSync(join(bin, "gh"), "#!/bin/sh\necho orang-lain\n");
    const salah = spawnSync(process.execPath, [join(repo, "alat", "unggah.mjs")], { cwd: kerja, env, encoding: "utf8" });
    assert.equal(salah.status, 1);
    assert.match(salah.stderr, /gh auth switch/);
  } finally {
    rmSync(kerja, { recursive: true, force: true });
  }
});

test("asetYatim hanya memilih aset yang tidak dirujuk berkas lain", () => {
  const berkas = new Map([
    ["index.html", '<link href="/aset/Dasar.BARU.css"><script src="/aset/pilih.BARU.js">'],
    ["aset/Dasar.BARU.css", "@font-face{src:url(/aset/huruf.BARU.woff2)}"],
    ["aset/huruf.BARU.woff2", "biner"],
    ["aset/pilih.BARU.js", "import './bagian.BARU.js'"],
    ["aset/bagian.BARU.js", "x"],
    ["aset/Dasar.LAMA.css", "body{}"],
    ["aset/pilih.LAMA.js", "import './Dasar.LAMA.css'"],
    ["favicon.svg", "<svg/>"],
  ]);
  // Dasar.LAMA.css hanya dirujuk pilih.LAMA.js yang juga yatim, jadi keduanya terpilih.
  assert.deepEqual(asetYatim(berkas), ["aset/Dasar.LAMA.css", "aset/pilih.LAMA.js"]);
  assert.deepEqual(asetYatim(new Map([["index.html", "kosong"]])), []);
});

test("antarmuka tertanam di repositori tidak memuat aset yatim", () => {
  const ui = join(akar, "internal", "server", "ui");
  const peta = new Map();
  const telusuri = (dir, awalan) => {
    for (const e of readdirSync(dir, { withFileTypes: true })) {
      const rel = awalan ? `${awalan}/${e.name}` : e.name;
      if (e.isDirectory()) telusuri(join(dir, e.name), rel);
      else peta.set(rel, readFileSync(join(dir, e.name), "latin1"));
    }
  };
  telusuri(ui, "");
  assert.ok(peta.has("index.html"));
  assert.deepEqual(asetYatim(peta), []);
});

test("langkah perbarui hanya menambah, mencatat, dan mendorong ke main", () => {
  assert.deepEqual(langkahPerbarui().map((l) => l.perintah), [
    ["git", "add", "--all"],
    ["git", "commit", "-m", PESAN_COMMIT],
    ["git", "push", "origin", "main"],
  ]);
  assert.ok(langkahPerbarui().every((l) => !l.bolehGagal));
});

test("halamanKembar menemukan halaman yang tertimpa ke folder lain", () => {
  const berkas = new Map([
    ["index.astro", "halaman sinkron"],
    ["sinkron/index.astro", "halaman sinkron"],
    ["baca/index.astro", "halaman baca"],
    ["aset/a.css", "halaman sinkron"],
  ]);
  assert.deepEqual(halamanKembar(berkas, /\.astro$/), [["index.astro", "sinkron/index.astro"]]);
  assert.deepEqual(halamanKembar(new Map([["a.html", "1"], ["b.html", "2"]]), /\.html$/), []);
});

test("halaman di repositori ini tidak ada yang kembar", () => {
  assert.deepEqual(periksaHalaman(akar), []);
});

test("periksaSiapPerbarui menahan keadaan yang belum siap", () => {
  const baik = { akar, gitAda: true, login: "badaruddin-arete", cabang: "main", adaPerubahan: true };
  const adaGit = existsSync(join(akar, ".git"));
  const dasar = periksaSiapPerbarui(baik);
  if (adaGit) assert.deepEqual(dasar, []);
  else assert.match(dasar.join(), /node alat\/unggah\.mjs/);
  const lain = periksaSiapPerbarui({ ...baik, akar: tmpdir(), gitAda: false, login: "orang-lain", cabang: "fitur" });
  assert.match(lain.join("\n"), /folder pustaka-3t-sync/);
  assert.match(lain.join("\n"), /git-scm\.com/);
  assert.match(lain.join("\n"), /gh auth switch/);
  assert.match(periksaSiapPerbarui({ ...baik, login: null }).join(), /gh auth login/);
});

test("perbarui.mjs membuang aset lama lalu mendorong satu commit", { skip: process.platform === "win32" }, () => {
  const kerja = mkdtempSync(join(tmpdir(), "perbarui-"));
  try {
    const repo = join(kerja, "pustaka-3t-sync");
    const ui = join(repo, "internal", "server", "ui");
    mkdirSync(join(repo, "alat"), { recursive: true });
    mkdirSync(join(ui, "aset"), { recursive: true });
    for (const n of ["umum.mjs", "perbarui.mjs"]) cpSync(join(akar, "alat", n), join(repo, "alat", n));
    writeFileSync(join(repo, "go.mod"), "module github.com/badaruddin-arete/pustaka-3t-sync\n");
    writeFileSync(join(ui, "index.html"), '<link href="/aset/gaya.LAMA.css">');
    writeFileSync(join(ui, "aset", "gaya.LAMA.css"), "body{}");

    const asal = join(kerja, "asal.git");
    const git = (...a) => execFileSync("git", a, { cwd: repo, encoding: "utf8", env }).trim();
    const env = {
      ...process.env,
      GIT_CONFIG_GLOBAL: join(kerja, "gitconfig"), GIT_CONFIG_NOSYSTEM: "1",
    };
    writeFileSync(env.GIT_CONFIG_GLOBAL, "[user]\n\tname = Uji\n\temail = uji@contoh.id\n");
    execFileSync("git", ["init", "--bare", "-b", "main", asal], { stdio: "ignore" });
    git("init", "-b", "main");
    git("add", "--all");
    git("commit", "-m", "awal");
    git("remote", "add", "origin", asal);
    git("push", "origin", "main");

    // Meniru ekstrak zip pembaruan: index.html baru merujuk aset baru, aset lama tertinggal.
    writeFileSync(join(ui, "index.html"), '<link href="/aset/gaya.BARU.css">');
    writeFileSync(join(ui, "aset", "gaya.BARU.css"), "body{color:red}");

    const bin = join(kerja, "bin");
    mkdirSync(bin);
    writeFileSync(join(bin, "gh"), "#!/bin/sh\necho badaruddin-arete\n");
    chmodSync(join(bin, "gh"), 0o755);
    env.PATH = `${bin}${delimiter}${process.env.PATH}`;

    const r = spawnSync(process.execPath, [join(repo, "alat", "perbarui.mjs")], { cwd: kerja, env, encoding: "utf8" });
    assert.equal(r.status, 0, r.stderr + r.stdout);
    assert.match(r.stdout, /Menghapus 1 berkas antarmuka lama/);
    const isi = execFileSync("git", ["--git-dir", asal, "ls-tree", "-r", "--name-only", "main"], { encoding: "utf8" });
    assert.match(isi, /gaya\.BARU\.css/);
    assert.doesNotMatch(isi, /gaya\.LAMA\.css/);
    const pesan = execFileSync("git", ["--git-dir", asal, "log", "-1", "--format=%s", "main"], { encoding: "utf8" }).trim();
    assert.equal(pesan, PESAN_COMMIT);

    // Menjalankan ulang tanpa perubahan berhenti dengan penjelasan.
    const ulang = spawnSync(process.execPath, [join(repo, "alat", "perbarui.mjs")], { cwd: kerja, env, encoding: "utf8" });
    assert.equal(ulang.status, 1);
    assert.match(ulang.stderr, /Tidak ada perubahan/);
  } finally {
    rmSync(kerja, { recursive: true, force: true });
  }
});

test("kenaliLisensi mengenali teks lisensi umum meski terpotong baris", () => {
  assert.deepEqual(kenaliLisensi("Permission is hereby granted, free of charge, to any person obtaining a copy\nof this software (the \"Software\"), to deal\nin the Software without restriction"), ["MIT"]);
  assert.deepEqual(kenaliLisensi("Redistribution and use in source and binary\nforms ... Neither the name of Google"), ["BSD-3-Clause"]);
  assert.deepEqual(kenaliLisensi("Apache License\n Version 2.0, January 2004"), ["Apache-2.0"]);
  // Teks OFL memuat "Permission is hereby granted" tetapi bukan MIT.
  assert.deepEqual(kenaliLisensi("SIL OPEN FONT LICENSE Version 1.1\nPermission is hereby granted, free of charge, to any person obtaining a copy of the Font Software"), ["OFL-1.1"]);
  assert.deepEqual(kenaliLisensi("Hak cipta khusus"), []);
});

test("pagarKode selalu lebih panjang dari backtick di dalam teks", () => {
  assert.equal(pagarKode("tanpa kode"), "```");
  assert.equal(pagarKode("berisi ``` blok"), "````");
  assert.equal(pagarKode("berisi ````` blok"), "``````");
});

test("susunBerkas mengurutkan komponen dan menandai lisensi yang belum dikenali", () => {
  const komponen = [
    { nama: "zeta", versi: "v1", tempat: "biner", berkas: [{ nama: "LICENSE", isi: "to deal in the Software without restriction\r\n" }] },
    { nama: "alfa", versi: "v2", tempat: "web", berkas: [{ nama: "COPYING", isi: "teks ```kode``` khusus" }] },
  ];
  const isi = susunBerkas(komponen);
  assert.ok(isi.indexOf("## alfa v2") < isi.indexOf("## zeta v1"));
  assert.match(isi, /\| alfa \| v2 \| Belum dikenali \| web \|/);
  assert.match(isi, /\| zeta \| v1 \| MIT \| biner \|/);
  assert.match(isi, /````text\nteks ```kode``` khusus\n````/);
  assert.doesNotMatch(isi, /\r/);
  assert.deepEqual(belumDikenali(komponen), ["alfa"]);
});

test("berkas lisensi pihak ketiga di repositori lengkap dan dikenali", () => {
  const isi = baca(NAMA_BERKAS);
  assert.doesNotMatch(isi, /Belum dikenali/);
  for (const nama of ["modernc.org/sqlite", "github.com/klauspost/compress", "Plus Jakarta Sans"]) assert.match(isi, new RegExp(nama));
  assert.match(baca(BERKAS_HURUF_WEB), /SIL Open Font License, Version 1\.1/);
  assert.match(baca("NOTICE"), /LISENSI-PIHAK-KETIGA\.md/);
  assert.match(baca(".github/workflows/rilis.yml"), /LISENSI-PIHAK-KETIGA\.md/);
});
