// Package paket membaca dan menulis berkas paket P3T1 (.p3t).
//
// Tata letak berkas:
//
//	header   8 bita   "P3T1", versi format (1), bendera, dua bita nol
//	objek    N frame  satu frame zstd (RFC 8878) per berkas, terurut menurut SHA-256 isi asli
//	manifest JSON     daftar modul dan objek dalam bentuk kanonik
//	penutup  148 bita posisi manifest (8), panjang manifest (8), SHA-256 isi (32),
//	                  kunci publik Ed25519 (32), tanda tangan Ed25519 (64), "P3TE"
//
// SHA-256 isi menutup seluruh bita dari awal berkas sampai panjang manifest,
// sehingga perubahan satu bita di mana pun terdeteksi. Tanda tangan bersifat
// opsional; bila bendera tanda tangan tidak dipasang, kunci publik dan tanda
// tangan wajib berisi nol.
package paket

import (
	"bytes"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"

	"github.com/badaruddin-arete/pustaka-3t-sync/internal/inti"
)

// Konstanta format P3T1.
const (
	PanjangHeader  = 8
	PanjangPenutup = 8 + 8 + 32 + ed25519.PublicKeySize + ed25519.SignatureSize + 4
	VersiFormat    = 1

	benderaBertanda = 1

	// BatasPaketBawaan menjaga paket tetap muat di flashdisk FAT32.
	BatasPaketBawaan int64 = 4<<30 - 1
	// BatasObjekBawaan membatasi ukuran asli satu berkas modul.
	BatasObjekBawaan int64 = 256 << 20
	// BatasManifest membatasi ukuran JSON manifest.
	BatasManifest int64 = 64 << 20
)

var (
	sihirAwal  = [4]byte{'P', '3', 'T', '1'}
	sihirAkhir = [4]byte{'P', '3', 'T', 'E'}
	domainTTD  = []byte("pustaka-3t-sync/P3T1\x00")
)

// Galat yang dapat diperiksa dengan errors.Is.
var (
	ErrBukanPaket       = errors.New("berkas bukan paket P3T1")
	ErrPaketRusak       = errors.New("paket rusak atau telah diubah")
	ErrTandaTangan      = errors.New("tanda tangan paket tidak sah")
	ErrPenerbitAsing    = errors.New("penerbit paket tidak terdaftar sebagai tepercaya")
	ErrWajibTandaTangan = errors.New("paket tidak bertanda tangan")
	ErrMelebihiBatas    = errors.New("ukuran melebihi batas")
	ErrObjekTidakAda    = errors.New("objek tidak ada di paket")
)

// PenyediaObjek mengembalikan frame zstd dan ukuran asli satu objek.
type PenyediaObjek func(sha string) (frame []byte, ukuranAsli int64, err error)

// Isi paket yang akan ditulis.
type Isi struct {
	Jenis    string
	Penerbit string
	Modul    []inti.Modul
	Objek    []string // hash objek yang disertakan
}

