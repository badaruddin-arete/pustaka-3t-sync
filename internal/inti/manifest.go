package inti

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
)

// ErrManifestTidakSah menandai manifest paket yang tidak valid.
var ErrManifestTidakSah = errors.New("manifest tidak sah")

// Konstanta format manifest P3T1.
const (
	FormatManifest = 1
	JenisPenuh     = "penuh"
	JenisDelta     = "delta"

	BerkasPerModulMaks = 10000
	ModulPerPaketMaks  = 5000
)

// Berkas adalah satu berkas di dalam modul, dialamatkan dengan SHA-256 isinya.
type Berkas struct {
	Jalur  string `json:"jalur"`
	SHA256 string `json:"sha256"`
	Ukuran int64  `json:"ukuran"`
	MIME   string `json:"mime"`
}

// Modul adalah metadata satu modul belajar beserta daftar berkasnya.
type Modul struct {
	ID          string   `json:"id"`
	Versi       string   `json:"versi"`
	Judul       string   `json:"judul"`
	Mapel       string   `json:"mapel"`
	Fase        string   `json:"fase"`
	Ringkasan   string   `json:"ringkasan"`
	Utama       string   `json:"utama"`
	Diterbitkan string   `json:"diterbitkan"`
	Berkas      []Berkas `json:"berkas"`
}

// Objek adalah satu frame zstd di dalam paket.
type Objek struct {
	SHA256     string `json:"sha256"`
	Ukuran     int64  `json:"ukuran"`
	Posisi     int64  `json:"posisi"`
	UkuranZstd int64  `json:"ukuran_zstd"`
}

// Manifest adalah daftar isi paket P3T1.
type Manifest struct {
	Format   int     `json:"format"`
	Jenis    string  `json:"jenis"`
	Penerbit string  `json:"penerbit,omitempty"`
	Modul    []Modul `json:"modul"`
	Objek    []Objek `json:"objek"`
}

// Kanonik mengembalikan salinan modul dengan berkas terurut menurut jalur.
func (m Modul) Kanonik() Modul {
	m.Berkas = slices.Clone(m.Berkas)
	slices.SortFunc(m.Berkas, func(a, b Berkas) int { return strings.Compare(a.Jalur, b.Jalur) })
	return m
}

// Hash mengembalikan SHA-256 dari JSON kanonik modul. Hash ini mengikat
// metadata dan seluruh isi berkas modul, sehingga dua modul dengan versi sama
// tetapi isi berbeda selalu memiliki hash berbeda.
func (m Modul) Hash() string {
	b, err := json.Marshal(m.Kanonik())
	if err != nil {
		// Struktur Modul hanya berisi string dan angka; Marshal tidak gagal.
		panic(err)
	}
	s := sha256.Sum256(b)
	return hex.EncodeToString(s[:])
}

// Validasi memeriksa metadata dan daftar berkas modul.
func (m Modul) Validasi() error {
	salah := func(format string, a ...any) error {
		return fmt.Errorf("%w: modul %q: %s", ErrManifestTidakSah, m.ID, fmt.Sprintf(format, a...))
	}
	if err := ValidasiID(m.ID); err != nil {
		return fmt.Errorf("%w: %w", ErrManifestTidakSah, err)
	}
	if _, err := UraiVersi(m.Versi); err != nil {
		return salah("%v", err)
	}
	if err := teksSah(m.Judul, 1, 200); err != nil {
		return salah("judul %v", err)
	}
	if err := teksSah(m.Mapel, 1, 64); err != nil {
		return salah("mapel %v", err)
	}
	if err := ValidasiFase(m.Fase); err != nil {
		return salah("%v", err)
	}
	if err := teksSah(m.Ringkasan, 0, 2000); err != nil {
		return salah("ringkasan %v", err)
	}
	if _, err := time.Parse(time.RFC3339, m.Diterbitkan); err != nil {
		return salah("tanggal terbit %q bukan RFC 3339", m.Diterbitkan)
	}
	if len(m.Berkas) == 0 || len(m.Berkas) > BerkasPerModulMaks {
		return salah("jumlah berkas %d di luar batas 1–%d", len(m.Berkas), BerkasPerModulMaks)
	}
	jalurKecil := make(map[string]bool, len(m.Berkas))
	adaUtama := false
	for _, b := range m.Berkas {
		if err := ValidasiJalur(b.Jalur); err != nil {
			return salah("%v", err)
		}
		k := strings.ToLower(b.Jalur)
		if jalurKecil[k] {
			return salah("jalur ganda (tanpa membedakan huruf besar) %q", b.Jalur)
		}
		jalurKecil[k] = true
		if !HashSah(b.SHA256) {
			return salah("hash berkas %q tidak sah", b.Jalur)
		}
		if b.Ukuran < 0 {
			return salah("ukuran berkas %q negatif", b.Jalur)
		}
		if !MIMESah(b.MIME) {
			return salah("MIME %q tidak sah", b.MIME)
		}
		if b.Jalur == m.Utama {
			adaUtama = true
		}
	}
	if !adaUtama {
		return salah("berkas utama %q tidak ada", m.Utama)
	}
	return nil
}

