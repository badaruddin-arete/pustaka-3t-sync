package inti

import (
	"slices"
	"strings"
	"testing"
	"unicode"
	"unicode/utf8"

	"pgregory.net/rapid"
)

func TestSusunKueri(t *testing.T) {
	kasus := map[string]string{
		"Air hujan":              `"air"* "hujan"*`,
		"air AIR air":            `"air"*`,
		`"))) OR NEAR(`:          `"or"* "near"*`,
		"siklus-air, 2026!":      `"siklus"* "air"* "2026"*`,
		"   ":                    ``,
		"***":                    ``,
		"pecahan 1/2 = 2/4":      `"pecahan"* "1"* "2"* "4"*`,
		"Ëjaan Bahasa Indonesia": `"ëjaan"* "bahasa"* "indonesia"*`,
	}
	for masuk, ingin := range kasus {
		if dapat := SusunKueri(masuk); dapat != ingin {
			t.Errorf("SusunKueri(%q) = %q, ingin %q", masuk, dapat, ingin)
		}
	}
}

func TestKataKueriBatas(t *testing.T) {
	var b strings.Builder
	for i := range 30 {
		b.WriteString("kata")
		b.WriteRune(rune('a' + i%26))
		b.WriteString(strings.Repeat("x", i))
		b.WriteByte(' ')
	}
	if n := len(KataKueri(b.String())); n != KataKueriMaks {
		t.Errorf("jumlah kata %d, ingin %d", n, KataKueriMaks)
	}
	panjang := KataKueri(strings.Repeat("é", 100))[0]
	if len(panjang) > PanjangKataMaks || !utf8.ValidString(panjang) {
		t.Errorf("kata panjang tidak dipotong dengan benar: %d bita", len(panjang))
	}
	masukan := strings.Repeat("ab ", 400) + "terakhir"
	if strings.Contains(SusunKueri(masukan), "terakhir") {
		t.Error("masukan lebih dari batas harus dipotong")
	}
	if potongUTF8("ab", 5) != "ab" || potongUTF8("aé", 2) != "a" {
		t.Error("potongUTF8 salah")
	}
}

// P4: kueri hasil SusunKueri hanya memuat kata yang dikutip, tanpa operator
// atau tanda kutip dari pengguna.
func TestPropertiKueriAman(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		masukan := rapid.String().Draw(t, "masukan")
		q := SusunKueri(masukan)
		if q == "" {
			return
		}
		for _, bagian := range strings.Split(q, " ") {
			if !strings.HasPrefix(bagian, `"`) || !strings.HasSuffix(bagian, `"*`) {
				t.Fatalf("bagian %q tidak berbentuk \"kata\"*", bagian)
			}
			kata := strings.TrimSuffix(strings.TrimPrefix(bagian, `"`), `"*`)
			if kata == "" || strings.IndexFunc(kata, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) }) >= 0 {
				t.Fatalf("kata %q memuat karakter selain huruf atau angka", kata)
			}
		}
	})
}

// P5: KataKueri idempoten dan tidak menghasilkan kata ganda.
func TestPropertiKataKueri(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		k := KataKueri(rapid.String().Draw(t, "masukan"))
		if len(k) > KataKueriMaks {
			t.Fatalf("terlalu banyak kata: %d", len(k))
		}
		s := slices.Clone(k)
		slices.Sort(s)
		if len(slices.Compact(s)) != len(k) {
			t.Fatalf("ada kata ganda: %v", k)
		}
		if ulang := KataKueri(strings.Join(k, " ")); !slices.Equal(ulang, k) {
			t.Fatalf("tidak idempoten: %v lalu %v", k, ulang)
		}
	})
}

func FuzzSusunKueri(f *testing.F) {
	for _, s := range []string{"air", `" OR 1=1 --`, "NEAR(a b)", "a*", "é\x00"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		q := SusunKueri(s)
		if strings.Count(q, `"`)%2 != 0 {
			t.Fatalf("tanda kutip tidak berpasangan: %q", q)
		}
		for _, r := range []string{"(", ")", ":", "^", "+", "-"} {
			if strings.Contains(q, r) {
				t.Fatalf("kueri memuat operator %q: %q", r, q)
			}
		}
	})
}
