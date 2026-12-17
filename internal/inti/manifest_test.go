package inti

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"pgregory.net/rapid"
)

func modulContoh(id, versi string, berkas ...Berkas) Modul {
	if len(berkas) == 0 {
		berkas = []Berkas{{Jalur: "index.html", SHA256: h('a'), Ukuran: 10, MIME: "text/html; charset=utf-8"}}
	}
	return Modul{ID: id, Versi: versi, Judul: "Modul " + id, Mapel: "IPA", Fase: "C",
		Ringkasan: "Ringkasan.", Utama: "index.html", Diterbitkan: "2026-12-16T00:00:00Z", Berkas: berkas}
}

func objekUntuk(ms ...Modul) []Objek {
	var hasil []Objek
	ukuran := map[string]int64{}
	for _, m := range ms {
		for _, b := range m.Berkas {
			ukuran[b.SHA256] = b.Ukuran
		}
	}
	for i, s := range SemuaObjek(ms) {
		hasil = append(hasil, Objek{SHA256: s, Ukuran: ukuran[s], Posisi: int64(8 + i*20), UkuranZstd: 20})
	}
	return hasil
}

func TestModulHashMengikatIsi(t *testing.T) {
	a := modulContoh("ipa", "1.0.0")
	b := modulContoh("ipa", "1.0.0", Berkas{Jalur: "index.html", SHA256: h('b'), Ukuran: 10, MIME: "text/html"})
	if a.Hash() == b.Hash() {
		t.Error("isi berbeda harus memberi hash berbeda")
	}
	c := modulContoh("ipa", "1.0.0",
		Berkas{Jalur: "z.css", SHA256: h('c'), Ukuran: 1, MIME: "text/css"},
		Berkas{Jalur: "index.html", SHA256: h('a'), Ukuran: 10, MIME: "text/html"})
	d := c
	d.Berkas = []Berkas{c.Berkas[1], c.Berkas[0]}
	if c.Hash() != d.Hash() || len(c.Hash()) != 64 {
		t.Error("urutan berkas tidak boleh mengubah hash")
	}
}

func TestModulValidasi(t *testing.T) {
	if err := modulContoh("ipa", "1.0.0").Validasi(); err != nil {
		t.Fatal(err)
	}
	ubah := []func(*Modul){
		func(m *Modul) { m.ID = "IPA" },
		func(m *Modul) { m.Versi = "1" },
		func(m *Modul) { m.Judul = "" },
		func(m *Modul) { m.Judul = "baris\x01" },
		func(m *Modul) { m.Mapel = strings.Repeat("x", 65) },
		func(m *Modul) { m.Fase = "Z" },
		func(m *Modul) { m.Ringkasan = strings.Repeat("x", 2001) },
		func(m *Modul) { m.Diterbitkan = "16-12-2026" },
		func(m *Modul) { m.Berkas = nil },
		func(m *Modul) { m.Berkas[0].Jalur = "../x" },
		func(m *Modul) { m.Berkas[0].SHA256 = "x" },
		func(m *Modul) { m.Berkas[0].Ukuran = -1 },
		func(m *Modul) { m.Berkas[0].MIME = "teks" },
		func(m *Modul) { m.Utama = "lain.html" },
		func(m *Modul) {
			m.Berkas = append(m.Berkas, Berkas{Jalur: "INDEX.html", SHA256: h('b'), Ukuran: 1, MIME: "text/html"})
		},
	}
	for i, f := range ubah {
		m := modulContoh("ipa", "1.0.0")
		m.Berkas = slices.Clone(m.Berkas)
		f(&m)
		if err := m.Validasi(); !errors.Is(err, ErrManifestTidakSah) {
			t.Errorf("kasus %d seharusnya ditolak, dapat %v", i, err)
		}
	}
}