// Tulis menulis paket P3T1 ke w. Keluaran deterministik: isi dan kunci yang
// sama menghasilkan bita yang sama. Bila kunci tidak nil, paket ditandatangani.
// Batas ukuran paket diperiksa sebelum penutup ditulis; pemanggil wajib
// membuang keluaran bila Tulis mengembalikan galat.
func Tulis(w io.Writer, isi Isi, sedia PenyediaObjek, kunci ed25519.PrivateKey, batasPaket int64) (inti.Manifest, error) {
	if batasPaket <= 0 {
		batasPaket = BatasPaketBawaan
	}
	objek := slices.Clone(isi.Objek)
	slices.Sort(objek)
	objek = slices.Compact(objek)
	mf := inti.Manifest{
		Format:   inti.FormatManifest,
		Jenis:    isi.Jenis,
		Penerbit: isi.Penerbit,
		Modul:    inti.UrutkanModul(isi.Modul),
		Objek:    make([]inti.Objek, 0, len(objek)),
	}
	if mf.Modul == nil {
		mf.Modul = []inti.Modul{}
	}
	h := sha256.New()
	cw := &penghitung{w: io.MultiWriter(w, h)}
	header := [PanjangHeader]byte{}
	copy(header[:4], sihirAwal[:])
	header[4] = VersiFormat
	if kunci != nil {
		if len(kunci) != ed25519.PrivateKeySize {
			return mf, errors.New("kunci privat Ed25519 tidak sah")
		}
		header[5] = benderaBertanda
	}
	if _, err := cw.Write(header[:]); err != nil {
		return mf, err
	}
	for _, sha := range objek {
		frame, ukuran, err := sedia(sha)
		if err != nil {
			return mf, fmt.Errorf("objek %s: %w", sha, err)
		}
		mf.Objek = append(mf.Objek, inti.Objek{SHA256: sha, Ukuran: ukuran, Posisi: cw.n, UkuranZstd: int64(len(frame))})
		if cw.n+int64(len(frame)) > batasPaket {
			return mf, fmt.Errorf("%w: paket lebih dari %d bita; pecah per mapel atau fase", ErrMelebihiBatas, batasPaket)
		}
		if _, err := cw.Write(frame); err != nil {
			return mf, err
		}
	}
	if err := mf.Validasi(); err != nil {
		return mf, err
	}
	mj, err := json.Marshal(mf)
	if err != nil {
		return mf, err
	}
	posisi := cw.n
	if posisi+int64(len(mj))+PanjangPenutup > batasPaket {
		return mf, fmt.Errorf("%w: paket lebih dari %d bita; pecah per mapel atau fase", ErrMelebihiBatas, batasPaket)
	}
	if _, err := cw.Write(mj); err != nil {
		return mf, err
	}
	var angka [16]byte
	binary.BigEndian.PutUint64(angka[:8], uint64(posisi)) //nolint:gosec // posisi adalah jumlah bita tertulis, tidak negatif
	binary.BigEndian.PutUint64(angka[8:], uint64(len(mj)))
	if _, err := cw.Write(angka[:]); err != nil {
		return mf, err
	}
	hashIsi := h.Sum(nil)
	var publik [ed25519.PublicKeySize]byte
	var ttd [ed25519.SignatureSize]byte
	if kunci != nil {
		copy(publik[:], kunci.Public().(ed25519.PublicKey))
		copy(ttd[:], ed25519.Sign(kunci, pesanTTD(hashIsi)))
	}
	for _, b := range [][]byte{hashIsi, publik[:], ttd[:], sihirAkhir[:]} {
		if _, err := w.Write(b); err != nil {
			return mf, err
		}
	}
	return mf, nil
}

func pesanTTD(hashIsi []byte) []byte {
	return append(slices.Clone(domainTTD), hashIsi...)
}

type penghitung struct {
	w io.Writer
	n int64
}

func (p *penghitung) Write(b []byte) (int, error) {
	n, err := p.w.Write(b)
	p.n += int64(n)
	return n, err
}

// Opsi mengatur pemeriksaan saat membuka paket.
type Opsi struct {
	KunciPercaya     []ed25519.PublicKey // bila tidak kosong, hanya penerbit ini yang diterima
	WajibTandaTangan bool
	BatasObjek       int64
	BatasPaket       int64
}

// Paket adalah paket P3T1 yang sudah diperiksa strukturnya, hash isinya, dan
// tanda tangannya. Isi setiap objek diperiksa lagi saat dibaca.
type Paket struct {
	Manifest      inti.Manifest
	Bertanda      bool
	KunciPenerbit ed25519.PublicKey
	HashIsi       string

	r      io.ReaderAt
	objek  map[string]inti.Objek
	dekom  *Dekompresor
	batasO int64
}

