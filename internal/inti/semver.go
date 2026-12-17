// Package inti berisi logika murni pustaka-3t-sync: versi semantik, katalog
// modul, manifest paket, rencana delta, validasi jalur, dan penyusunan kueri
// pencarian. Paket ini tidak melakukan I/O, tidak membaca jam sistem, dan
// tidak membangkitkan bilangan acak; waktu dan identitas diberikan oleh
// lapisan adapter sebagai argumen.
package inti

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// ErrVersiTidakSah menandai string versi yang tidak memenuhi SemVer 2.0.0.
var ErrVersiTidakSah = errors.New("versi tidak sah")

// Versi adalah versi semantik sesuai spesifikasi SemVer 2.0.0.
type Versi struct {
	Mayor, Minor, Patch uint64
	Pra                 []string // pengenal prarilis, mis. ["beta", "2"]
	Bangun              string   // metadata build; diabaikan saat membandingkan
}

// UraiVersi mengurai string versi seperti "1.2.0", "2.0.0-beta.1", atau
// "1.0.0+20261217".
func UraiVersi(s string) (Versi, error) {
	var v Versi
	if s == "" || len(s) > 128 {
		return v, fmt.Errorf("%w: %q", ErrVersiTidakSah, s)
	}
	inti, bangun, adaBangun := strings.Cut(s, "+")
	if adaBangun {
		if !pengenalSah(bangun, false) {
			return v, fmt.Errorf("%w: metadata build %q", ErrVersiTidakSah, bangun)
		}
		v.Bangun = bangun
	}
	inti, pra, adaPra := strings.Cut(inti, "-")
	if adaPra {
		if !pengenalSah(pra, true) {
			return v, fmt.Errorf("%w: prarilis %q", ErrVersiTidakSah, pra)
		}
		v.Pra = strings.Split(pra, ".")
	}
	bagian := strings.Split(inti, ".")
	if len(bagian) != 3 {
		return v, fmt.Errorf("%w: %q harus berbentuk MAYOR.MINOR.PATCH", ErrVersiTidakSah, s)
	}
	angka := [3]uint64{}
	for i, b := range bagian {
		n, err := angkaNumerik(b)
		if err != nil {
			return v, fmt.Errorf("%w: %q", ErrVersiTidakSah, s)
		}
		angka[i] = n
	}
	v.Mayor, v.Minor, v.Patch = angka[0], angka[1], angka[2]
	return v, nil
}

// angkaNumerik menerima digit tanpa nol di depan (kecuali "0").
func angkaNumerik(s string) (uint64, error) {
	if s == "" || (len(s) > 1 && s[0] == '0') {
		return 0, ErrVersiTidakSah
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return 0, ErrVersiTidakSah
		}
	}
	return strconv.ParseUint(s, 10, 64)
}

// pengenalSah memeriksa deret pengenal bertitik. Untuk prarilis, pengenal
// numerik tidak boleh diawali nol.
func pengenalSah(s string, prarilis bool) bool {
	if s == "" {
		return false
	}
	for _, p := range strings.Split(s, ".") {
		if p == "" {
			return false
		}
		numerik := true
		for i := 0; i < len(p); i++ {
			c := p[i]
			switch {
			case c >= '0' && c <= '9':
			case c >= 'a' && c <= 'z', c >= 'A' && c <= 'Z', c == '-':
				numerik = false
			default:
				return false
			}
		}
		if prarilis && numerik && ((len(p) > 1 && p[0] == '0') || len(p) > 19) {
			return false
		}
	}
	return true
}

// String mengembalikan bentuk kanonik versi.
func (v Versi) String() string {
	s := fmt.Sprintf("%d.%d.%d", v.Mayor, v.Minor, v.Patch)
	if len(v.Pra) > 0 {
		s += "-" + strings.Join(v.Pra, ".")
	}
	if v.Bangun != "" {
		s += "+" + v.Bangun
	}
	return s
}

// BandingkanVersi mengembalikan -1, 0, atau 1 menurut urutan prioritas
// SemVer 2.0.0. Metadata build tidak dipertimbangkan.
func BandingkanVersi(a, b Versi) int {
	for _, p := range [3][2]uint64{{a.Mayor, b.Mayor}, {a.Minor, b.Minor}, {a.Patch, b.Patch}} {
		if c := bandingUint(p[0], p[1]); c != 0 {
			return c
		}
	}
	switch {
	case len(a.Pra) == 0 && len(b.Pra) == 0:
		return 0
	case len(a.Pra) == 0:
		return 1
	case len(b.Pra) == 0:
		return -1
	}
	for i := 0; i < len(a.Pra) && i < len(b.Pra); i++ {
		if c := bandingPengenal(a.Pra[i], b.Pra[i]); c != 0 {
			return c
		}
	}
	return bandingUint(uint64(len(a.Pra)), uint64(len(b.Pra)))
}

func bandingUint(a, b uint64) int {
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	}
	return 0
}

func bandingPengenal(a, b string) int {
	na, ea := strconv.ParseUint(a, 10, 64)
	nb, eb := strconv.ParseUint(b, 10, 64)
	switch {
	case ea == nil && eb == nil:
		return bandingUint(na, nb)
	case ea == nil:
		return -1 // pengenal numerik lebih rendah daripada alfanumerik
	case eb == nil:
		return 1
	}
	return strings.Compare(a, b)
}
