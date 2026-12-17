package inti

import (
	"strings"
	"unicode"
)

// Batas penyusunan kueri agar pencarian tetap ringan di perangkat lemah.
const (
	KataKueriMaks    = 12
	PanjangKataMaks  = 48
	PanjangMasukMaks = 512
)

// SusunKueri mengubah masukan bebas dari kotak pencarian menjadi ekspresi
// MATCH FTS5 yang aman. Masukan dipecah menjadi kata (huruf dan angka saja);
// setiap kata dikutip ganda dan diberi tanda awalan "*", lalu digabung dengan
// AND implisit. Operator, tanda kutip, dan tanda baca dari pengguna tidak
// pernah diteruskan ke FTS5. Hasil kosong berarti tidak ada kata yang dapat
// dicari.
func SusunKueri(masukan string) string {
	if len(masukan) > PanjangMasukMaks {
		masukan = potongUTF8(masukan, PanjangMasukMaks)
	}
	kata := KataKueri(masukan)
	bagian := make([]string, 0, len(kata))
	for _, k := range kata {
		bagian = append(bagian, `"`+k+`"*`)
	}
	return strings.Join(bagian, " ")
}

// KataKueri memecah masukan menjadi kata huruf kecil yang unik, sesuai urutan
// kemunculan, paling banyak KataKueriMaks kata.
func KataKueri(masukan string) []string {
	pisah := strings.FieldsFunc(masukan, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
	terlihat := make(map[string]bool, len(pisah))
	var hasil []string
	for _, k := range pisah {
		k = strings.ToLower(k)
		if len(k) > PanjangKataMaks {
			k = potongUTF8(k, PanjangKataMaks)
		}
		if terlihat[k] {
			continue
		}
		terlihat[k] = true
		hasil = append(hasil, k)
		if len(hasil) == KataKueriMaks {
			break
		}
	}
	return hasil
}

// potongUTF8 memotong s menjadi paling banyak n bita tanpa memutus karakter.
func potongUTF8(s string, n int) string {
	if len(s) <= n {
		return s
	}
	for n > 0 && !isAwalRune(s[n]) {
		n--
	}
	return s[:n]
}

func isAwalRune(b byte) bool { return b&0xC0 != 0x80 }