func teksSah(s string, min, maks int) error {
	n := len([]rune(s))
	if n < min || n > maks {
		return fmt.Errorf("harus %d–%d karakter", min, maks)
	}
	for _, r := range s {
		if r < 0x20 && r != '\n' && r != '\t' {
			return errors.New("memuat karakter kendali")
		}
	}
	return nil
}

// MIMESah menerima tipe MIME sederhana seperti "text/html; charset=utf-8".
func MIMESah(s string) bool {
	if s == "" || len(s) > 100 {
		return false
	}
	tipe, _, _ := strings.Cut(s, ";")
	utama, sub, ok := strings.Cut(strings.TrimSpace(tipe), "/")
	if !ok || utama == "" || sub == "" {
		return false
	}
	for _, r := range s {
		if r < 0x20 || r > 0x7e || r == '"' || r == '\\' {
			return false
		}
	}
	return true
}

// Validasi memeriksa struktur manifest: format, urutan kanonik, keunikan, dan
// keterkaitan antara berkas modul dan objek. Kesinambungan posisi objek di
// dalam berkas paket diperiksa oleh pembaca paket.
func (mf Manifest) Validasi() error {
	if mf.Format != FormatManifest {
		return fmt.Errorf("%w: format %d tidak didukung", ErrManifestTidakSah, mf.Format)
	}
	if mf.Jenis != JenisPenuh && mf.Jenis != JenisDelta {
		return fmt.Errorf("%w: jenis %q", ErrManifestTidakSah, mf.Jenis)
	}
	if err := teksSah(mf.Penerbit, 0, 128); err != nil {
		return fmt.Errorf("%w: penerbit %w", ErrManifestTidakSah, err)
	}
	if len(mf.Modul) > ModulPerPaketMaks {
		return fmt.Errorf("%w: lebih dari %d modul", ErrManifestTidakSah, ModulPerPaketMaks)
	}
	if len(mf.Modul) == 0 && mf.Jenis == JenisPenuh {
		return fmt.Errorf("%w: paket penuh tanpa modul", ErrManifestTidakSah)
	}
	objek := make(map[string]Objek, len(mf.Objek))
	for i, o := range mf.Objek {
		if !HashSah(o.SHA256) {
			return fmt.Errorf("%w: hash objek %q", ErrManifestTidakSah, o.SHA256)
		}
		if i > 0 && mf.Objek[i-1].SHA256 >= o.SHA256 {
			return fmt.Errorf("%w: objek tidak terurut atau ganda", ErrManifestTidakSah)
		}
		if o.Ukuran < 0 || o.Posisi < 0 || o.UkuranZstd <= 0 {
			return fmt.Errorf("%w: ukuran atau posisi objek %s", ErrManifestTidakSah, o.SHA256)
		}
		objek[o.SHA256] = o
	}
	dirujuk := make(map[string]bool, len(objek))
	for i, m := range mf.Modul {
		if err := m.Validasi(); err != nil {
			return err
		}
		if !slices.IsSortedFunc(m.Berkas, func(a, b Berkas) int { return strings.Compare(a.Jalur, b.Jalur) }) {
			return fmt.Errorf("%w: berkas modul %s tidak terurut", ErrManifestTidakSah, m.ID)
		}
		if i > 0 && bandingModul(mf.Modul[i-1], m) >= 0 {
			return fmt.Errorf("%w: modul tidak terurut atau ganda di %s", ErrManifestTidakSah, m.ID)
		}
		for _, b := range m.Berkas {
			o, ada := objek[b.SHA256]
			switch {
			case ada && o.Ukuran != b.Ukuran:
				return fmt.Errorf("%w: ukuran %s tidak cocok dengan objek", ErrManifestTidakSah, b.Jalur)
			case !ada && mf.Jenis == JenisPenuh:
				return fmt.Errorf("%w: objek %s untuk %s/%s tidak ada di paket penuh", ErrManifestTidakSah, b.SHA256, m.ID, b.Jalur)
			}
			dirujuk[b.SHA256] = true
		}
	}
	for h := range objek {
		if !dirujuk[h] {
			return fmt.Errorf("%w: objek %s tidak dirujuk modul mana pun", ErrManifestTidakSah, h)
		}
	}
	return nil
}