func TestMIMESah(t *testing.T) {
	for _, s := range []string{"text/html", "text/html; charset=utf-8", "image/svg+xml"} {
		if !MIMESah(s) {
			t.Errorf("%q ditolak", s)
		}
	}
	for _, s := range []string{"", "text", "/html", "text/", "text/html\n", "a/b\"", "a/b\\", strings.Repeat("a", 101), "teks/é"} {
		if MIMESah(s) {
			t.Errorf("%q diterima", s)
		}
	}
}

func TestManifestValidasi(t *testing.T) {
	m1 := modulContoh("ipa", "1.0.0")
	m2 := modulContoh("mtk", "1.0.0", Berkas{Jalur: "index.html", SHA256: h('b'), Ukuran: 5, MIME: "text/html"})
	ms := UrutkanModul([]Modul{m2, m1})
	sah := Manifest{Format: FormatManifest, Jenis: JenisPenuh, Penerbit: "Gugus 3", Modul: ms, Objek: objekUntuk(ms...)}
	if err := sah.Validasi(); err != nil {
		t.Fatal(err)
	}
	delta := Manifest{Format: FormatManifest, Jenis: JenisDelta}
	if err := delta.Validasi(); err != nil {
		t.Errorf("delta kosong harus sah: %v", err)
	}
	delta.Modul = []Modul{m1}
	if err := delta.Validasi(); err != nil {
		t.Errorf("delta boleh merujuk objek yang sudah dimiliki tujuan: %v", err)
	}

	salah := []func(*Manifest){
		func(m *Manifest) { m.Format = 2 },
		func(m *Manifest) { m.Jenis = "sebagian" },
		func(m *Manifest) { m.Penerbit = "a\x02" },
		func(m *Manifest) { m.Modul = nil; m.Objek = nil },
		func(m *Manifest) { m.Objek[0].SHA256 = "x" },
		func(m *Manifest) { m.Objek[0], m.Objek[1] = m.Objek[1], m.Objek[0] },
		func(m *Manifest) { m.Objek[0].UkuranZstd = 0 },
		func(m *Manifest) { m.Objek[0].Ukuran = 99 },
		func(m *Manifest) { m.Objek = m.Objek[:1] },
		func(m *Manifest) {
			m.Objek = append(m.Objek, Objek{SHA256: h('f'), Ukuran: 1, Posisi: 99, UkuranZstd: 1})
		},
		func(m *Manifest) { m.Modul[0], m.Modul[1] = m.Modul[1], m.Modul[0] },
		func(m *Manifest) { m.Modul[0].Fase = "Q" },
		func(m *Manifest) {
			m.Modul[0].Berkas = []Berkas{
				{Jalur: "z.html", SHA256: h('a'), Ukuran: 10, MIME: "text/html"},
				{Jalur: "index.html", SHA256: h('a'), Ukuran: 10, MIME: "text/html"},
			}
		},
		func(m *Manifest) { m.Modul = make([]Modul, ModulPerPaketMaks+1) },
	}
	for i, f := range salah {
		m := sah
		m.Modul = slices.Clone(sah.Modul)
		m.Objek = slices.Clone(sah.Objek)
		f(&m)
		if err := m.Validasi(); !errors.Is(err, ErrManifestTidakSah) {
			t.Errorf("kasus %d seharusnya ditolak, dapat %v", i, err)
		}
	}
}