// Buka memeriksa paket dari r berukuran ukuran bita.
func Buka(r io.ReaderAt, ukuran int64, opsi Opsi) (*Paket, error) {
	if opsi.BatasObjek <= 0 {
		opsi.BatasObjek = BatasObjekBawaan
	}
	if opsi.BatasPaket <= 0 {
		opsi.BatasPaket = BatasPaketBawaan
	}
	if ukuran < PanjangHeader+PanjangPenutup {
		return nil, fmt.Errorf("%w: terlalu pendek", ErrBukanPaket)
	}
	if ukuran > opsi.BatasPaket {
		return nil, fmt.Errorf("%w: paket %d bita, batas %d", ErrMelebihiBatas, ukuran, opsi.BatasPaket)
	}
	var header [PanjangHeader]byte
	if _, err := r.ReadAt(header[:], 0); err != nil {
		return nil, err
	}
	if !bytes.Equal(header[:4], sihirAwal[:]) {
		return nil, ErrBukanPaket
	}
	if header[4] != VersiFormat {
		return nil, fmt.Errorf("%w: versi format %d tidak didukung", ErrBukanPaket, header[4])
	}
	if header[5]&^benderaBertanda != 0 || header[6] != 0 || header[7] != 0 {
		return nil, fmt.Errorf("%w: header", ErrPaketRusak)
	}
	var penutup [PanjangPenutup]byte
	awalPenutup := ukuran - PanjangPenutup
	if _, err := r.ReadAt(penutup[:], awalPenutup); err != nil {
		return nil, err
	}
	if !bytes.Equal(penutup[PanjangPenutup-4:], sihirAkhir[:]) {
		return nil, fmt.Errorf("%w: penanda akhir", ErrPaketRusak)
	}
	posisiU := binary.BigEndian.Uint64(penutup[0:8])
	panjang := binary.BigEndian.Uint64(penutup[8:16])
	if panjang == 0 || panjang > uint64(BatasManifest) || posisiU < PanjangHeader ||
		posisiU > uint64(awalPenutup) || posisiU+panjang != uint64(awalPenutup) {
		return nil, fmt.Errorf("%w: posisi manifest", ErrPaketRusak)
	}
	posisi := int64(posisiU) //nolint:gosec // posisiU sudah dibatasi awalPenutup yang bertipe int64
	h := sha256.New()
	if _, err := io.Copy(h, io.NewSectionReader(r, 0, awalPenutup+16)); err != nil {
		return nil, err
	}
	hashIsi := h.Sum(nil)
	if !bytes.Equal(hashIsi, penutup[16:48]) {
		return nil, fmt.Errorf("%w: SHA-256 isi tidak cocok", ErrPaketRusak)
	}
	publik := ed25519.PublicKey(slices.Clone(penutup[48 : 48+ed25519.PublicKeySize]))
	ttd := penutup[48+ed25519.PublicKeySize : PanjangPenutup-4]
	p := &Paket{HashIsi: hex.EncodeToString(hashIsi), r: r, batasO: opsi.BatasObjek}
	if header[5]&benderaBertanda != 0 {
		if !ed25519.Verify(publik, pesanTTD(hashIsi), ttd) {
			return nil, ErrTandaTangan
		}
		if len(opsi.KunciPercaya) > 0 && !slices.ContainsFunc(opsi.KunciPercaya, func(k ed25519.PublicKey) bool { return publik.Equal(k) }) {
			return nil, fmt.Errorf("%w: %s", ErrPenerbitAsing, SidikJari(publik))
		}
		p.Bertanda = true
		p.KunciPenerbit = publik
	} else {
		if !semuaNol(publik) || !semuaNol(ttd) {
			return nil, fmt.Errorf("%w: tanda tangan tanpa bendera", ErrPaketRusak)
		}
		if opsi.WajibTandaTangan || len(opsi.KunciPercaya) > 0 {
			return nil, ErrWajibTandaTangan
		}
	}
	mj := make([]byte, panjang)
	if _, err := r.ReadAt(mj, posisi); err != nil {
		return nil, err
	}
	mf, err := uraiManifest(mj)
	if err != nil {
		return nil, err
	}
	harap := int64(PanjangHeader)
	p.objek = make(map[string]inti.Objek, len(mf.Objek))
	for _, o := range mf.Objek {
		if o.Posisi != harap {
			return nil, fmt.Errorf("%w: posisi objek %s", ErrPaketRusak, o.SHA256)
		}
		if o.Ukuran > opsi.BatasObjek {
			return nil, fmt.Errorf("%w: objek %s berukuran %d bita, batas %d", ErrMelebihiBatas, o.SHA256, o.Ukuran, opsi.BatasObjek)
		}
		harap += o.UkuranZstd
		p.objek[o.SHA256] = o
	}
	if harap != posisi {
		return nil, fmt.Errorf("%w: blok objek tidak sesuai manifest", ErrPaketRusak)
	}
	p.Manifest = mf
	p.dekom = BuatDekompresor(opsi.BatasObjek)
	return p, nil
}

