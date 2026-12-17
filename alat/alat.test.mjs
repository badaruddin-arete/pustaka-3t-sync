// Pengujian skrip unggah dan rilis. Jalankan: node --test alat/
import assert from "node:assert/strict";
import { execFileSync, spawnSync } from "node:child_process";
import { chmodSync, cpSync, mkdtempSync, mkdirSync, readFileSync, rmSync, writeFileSync } from "node:fs";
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

const akar = fileURLToPath(new URL("..", import.meta.url));
const baca = (n) => readFileSync(join(akar, n), "utf8");

test("uraiArgumen mengenali bendera dan menolak argumen asing", () => {
  assert.deepEqual(uraiArgumen(["--uji-kering", "--doi", "10.5281/zenodo.7"]), {
    ujiKering: true, paksa: false, doi: "10.5281/zenodo.7", versi: "", bantuan: false,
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
  assert.equal(versiDariCitation(baca("CITATION.cff")), "1.0.0");
  assert.throws(() => versiDariCitation("title: x\n"), /tidak ditemukan/);

  const doi = "10.5281/zenodo.123";
  const cff = pasangDoiCitation(baca("CITATION.cff"), doi);
  assert.match(cff, /^version: 1\.0\.0\ndoi: 10\.5281\/zenodo\.123$/m);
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