func TestPilihDeltaSkenarioSekolah(t *testing.T) {
	ipa1 := modulContoh("ipa", "1.0.0")
	ipa2 := modulContoh("ipa", "1.1.0", Berkas{Jalur: "index.html", SHA256: h('c'), Ukuran: 3, MIME: "text/html"})
	mtk := modulContoh("mtk", "1.0.0", Berkas{Jalur: "index.html", SHA256: h('b'), Ukuran: 5, MIME: "text/html"})

	// Sekolah kosong menerima semua modul dan semua objek.
	kosong := Ringkasan{Format: 1, Katalog: Katalog{}}
	p, o := PilihDelta([]Modul{mtk, ipa2}, kosong)
	if len(p) != 2 || !slices.Equal(o, []string{h('b'), h('c')}) {
		t.Fatalf("sekolah kosong: %d modul, objek %v", len(p), o)
	}

	// Sekolah dengan ipa 1.0.0 hanya menerima pembaruan ipa dan modul mtk.
	lama := Ringkasan{Format: 1, Katalog: KatalogDari([]Modul{ipa1}), Objek: []string{h('a'), h('b')}}
	p, o = PilihDelta([]Modul{ipa2, mtk}, lama)
	if len(p) != 2 || !slices.Equal(o, []string{h('c')}) {
		t.Fatalf("pembaruan: %d modul, objek %v", len(p), o)
	}

	// Sekolah yang sudah mutakhir tidak menerima apa pun.
	mutakhir := Ringkasan{Format: 1, Katalog: KatalogDari([]Modul{ipa2, mtk})}
	if p, o = PilihDelta([]Modul{ipa1, ipa2, mtk}, mutakhir); len(p) != 0 || len(o) != 0 {
		t.Fatalf("seharusnya kosong: %d modul, %d objek", len(p), len(o))
	}

	// Versi sama dengan isi berbeda tetap dikirim agar konflik terlihat.
	tandingan := modulContoh("ipa", "1.1.0", Berkas{Jalur: "index.html", SHA256: h('d'), Ukuran: 3, MIME: "text/html"})
	if p, _ = PilihDelta([]Modul{tandingan}, mutakhir); len(p) != 1 {
		t.Fatal("isi tandingan pada versi sama harus dikirim")
	}
}

func genModul() *rapid.Generator[Modul] {
	return rapid.Custom(func(t *rapid.T) Modul {
		id := rapid.SampledFrom([]string{"ipa", "mtk", "ips"}).Draw(t, "id")
		isi := rapid.SampledFrom([]byte("abcdef")).Draw(t, "isi")
		return modulContoh(id, genVersi().Draw(t, "versi"),
			Berkas{Jalur: "index.html", SHA256: h(isi), Ukuran: 1, MIME: "text/html"})
	})
}

// P8: setelah sekolah tujuan menerapkan delta, katalognya sama dengan
// gabungan katalognya dan katalog sumber, dan delta berikutnya kosong.
func TestPropertiDeltaKonvergen(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		sumber := rapid.SliceOfN(genModul(), 0, 6).Draw(t, "sumber")
		milikTujuan := rapid.SliceOfN(genModul(), 0, 6).Draw(t, "tujuan")
		r := Ringkasan{Format: 1, Katalog: KatalogDari(milikTujuan), Objek: SemuaObjek(milikTujuan)}
		pilih, objek := PilihDelta(sumber, r)

		dimiliki := map[string]bool{}
		for _, s := range r.Objek {
			dimiliki[s] = true
		}
		for _, s := range objek {
			if dimiliki[s] {
				t.Fatalf("objek %s sudah dimiliki tujuan", s)
			}
			dimiliki[s] = true
		}
		for _, m := range pilih {
			for _, b := range m.Berkas {
				if !dimiliki[b.SHA256] {
					t.Fatalf("objek %s untuk %s tidak dikirim", b.SHA256, m.ID)
				}
			}
		}
		setelah := Gabung(r.Katalog, KatalogDari(pilih))
		if !setelah.Sama(Gabung(r.Katalog, KatalogDari(sumber))) {
			t.Fatal("katalog setelah delta tidak sama dengan gabungan")
		}
		r2 := Ringkasan{Format: 1, Katalog: setelah, Objek: SemuaObjek(append(slices.Clone(milikTujuan), pilih...))}
		if p2, o2 := PilihDelta(sumber, r2); len(p2) != 0 || len(o2) != 0 {
			t.Fatalf("delta kedua tidak kosong: %d modul, %d objek", len(p2), len(o2))
		}
	})
}
