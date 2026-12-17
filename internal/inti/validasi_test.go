package inti

import (
	"errors"
	"strings"
	"testing"

	"pgregory.net/rapid"
)

func TestValidasiJalur(t *testing.T) {
	sah := []string{"index.html", "gambar/siklus-air.svg", "a/b/c.txt", "Bab 1/catatan guru.md", "peta_ü.svg"}
	for _, p := range sah {
		if err := ValidasiJalur(p); err != nil {
			t.Errorf("ValidasiJalur(%q) = %v", p, err)
		}
	}
	tidak := []string{"", "/etc/passwd", "../rahasia", "a/../b", "a//b", "./a", "a/.", "a\\b", "C:/x",
		"c:x", "a/CON", "nul.txt", "com1", "LPT9.log", "titik.", "spasi ", "a\x00b", "tab\tx", "a*b",
		"a?b", "a|b", "a\"b", "<a>", "x/", strings.Repeat("a", PanjangJalurMaks+1), "\xff"}
	for _, p := range tidak {
		if err := ValidasiJalur(p); !errors.Is(err, ErrJalurTidakSah) {
			t.Errorf("ValidasiJalur(%q) seharusnya ditolak, dapat %v", p, err)
		}
	}
	if namaCadanganWindows("COM0") || namaCadanganWindows("CONSOLE") || namaCadanganWindows("COMX") {
		t.Error("nama biasa dianggap cadangan Windows")
	}
}

// P3: jalur yang lolos validasi tidak pernah keluar dari direktori data.
func TestPropertiJalurTidakKeluar(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		seg := rapid.SliceOfN(rapid.SampledFrom([]string{"a", "..", ".", "", "b c", "x.y", "CON", "z\\", "é"}), 1, 5).Draw(t, "segmen")
		p := strings.Join(seg, "/")
		if ValidasiJalur(p) != nil {
			return
		}
		for _, s := range strings.Split(p, "/") {
			if s == ".." || s == "." || s == "" {
				t.Fatalf("jalur %q lolos padahal berbahaya", p)
			}
		}
	})
}

func FuzzValidasiJalur(f *testing.F) {
	for _, s := range []string{"index.html", "../x", "a/b", "C:\\x", "con"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, p string) {
		if ValidasiJalur(p) != nil {
			return
		}
		if strings.HasPrefix(p, "/") || strings.Contains(p, "\\") || strings.Contains(p, ":") {
			t.Fatalf("jalur %q lolos padahal tidak relatif atau tidak portabel", p)
		}
		for _, s := range strings.Split(p, "/") {
			if s == ".." || s == "." || s == "" {
				t.Fatalf("jalur %q memuat segmen %q", p, s)
			}
		}
	})
}

func TestValidasiID(t *testing.T) {
	for _, id := range []string{"ipa-siklus-air", "a", "modul-1", strings.Repeat("a", 64)} {
		if err := ValidasiID(id); err != nil {
			t.Errorf("ValidasiID(%q) = %v", id, err)
		}
	}
	for _, id := range []string{"", "-a", "a-", "a--b", "Huruf", "a_b", "a b", strings.Repeat("a", 65), "é"} {
		if err := ValidasiID(id); !errors.Is(err, ErrIDTidakSah) {
			t.Errorf("ValidasiID(%q) seharusnya ditolak", id)
		}
	}
}

func TestHashDanFase(t *testing.T) {
	if !HashSah(strings.Repeat("a", 64)) || HashSah(strings.Repeat("A", 64)) || HashSah("abc") || HashSah(strings.Repeat("g", 64)) {
		t.Error("HashSah salah")
	}
	for _, f := range []string{"A", "B", "C", "D", "E", "F"} {
		if ValidasiFase(f) != nil {
			t.Errorf("fase %s ditolak", f)
		}
	}
	for _, f := range []string{"", "G", "a", "AB"} {
		if ValidasiFase(f) == nil {
			t.Errorf("fase %q diterima", f)
		}
	}
}
