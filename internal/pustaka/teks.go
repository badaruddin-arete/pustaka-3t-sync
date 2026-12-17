package pustaka

import (
	"html"
	"regexp"
	"strings"
	"unicode/utf8"
)

// PanjangIsiMaks membatasi teks isi modul yang diindeks, agar basis data
// tetap kecil di komputer sekolah.
const PanjangIsiMaks = 256 << 10

var (
	polaBlokAbaikan = regexp.MustCompile(`(?is)<(head|script|style|template|noscript)\b[^>]*>.*?</(head|script|style|template|noscript)\s*>`)
	polaKomentar    = regexp.MustCompile(`(?s)<!--.*?-->`)
	polaTag         = regexp.MustCompile(`(?s)<[^>]*>`)
	polaSpasi       = regexp.MustCompile(`\s+`)
	polaMarkdown    = regexp.MustCompile("[#*_`>|\\[\\]()~-]+")
)

// jenisTeks mengelompokkan MIME berkas yang teksnya diindeks.
func jenisTeks(mime string) string {
	switch {
	case strings.HasPrefix(mime, "text/html"):
		return "html"
	case strings.HasPrefix(mime, "text/markdown"):
		return "markdown"
	case strings.HasPrefix(mime, "text/plain"):
		return "teks"
	}
	return ""
}

// AmbilTeks mengubah isi berkas menjadi teks polos untuk indeks pencarian.
// Bita UTF-8 yang tidak sah diganti agar indeks tidak rusak.
func AmbilTeks(data []byte, jenis string) string {
	s := strings.ToValidUTF8(string(data), "�")
	switch jenis {
	case "html":
		s = polaBlokAbaikan.ReplaceAllString(s, " ")
		s = polaKomentar.ReplaceAllString(s, " ")
		s = polaTag.ReplaceAllString(s, " ")
		s = html.UnescapeString(s)
	case "markdown":
		s = polaMarkdown.ReplaceAllString(s, " ")
	}
	s = strings.Map(func(r rune) rune {
		if r == penandaAwal || r == penandaAkhir {
			return ' '
		}
		return r
	}, s)
	return strings.TrimSpace(polaSpasi.ReplaceAllString(s, " "))
}

func potongTeks(bagian []string) string {
	s := strings.Join(bagian, "\n")
	if len(s) <= PanjangIsiMaks {
		return s
	}
	s = s[:PanjangIsiMaks]
	for len(s) > 0 && !utf8.ValidString(s) {
		s = s[:len(s)-1]
	}
	return s
}

const (
	penandaAwal  = ''
	penandaAkhir = ''
)

// Potongan adalah bagian cuplikan hasil pencarian. Sorot bernilai benar untuk
// kata yang cocok dengan kueri.
type Potongan struct {
	Teks  string `json:"teks"`
	Sorot bool   `json:"sorot,omitempty"`
}

// PecahCuplikan memecah cuplikan FTS5 bertanda menjadi potongan, sehingga
// antarmuka tidak perlu menyisipkan HTML mentah.
func PecahCuplikan(s string) []Potongan {
	hasil := []Potongan{}
	sorot := false
	var b strings.Builder
	kirim := func() {
		if b.Len() > 0 {
			hasil = append(hasil, Potongan{Teks: b.String(), Sorot: sorot})
			b.Reset()
		}
	}
	for _, r := range s {
		switch r {
		case penandaAwal:
			kirim()
			sorot = true
		case penandaAkhir:
			kirim()
			sorot = false
		default:
			b.WriteRune(r)
		}
	}
	kirim()
	return hasil
}
