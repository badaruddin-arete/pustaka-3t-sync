package inti

import (
	"errors"
	"strings"
	"testing"

	"pgregory.net/rapid"
)

func TestUraiVersi(t *testing.T) {
	sah := []string{"0.0.0", "1.2.3", "10.20.30", "1.0.0-alpha", "1.0.0-alpha.1", "1.0.0-0.3.7",
		"1.0.0-x.7.z.92", "1.0.0+20261216", "1.0.0-beta+exp.sha.5114f85", "1.0.0-x-y-z.--"}
	for _, s := range sah {
		v, err := UraiVersi(s)
		if err != nil {
			t.Errorf("UraiVersi(%q) galat: %v", s, err)
			continue
		}
		if v.String() != s {
			t.Errorf("String() = %q, ingin %q", v.String(), s)
		}
	}
	tidak := []string{"", "1", "1.2", "1.2.3.4", "01.2.3", "1.02.3", "1.2.03", "1.2.3-", "1.2.3+",
		"1.2.3-01", "1.2.3-a..b", "1.2.3+a..b", "v1.2.3", "1.2.3-α", "a.b.c", "1.2.-3",
		"1.2.3-" + strings.Repeat("9", 20), "99999999999999999999.0.0", strings.Repeat("1", 129)}
	for _, s := range tidak {
		if _, err := UraiVersi(s); !errors.Is(err, ErrVersiTidakSah) {
			t.Errorf("UraiVersi(%q) seharusnya ErrVersiTidakSah, dapat %v", s, err)
		}
	}
}

func TestBandingkanVersiContohSemVer(t *testing.T) {
	// Urutan dari bagian 11 spesifikasi SemVer 2.0.0.
	urut := []string{"1.0.0-alpha", "1.0.0-alpha.1", "1.0.0-alpha.beta", "1.0.0-beta",
		"1.0.0-beta.2", "1.0.0-beta.11", "1.0.0-rc.1", "1.0.0", "1.0.1", "1.1.0", "2.0.0"}
	for i := 0; i+1 < len(urut); i++ {
		if c := BandingkanStringVersi(urut[i], urut[i+1]); c != -1 {
			t.Errorf("%s < %s, dapat %d", urut[i], urut[i+1], c)
		}
		if c := BandingkanStringVersi(urut[i+1], urut[i]); c != 1 {
			t.Errorf("%s > %s, dapat %d", urut[i+1], urut[i], c)
		}
	}
	if BandingkanStringVersi("1.0.0+a", "1.0.0+b") != 0 {
		t.Error("metadata build harus diabaikan")
	}
}

func TestBandingkanStringVersiTidakSah(t *testing.T) {
	if BandingkanStringVersi("rusak", "0.0.1") != -1 || BandingkanStringVersi("0.0.1", "rusak") != 1 {
		t.Error("versi tidak sah harus lebih rendah")
	}
	if BandingkanStringVersi("a", "b") != -1 || BandingkanStringVersi("b", "a") != 1 || BandingkanStringVersi("a", "a") != 0 {
		t.Error("dua versi tidak sah dibandingkan sebagai string")
	}
}

// genVersi membangkitkan string versi SemVer yang sah.
func genVersi() *rapid.Generator[string] {
	return rapid.Custom(func(t *rapid.T) string {
		v := Versi{
			Mayor: rapid.Uint64Range(0, 3).Draw(t, "mayor"),
			Minor: rapid.Uint64Range(0, 3).Draw(t, "minor"),
			Patch: rapid.Uint64Range(0, 3).Draw(t, "patch"),
		}
		if rapid.Bool().Draw(t, "pra") {
			v.Pra = rapid.SliceOfN(rapid.SampledFrom([]string{"alpha", "beta", "rc", "0", "1", "2", "11", "x-y"}), 1, 3).Draw(t, "pengenal")
		}
		if rapid.Bool().Draw(t, "bangun") {
			v.Bangun = rapid.SampledFrom([]string{"b1", "20261216", "sha.5114f85"}).Draw(t, "metadata")
		}
		return v.String()
	})
}

// P1: urutan versi adalah praurutan total yang antisimetris dan transitif.
func TestPropertiUrutanVersi(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		a, b, c := genVersi().Draw(t, "a"), genVersi().Draw(t, "b"), genVersi().Draw(t, "c")
		if BandingkanStringVersi(a, b) != -BandingkanStringVersi(b, a) {
			t.Fatalf("tidak antisimetris: %s %s", a, b)
		}
		if BandingkanStringVersi(a, a) != 0 {
			t.Fatalf("tidak refleksif: %s", a)
		}
		if BandingkanStringVersi(a, b) <= 0 && BandingkanStringVersi(b, c) <= 0 && BandingkanStringVersi(a, c) > 0 {
			t.Fatalf("tidak transitif: %s %s %s", a, b, c)
		}
	})
}

// P2: mengurai lalu menulis ulang versi tidak mengubahnya.
func TestPropertiVersiBolakBalik(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		s := genVersi().Draw(t, "versi")
		v, err := UraiVersi(s)
		if err != nil || v.String() != s {
			t.Fatalf("UraiVersi(%q) = %v, %v", s, v, err)
		}
	})
}

func FuzzUraiVersi(f *testing.F) {
	for _, s := range []string{"1.0.0", "1.0.0-rc.1+b", "01.0.0", "1..0", ""} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		v, err := UraiVersi(s)
		if err != nil {
			return
		}
		if v.String() != s {
			t.Fatalf("versi sah %q ditulis ulang menjadi %q", s, v.String())
		}
		if BandingkanVersi(v, v) != 0 {
			t.Fatal("tidak refleksif")
		}
	})
}
