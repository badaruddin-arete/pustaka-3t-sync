package inti

import (
	"errors"
	"fmt"
	"slices"
	"sort"
)

// ErrKatalogTidakSah menandai katalog atau ringkasan yang tidak valid.
var ErrKatalogTidakSah = errors.New("katalog tidak sah")

// Entri adalah keadaan satu modul di katalog sebuah sekolah: versi tertinggi
// yang dimiliki dan himpunan hash manifest untuk versi tersebut. Lebih dari
// satu hash berarti ada konflik: dua penerbit memakai nomor versi yang sama
// untuk isi yang berbeda.
type Entri struct {
	Versi string   `json:"versi"`
	Hash  []string `json:"hash"`
}

// Konflik bernilai benar bila satu versi memiliki lebih dari satu isi.
func (e Entri) Konflik() bool { return len(e.Hash) > 1 }

// Katalog memetakan ID modul ke entrinya.
type Katalog map[string]Entri

// Validasi memeriksa setiap ID, versi, dan hash di katalog.
func (k Katalog) Validasi() error {
	for id, e := range k {
		if err := ValidasiID(id); err != nil {
			return fmt.Errorf("%w: %w", ErrKatalogTidakSah, err)
		}
		if _, err := UraiVersi(e.Versi); err != nil {
			return fmt.Errorf("%w: modul %s: %w", ErrKatalogTidakSah, id, err)
		}
		if len(e.Hash) == 0 {
			return fmt.Errorf("%w: modul %s tanpa hash", ErrKatalogTidakSah, id)
		}
		for _, h := range e.Hash {
			if !HashSah(h) {
				return fmt.Errorf("%w: modul %s: hash %q", ErrKatalogTidakSah, id, h)
			}
		}
	}
	return nil
}

// ID mengembalikan ID modul katalog secara terurut.
func (k Katalog) ID() []string {
	ids := make([]string, 0, len(k))
	for id := range k {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids
}

// Konflik mengembalikan ID modul yang memiliki konflik, terurut.
func (k Katalog) Konflik() []string {
	var ids []string
	for _, id := range k.ID() {
		if k[id].Konflik() {
			ids = append(ids, id)
		}
	}
	return ids
}

// BandingkanStringVersi membandingkan dua string versi. Versi yang tidak sah
// dianggap lebih rendah daripada versi yang sah agar urutan tetap total.
func BandingkanStringVersi(a, b string) int {
	va, ea := UraiVersi(a)
	vb, eb := UraiVersi(b)
	switch {
	case ea != nil && eb != nil:
		return compareString(a, b)
	case ea != nil:
		return -1
	case eb != nil:
		return 1
	}
	return BandingkanVersi(va, vb)
}

func compareString(a, b string) int {
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	}
	return 0
}

// gabungEntri menggabungkan dua entri satu modul. Versi lebih tinggi menang;
// pada prioritas versi yang sama, himpunan hash disatukan dan string versi
// terkecil secara leksikografis dipilih agar hasil tidak bergantung urutan.
func gabungEntri(a, b Entri) Entri {
	switch BandingkanStringVersi(a.Versi, b.Versi) {
	case 1:
		return normalEntri(a)
	case -1:
		return normalEntri(b)
	}
	versi := a.Versi
	if b.Versi < versi {
		versi = b.Versi
	}
	hash := append(slices.Clone(a.Hash), b.Hash...)
	return normalEntri(Entri{Versi: versi, Hash: hash})
}

func normalEntri(e Entri) Entri {
	h := slices.Clone(e.Hash)
	slices.Sort(h)
	return Entri{Versi: e.Versi, Hash: slices.Compact(h)}
}

// Gabung menggabungkan dua katalog. Operasi ini komutatif, asosiatif, dan
// idempoten untuk katalog yang sudah dinormalisasi, sehingga sekolah yang
// bertukar paket dalam urutan apa pun mencapai katalog yang sama.
func Gabung(a, b Katalog) Katalog {
	hasil := make(Katalog, len(a)+len(b))
	for id, e := range a {
		hasil[id] = normalEntri(e)
	}
	for id, e := range b {
		if lama, ada := hasil[id]; ada {
			hasil[id] = gabungEntri(lama, e)
		} else {
			hasil[id] = normalEntri(e)
		}
	}
	return hasil
}

// Normalisasi mengurutkan dan menghapus hash ganda di setiap entri.
func (k Katalog) Normalisasi() Katalog {
	return Gabung(k, nil)
}

// Sama bernilai benar bila dua katalog berisi entri yang sama.
func (k Katalog) Sama(lain Katalog) bool {
	if len(k) != len(lain) {
		return false
	}
	for id, e := range k {
		f, ada := lain[id]
		if !ada || e.Versi != f.Versi || !slices.Equal(e.Hash, f.Hash) {
			return false
		}
	}
	return true
}

// Ringkasan adalah keterangan yang dibawa flashdisk dari sekolah tujuan ke
// pusat gugus: katalog sekolah dan daftar hash objek yang sudah dimiliki.
type Ringkasan struct {
	Format  int      `json:"format"`
	Sekolah string   `json:"sekolah,omitempty"`
	Katalog Katalog  `json:"katalog"`
	Objek   []string `json:"objek"`
}

// FormatRingkasan adalah versi format berkas ringkasan.json.
const FormatRingkasan = 1

// Validasi memeriksa format, katalog, dan daftar objek ringkasan.
func (r Ringkasan) Validasi() error {
	if r.Format != FormatRingkasan {
		return fmt.Errorf("%w: format ringkasan %d tidak didukung", ErrKatalogTidakSah, r.Format)
	}
	if len(r.Sekolah) > 128 {
		return fmt.Errorf("%w: nama sekolah terlalu panjang", ErrKatalogTidakSah)
	}
	if err := r.Katalog.Validasi(); err != nil {
		return err
	}
	for _, h := range r.Objek {
		if !HashSah(h) {
			return fmt.Errorf("%w: hash objek %q", ErrKatalogTidakSah, h)
		}
	}
	return nil
}
