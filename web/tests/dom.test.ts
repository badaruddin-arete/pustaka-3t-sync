import { beforeEach, describe, expect, it } from "vitest";
import { base, cuplikanElemen, el, kartuModul, kosongkan, lencana, pesan, tandaiDemo } from "../src/lib/dom";
import { sumberDemo, sumberServer } from "../src/lib/sumber";
import { info } from "./fixture";

beforeEach(() => {
  document.body.innerHTML = '<p id="pita-demo" hidden>demo</p>';
});

describe("dom", () => {
  it("el menulis teks sebagai teks, bukan HTML", () => {
    const e = el("p", { class: "x" }, "<b>tebal</b>", null, false, undefined, el("span", {}, "a"));
    expect(e.querySelector("b")).toBeNull();
    expect(e.textContent).toBe("<b>tebal</b>a");
    expect(e.className).toBe("x");
    kosongkan(e);
    expect(e.childNodes).toHaveLength(0);
  });

  it("base selalu diakhiri garis miring", () => {
    expect(base().endsWith("/")).toBe(true);
  });

  it("cuplikan memberi tanda pada bagian sorot", () => {
    const p = cuplikanElemen([{ teks: "air " }, { teks: "hujan", sorot: true }]);
    expect(p.querySelector("mark")?.textContent).toBe("hujan");
    expect(p.textContent).toBe("air hujan");
  });

  it("kartu modul memuat warna, tautan, dan lencana konflik", () => {
    const li = kartuModul(info({ konflik: true, judul: "<img src=x>" }), lencana("tambahan"));
    const a = li.querySelector("a");
    expect(a?.getAttribute("href")).toBe(`/baca/?id=ipa-siklus-air&h=${"a".repeat(64)}`);
    expect(a?.getAttribute("style")).toContain("--garis:");
    expect(li.querySelector("img")).toBeNull();
    expect(li.textContent).toContain("Konflik versi");
    expect(li.textContent).toContain("tambahan");
    expect(kartuModul(info()).textContent).not.toContain("Konflik versi");
  });

  it("pesan galat memakai peran alert", () => {
    expect(pesan("x", "galat").getAttribute("role")).toBe("alert");
    expect(pesan("x").getAttribute("role")).toBe("status");
  });

  it("pita demo hanya tampil di mode demo", () => {
    const pita = document.getElementById("pita-demo") as HTMLElement;
    tandaiDemo(sumberServer("/"));
    expect(pita.hidden).toBe(true);
    tandaiDemo(sumberDemo("/"));
    expect(pita.hidden).toBe(false);
  });
});