// bandingModul mengurutkan modul menurut ID lalu hash.
func bandingModul(a, b Modul) int {
	if c := strings.Compare(a.ID, b.ID); c != 0 {
		return c
	}
	return strings.Compare(a.Hash(), b.Hash())
}

// UrutkanModul menyusun modul dalam urutan kanonik manifest.
func UrutkanModul(ms []Modul) []Modul {
	hasil := make([]Modul, len(ms))
	for i, m := range ms {
		hasil[i] = m.Kanonik()
	}
	slices.SortFunc(hasil, bandingModul)
	return hasil
}

// KatalogDari membentuk katalog dari daftar modul.
func KatalogDari(ms []Modul) Katalog {
	k := Katalog{}
	for _, m := range ms {
		k = Gabung(k, Katalog{m.ID: {Versi: m.Versi, Hash: []string{m.Hash()}}})
	}
	return k
}

// PilihDelta memilih modul yang akan mengubah katalog sekolah tujuan dan
// objek yang belum dimiliki sekolah tersebut. Modul dipilih bila sekolah
// tujuan belum memilikinya, memiliki versi yang lebih rendah, atau memiliki
// versi setara dengan isi berbeda. Hasil terurut dan deterministik.
func PilihDelta(ms []Modul, tujuan Ringkasan) (pilih []Modul, objek []string) {
	dimiliki := make(map[string]bool, len(tujuan.Objek))
	for _, h := range tujuan.Objek {
		dimiliki[h] = true
	}
	perluObjek := map[string]bool{}
	for _, m := range UrutkanModul(ms) {
		e, ada := tujuan.Katalog[m.ID]
		if ada {
			c := BandingkanStringVersi(m.Versi, e.Versi)
			if c < 0 || (c == 0 && slices.Contains(e.Hash, m.Hash())) {
				continue
			}
		}
		pilih = append(pilih, m)
		for _, b := range m.Berkas {
			if !dimiliki[b.SHA256] {
				perluObjek[b.SHA256] = true
			}
		}
	}
	for h := range perluObjek {
		objek = append(objek, h)
	}
	slices.Sort(objek)
	return pilih, objek
}

// SemuaObjek mengembalikan hash unik seluruh berkas modul, terurut.
func SemuaObjek(ms []Modul) []string {
	set := map[string]bool{}
	for _, m := range ms {
		for _, b := range m.Berkas {
			set[b.SHA256] = true
		}
	}
	hasil := make([]string, 0, len(set))
	for h := range set {
		hasil = append(hasil, h)
	}
	slices.Sort(hasil)
	return hasil
}
