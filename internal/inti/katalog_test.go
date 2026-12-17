package inti

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"pgregory.net/rapid"
)

func h(c byte) string { return strings.Repeat(string(c), 64) }

func TestGabungAturan(t *testing.T) {
	a := Katalog{"ipa": {Versi: "1.0.0", Hash: []string{h('a')}}, "mtk": {Versi: "2.0.0", Hash: []string{h('b')}}}
	b := Katalog{"ipa": {Versi: "1.1.0", Hash: []string{h('c')}}, "mtk": {Versi: "1.9.0", Hash: []string{h('d')}}, "ips": {Versi: "1.0.0", Hash: []string{h('e')}}}
	g := Gabung(a, b)
	if g["ipa"].Versi != "1.1.0" || !slices.Equal(g["ipa"].Hash, []string{h('c')}) {
		t.Errorf("versi lebih tinggi harus menang: %+v", g["ipa"])
	}
	if g["mtk"].Versi != "2.0.0" {
		t.Errorf("versi lebih rendah tidak boleh menimpa: %+v", g["mtk"])
	}
	if len(g) != 3 {
		t.Errorf("modul baru harus ditambahkan: %v", g.ID())
	}

	k1 := Katalog{"ipa": {Versi: "1.0.0+b", Hash: []string{h('f'), h('a')}}}
	k2 := Katalog{"ipa": {Versi: "1.0.0+a", Hash: []string{h('a'), h('c')}}}
	g = Gabung(k1, k2)
	if g["ipa"].Versi != "1.0.0+a" || !slices.Equal(g["ipa"].Hash, []string{h('a'), h('c'), h('f')}) {
		t.Errorf("versi setara harus menyatukan hash: %+v", g["ipa"])
	}
	if !g["ipa"].Konflik() || !slices.Equal(g.Konflik(), []string{"ipa"}) {
		t.Error("dua hash pada versi sama adalah konflik")
	}
}

func TestKatalogValidasiDanSama(t *testing.T) {
	sah := Katalog{"ipa": {Versi: "1.0.0", Hash: []string{h('a')}}}
	if err := sah.Validasi(); err != nil {
		t.Fatal(err)
	}
	salah := []Katalog{
		{"IPA": {Versi: "1.0.0", Hash: []string{h('a')}}},
		{"ipa": {Versi: "1.0", Hash: []string{h('a')}}},
		{"ipa": {Versi: "1.0.0"}},
		{"ipa": {Versi: "1.0.0", Hash: []string{"zz"}}},
	}
	for _, k := range salah {
		if err := k.Validasi(); !errors.Is(err, ErrKatalogTidakSah) {
			t.Errorf("katalog %v seharusnya ditolak", k)
		}
	}
	if !sah.Sama(sah.Normalisasi()) || sah.Sama(Katalog{}) {
		t.Error("Sama salah")
	}
	if sah.Sama(Katalog{"ips": sah["ipa"]}) || sah.Sama(Katalog{"ipa": {Versi: "1.0.1", Hash: []string{h('a')}}}) {
		t.Error("Sama harus membandingkan ID dan versi")
	}
}

func TestRingkasanValidasi(t *testing.T) {
	r := Ringkasan{Format: FormatRingkasan, Sekolah: "SD Contoh", Katalog: Katalog{}, Objek: []string{h('a')}}
	if err := r.Validasi(); err != nil {
		t.Fatal(err)
	}
	salah := []Ringkasan{
		{Format: 2, Katalog: Katalog{}},
		{Format: 1, Sekolah: strings.Repeat("x", 129), Katalog: Katalog{}},
		{Format: 1, Katalog: Katalog{"X": {}}},
		{Format: 1, Katalog: Katalog{}, Objek: []string{"bukan-hash"}},
	}
	for _, s := range salah {
		if err := s.Validasi(); !errors.Is(err, ErrKatalogTidakSah) {
			t.Errorf("ringkasan %+v seharusnya ditolak", s)
		}
	}
}

func genKatalog() *rapid.Generator[Katalog] {
	return rapid.Custom(func(t *rapid.T) Katalog {
		k := Katalog{}
		n := rapid.IntRange(0, 4).Draw(t, "n")
		for range n {
			id := rapid.SampledFrom([]string{"ipa", "mtk", "ips", "bindo"}).Draw(t, "id")
			hs := rapid.SliceOfN(rapid.SampledFrom([]string{h('a'), h('b'), h('c')}), 1, 2).Draw(t, "hash")
			k[id] = Entri{Versi: genVersi().Draw(t, "versi"), Hash: hs}
		}
		return k
	})
}

// P6: Gabung komutatif, asosiatif, dan idempoten. Sekolah yang bertukar paket
// dalam urutan apa pun berakhir dengan katalog yang sama.
func TestPropertiGabungCRDT(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		a, b, c := genKatalog().Draw(t, "a"), genKatalog().Draw(t, "b"), genKatalog().Draw(t, "c")
		if !Gabung(a, b).Sama(Gabung(b, a)) {
			t.Fatal("tidak komutatif")
		}
		if !Gabung(Gabung(a, b), c).Sama(Gabung(a, Gabung(b, c))) {
			t.Fatal("tidak asosiatif")
		}
		if !Gabung(a, a).Sama(a.Normalisasi()) {
			t.Fatal("tidak idempoten")
		}
	})
}

// P7: hasil gabung tidak pernah menurunkan versi modul mana pun.
func TestPropertiGabungMonoton(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		a, b := genKatalog().Draw(t, "a"), genKatalog().Draw(t, "b")
		g := Gabung(a, b)
		for _, sumber := range []Katalog{a, b} {
			for id, e := range sumber {
				if BandingkanStringVersi(g[id].Versi, e.Versi) < 0 {
					t.Fatalf("versi %s turun dari %s ke %s", id, e.Versi, g[id].Versi)
				}
			}
		}
	})
}
