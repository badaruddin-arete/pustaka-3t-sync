package inti

import (
	"errors"
	"fmt"
	"path"
	"strings"
	"unicode/utf8"
)

// ErrJalurTidakSah menandai jalur berkas modul yang dapat keluar dari
// direktori data atau tidak portabel antarsistem operasi.
var ErrJalurTidakSah = errors.New("jalur tidak sah")

// ErrIDTidakSah menandai ID modul yang tidak berbentuk slug.
var ErrIDTidakSah = errors.New("ID modul tidak sah")

// PanjangJalurMaks adalah panjang maksimum jalur relatif berkas modul.
const PanjangJalurMaks = 240

// ValidasiJalur memastikan jalur berkas modul relatif, ditulis dengan garis
// miring biasa, tidak memuat "..", ".", atau segmen kosong, tidak memakai
// huruf drive, dan hanya memuat karakter yang aman di Windows, macOS, dan
// Linux.
func ValidasiJalur(p string) error {
	if p == "" || len(p) > PanjangJalurMaks || !utf8.ValidString(p) {
		return fmt.Errorf("%w: %q", ErrJalurTidakSah, p)
	}
	if strings.HasPrefix(p, "/") || path.Clean(p) != p {
		return fmt.Errorf("%w: %q harus relatif dan bersih", ErrJalurTidakSah, p)
	}
	for _, seg := range strings.Split(p, "/") {
		if seg == "" || seg == "." || seg == ".." {
			return fmt.Errorf("%w: segmen %q", ErrJalurTidakSah, seg)
		}
		if strings.HasSuffix(seg, ".") || strings.HasSuffix(seg, " ") {
			return fmt.Errorf("%w: segmen %q diakhiri titik atau spasi", ErrJalurTidakSah, seg)
		}
		if namaCadanganWindows(seg) {
			return fmt.Errorf("%w: nama %q dicadangkan Windows", ErrJalurTidakSah, seg)
		}
		for _, r := range seg {
			if r < 0x20 || r == 0x7f || strings.ContainsRune(`\:*?"<>|`, r) {
				return fmt.Errorf("%w: karakter %q di %q", ErrJalurTidakSah, r, p)
			}
		}
	}
	return nil
}

func namaCadanganWindows(seg string) bool {
	dasar, _, _ := strings.Cut(strings.ToUpper(seg), ".")
	switch dasar {
	case "CON", "PRN", "AUX", "NUL":
		return true
	}
	if len(dasar) == 4 && (strings.HasPrefix(dasar, "COM") || strings.HasPrefix(dasar, "LPT")) {
		return dasar[3] >= '1' && dasar[3] <= '9'
	}
	return false
}

// ValidasiID memastikan ID modul berupa slug huruf kecil, angka, dan tanda
// hubung, misalnya "ipa-fase-d-ekosistem".
func ValidasiID(id string) error {
	if id == "" || len(id) > 64 || id[0] == '-' || id[len(id)-1] == '-' || strings.Contains(id, "--") {
		return fmt.Errorf("%w: %q", ErrIDTidakSah, id)
	}
	for i := 0; i < len(id); i++ {
		c := id[i]
		if (c < 'a' || c > 'z') && (c < '0' || c > '9') && c != '-' {
			return fmt.Errorf("%w: %q", ErrIDTidakSah, id)
		}
	}
	return nil
}

// HashSah bernilai benar untuk SHA-256 dalam 64 digit heksadesimal kecil.
func HashSah(h string) bool {
	if len(h) != 64 {
		return false
	}
	for i := 0; i < len(h); i++ {
		c := h[i]
		if (c < '0' || c > '9') && (c < 'a' || c > 'f') {
			return false
		}
	}
	return true
}

// Fase Kurikulum Merdeka yang diterima: A (kelas 1–2) sampai F (kelas 11–12).
var faseSah = map[string]bool{"A": true, "B": true, "C": true, "D": true, "E": true, "F": true}

// ValidasiFase memastikan fase berupa huruf A sampai F.
func ValidasiFase(f string) error {
	if !faseSah[f] {
		return fmt.Errorf("fase %q tidak sah; gunakan A, B, C, D, E, atau F", f)
	}
	return nil
}