// uraiManifest mengurai JSON secara ketat dan memastikan bentuknya kanonik.
func uraiManifest(mj []byte) (inti.Manifest, error) {
	var mf inti.Manifest
	dec := json.NewDecoder(bytes.NewReader(mj))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&mf); err != nil {
		return mf, fmt.Errorf("%w: manifest: %w", ErrPaketRusak, err)
	}
	if dec.More() {
		return mf, fmt.Errorf("%w: data setelah manifest", ErrPaketRusak)
	}
	if err := mf.Validasi(); err != nil {
		return mf, fmt.Errorf("%w: %w", ErrPaketRusak, err)
	}
	ulang, err := json.Marshal(mf)
	if err != nil || !bytes.Equal(ulang, mj) {
		return mf, fmt.Errorf("%w: manifest tidak kanonik", ErrPaketRusak)
	}
	return mf, nil
}

func semuaNol(b []byte) bool {
	for _, c := range b {
		if c != 0 {
			return false
		}
	}
	return true
}

// Tutup melepas sumber daya dekompresor.
func (p *Paket) Tutup() { p.dekom.Tutup() }

// Punya bernilai benar bila objek berada di paket.
func (p *Paket) Punya(sha string) bool {
	_, ada := p.objek[sha]
	return ada
}

// Frame membaca frame zstd mentah sebuah objek beserta ukuran aslinya.
func (p *Paket) Frame(sha string) ([]byte, int64, error) {
	o, ada := p.objek[sha]
	if !ada {
		return nil, 0, fmt.Errorf("%w: %s", ErrObjekTidakAda, sha)
	}
	frame := make([]byte, o.UkuranZstd)
	if _, err := p.r.ReadAt(frame, o.Posisi); err != nil {
		return nil, 0, err
	}
	return frame, o.Ukuran, nil
}

// Isi membaca, mendekompresi, dan memverifikasi isi sebuah objek.
func (p *Paket) Isi(sha string) ([]byte, error) {
	frame, ukuran, err := p.Frame(sha)
	if err != nil {
		return nil, err
	}
	return p.dekom.Buka(frame, ukuran, sha)
}

// PeriksaSemua memverifikasi isi seluruh objek tanpa menyimpannya.
func (p *Paket) PeriksaSemua() error {
	for _, o := range p.Manifest.Objek {
		if _, err := p.Isi(o.SHA256); err != nil {
			return err
		}
	}
	return nil
}

// FrameSah membaca frame sebuah objek setelah memastikan isinya utuh, sehingga
// frame dapat disimpan apa adanya tanpa dikompresi ulang.
func (p *Paket) FrameSah(sha string) ([]byte, int64, error) {
	frame, ukuran, err := p.Frame(sha)
	if err != nil {
		return nil, 0, err
	}
	if _, err := p.dekom.Buka(frame, ukuran, sha); err != nil {
		return nil, 0, err
	}
	return frame, ukuran, nil
}
