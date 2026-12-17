// Package pustaka menyimpan modul belajar di SQLite: metadata, berkas yang
// dialamatkan dengan SHA-256, frame zstd, dan indeks pencarian FTS5.
package pustaka

import (
	"context"
	"crypto/ed25519"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"net/url"
	"slices"
	"time"

	// Pengandar SQLite murni Go, tanpa cgo.
	_ "modernc.org/sqlite"

	"github.com/badaruddin-arete/pustaka-3t-sync/internal/inti"
	"github.com/badaruddin-arete/pustaka-3t-sync/internal/paket"
)

// VersiSkema dicatat di PRAGMA user_version.
const VersiSkema = 1

const skema = `
CREATE TABLE IF NOT EXISTS modul (
	id            TEXT NOT NULL,
	hash_manifest TEXT NOT NULL,
	versi         TEXT NOT NULL,
	judul         TEXT NOT NULL,
	mapel         TEXT NOT NULL,
	fase          TEXT NOT NULL,
	ringkasan     TEXT NOT NULL,
	utama         TEXT NOT NULL,
	diterbitkan   TEXT NOT NULL,
	diimpor       TEXT NOT NULL,
	PRIMARY KEY (id, hash_manifest)
) STRICT;
CREATE INDEX IF NOT EXISTS modul_mapel ON modul (mapel, fase, judul);
CREATE TABLE IF NOT EXISTS objek (
	sha256      TEXT PRIMARY KEY,
	ukuran_asli INTEGER NOT NULL,
	data_zstd   BLOB NOT NULL
) STRICT;
CREATE TABLE IF NOT EXISTS berkas (
	modul_id      TEXT NOT NULL,
	hash_manifest TEXT NOT NULL,
	jalur         TEXT NOT NULL,
	sha256        TEXT NOT NULL REFERENCES objek (sha256),
	mime          TEXT NOT NULL,
	PRIMARY KEY (modul_id, hash_manifest, jalur),
	FOREIGN KEY (modul_id, hash_manifest) REFERENCES modul (id, hash_manifest) ON DELETE CASCADE
) STRICT;
CREATE INDEX IF NOT EXISTS berkas_sha ON berkas (sha256);
CREATE INDEX IF NOT EXISTS berkas_hash ON berkas (hash_manifest, jalur);
CREATE VIRTUAL TABLE IF NOT EXISTS modul_fts USING fts5 (
	modul_id UNINDEXED,
	hash_manifest UNINDEXED,
	judul,
	ringkasan,
	isi,
	tokenize = 'unicode61 remove_diacritics 2',
	prefix = '2 3'
);
CREATE TABLE IF NOT EXISTS riwayat (
	nomor      INTEGER PRIMARY KEY,
	waktu      TEXT NOT NULL,
	jenis      TEXT NOT NULL,
	keterangan TEXT NOT NULL,
	baru       INTEGER NOT NULL,
	diperbarui INTEGER NOT NULL,
	konflik    INTEGER NOT NULL
) STRICT;
`

// Pustaka adalah basis data modul satu sekolah.
type Pustaka struct {
	db    *sql.DB
	dekom *paket.Dekompresor
	// Jam dapat diganti dalam pengujian.
	Jam func() time.Time
}

// Buka membuka atau membuat basis data di jalur.
func Buka(jalur string) (*Pustaka, error) {
	q := url.Values{}
	for _, p := range []string{"foreign_keys(1)", "journal_mode(WAL)", "busy_timeout(10000)", "synchronous(NORMAL)"} {
		q.Add("_pragma", p)
	}
	q.Set("_txlock", "immediate")
	db, err := sql.Open("sqlite", "file:"+(&url.URL{Path: jalur}).EscapedPath()+"?"+q.Encode())
	if err != nil {
		return nil, err
	}
	p := &Pustaka{db: db, dekom: paket.BuatDekompresor(paket.BatasObjekBawaan), Jam: time.Now}
	if err := p.siapkan(); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("membuka %s: %w", jalur, err)
	}
	return p, nil
}

func (p *Pustaka) siapkan() error {
	ctx := context.Background()
	var versi int
	if err := p.db.QueryRowContext(ctx, `PRAGMA user_version`).Scan(&versi); err != nil {
		return err
	}
	if versi > VersiSkema {
		return fmt.Errorf("skema basis data versi %d lebih baru dari program ini (%d)", versi, VersiSkema)
	}
	if _, err := p.db.ExecContext(ctx, skema); err != nil {
		return err
	}
	_, err := p.db.ExecContext(ctx, fmt.Sprintf(`PRAGMA user_version = %d`, VersiSkema))
	return err
}

// Tutup menutup basis data.
func (p *Pustaka) Tutup() error {
	p.dekom.Tutup()
	return p.db.Close()
}

// HasilImpor merangkum perubahan dari satu paket.
type HasilImpor struct {
	Baru       []string `json:"baru"`
	Diperbarui []string `json:"diperbarui"`
	Konflik    []string `json:"konflik"`
	Dilewati   int      `json:"dilewati"`
	ObjekBaru  int      `json:"objek_baru"`
}

// ErrObjekHilang menandakan paket delta merujuk objek yang tidak ada di paket
// maupun di basis data, biasanya karena ringkasan yang dipakai sudah usang.
var ErrObjekHilang = errors.New("objek tidak ada di paket maupun di basis data")

// Impor menggabungkan isi paket ke basis data dalam satu transaksi. Bila
// terjadi galat apa pun, basis data tidak berubah. Hash modul selalu dihitung
// ulang dari manifest; isi objek diverifikasi sebelum disimpan.
func (p *Pustaka) Impor(ctx context.Context, pk *paket.Paket) (HasilImpor, error) {
	var h HasilImpor
	tx, err := p.db.BeginTx(ctx, nil)
	if err != nil {
		return h, err
	}
	defer func() { _ = tx.Rollback() }()
	waktu := p.Jam().UTC().Format(time.RFC3339)
	for _, m := range pk.Manifest.Modul {
		status, err := p.imporModul(ctx, tx, pk, m, waktu, &h.ObjekBaru)
		if err != nil {
			return HasilImpor{}, fmt.Errorf("modul %s: %w", m.ID, err)
		}
		switch status {
		case statusBaru:
			h.Baru = append(h.Baru, m.ID)
		case statusDiperbarui:
			h.Diperbarui = append(h.Diperbarui, m.ID)
		case statusKonflik:
			h.Konflik = append(h.Konflik, m.ID)
		default:
			h.Dilewati++
		}
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM objek WHERE sha256 NOT IN (SELECT sha256 FROM berkas)`); err != nil {
		return HasilImpor{}, err
	}
	ket := pk.Manifest.Jenis
	if pk.Manifest.Penerbit != "" {
		ket += " dari " + pk.Manifest.Penerbit
	}
	if pk.Bertanda {
		ket += " (kunci " + paket.SidikJari(pk.KunciPenerbit) + ")"
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO riwayat (waktu, jenis, keterangan, baru, diperbarui, konflik) VALUES (?, 'impor', ?, ?, ?, ?)`,
		waktu, ket, len(h.Baru), len(h.Diperbarui), len(h.Konflik)); err != nil {
		return HasilImpor{}, err
	}
	if err := tx.Commit(); err != nil {
		return HasilImpor{}, err
	}
	return h, nil
}

type statusModul int

const (
	statusDilewati statusModul = iota
	statusBaru
	statusDiperbarui
	statusKonflik
)

func (p *Pustaka) imporModul(ctx context.Context, tx *sql.Tx, pk *paket.Paket, m inti.Modul, waktu string, objekBaru *int) (statusModul, error) {
	hash := m.Hash()
	rows, err := tx.QueryContext(ctx, `SELECT versi, hash_manifest FROM modul WHERE id = ?`, m.ID)
	if err != nil {
		return 0, err
	}
	type varian struct{ versi, hash string }
	var lama []varian
	for rows.Next() {
		var v varian
		if err := rows.Scan(&v.versi, &v.hash); err != nil {
			_ = rows.Close()
			return 0, err
		}
		lama = append(lama, v)
	}
	if err := rows.Close(); err != nil {
		return 0, err
	}
	status := statusBaru
	if len(lama) > 0 {
		c := inti.BandingkanStringVersi(m.Versi, lama[0].versi)
		switch {
		case c < 0:
			return statusDilewati, nil
		case c > 0:
			if err := hapusModul(ctx, tx, m.ID); err != nil {
				return 0, err
			}
			status = statusDiperbarui
		case slices.ContainsFunc(lama, func(v varian) bool { return v.hash == hash }):
			return statusDilewati, nil
		default:
			status = statusKonflik
		}
	}
	for _, b := range m.Berkas {
		ada, err := adaObjek(ctx, tx, b.SHA256)
		if err != nil {
			return 0, err
		}
		if !ada && !pk.Punya(b.SHA256) {
			return 0, fmt.Errorf("%w: %s; buat ringkasan baru lalu minta paket lagi", ErrObjekHilang, b.Jalur)
		}
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO modul (id, hash_manifest, versi, judul, mapel, fase, ringkasan, utama, diterbitkan, diimpor)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		m.ID, hash, m.Versi, m.Judul, m.Mapel, m.Fase, m.Ringkasan, m.Utama, m.Diterbitkan, waktu); err != nil {
		return 0, err
	}
	var teks []string
	for _, b := range m.Berkas {
		// Objek disimpan lebih dulu agar kunci asing berkas terpenuhi.
		if err := pastikanObjek(ctx, tx, pk, b.SHA256, objekBaru); err != nil {
			return 0, err
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO berkas (modul_id, hash_manifest, jalur, sha256, mime) VALUES (?, ?, ?, ?, ?)`,
			m.ID, hash, b.Jalur, b.SHA256, b.MIME); err != nil {
			return 0, err
		}
		if t := jenisTeks(b.MIME); t != "" && len(teks) < 64 {
			data, err := p.bacaObjek(ctx, tx, b.SHA256)
			if err != nil {
				return 0, err
			}
			teks = append(teks, AmbilTeks(data, t))
		}
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO modul_fts (modul_id, hash_manifest, judul, ringkasan, isi) VALUES (?, ?, ?, ?, ?)`,
		m.ID, hash, m.Judul, m.Ringkasan, potongTeks(teks)); err != nil {
		return 0, err
	}
	return status, nil
}

func pastikanObjek(ctx context.Context, tx *sql.Tx, pk *paket.Paket, sha string, objekBaru *int) error {
	ada, err := adaObjek(ctx, tx, sha)
	if err != nil || ada {
		return err
	}
	frame, ukuran, err := pk.FrameSah(sha)
	if err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO objek (sha256, ukuran_asli, data_zstd) VALUES (?, ?, ?)`, sha, ukuran, frame); err != nil {
		return err
	}
	*objekBaru++
	return nil
}

func hapusModul(ctx context.Context, tx *sql.Tx, id string) error {
	if _, err := tx.ExecContext(ctx, `DELETE FROM modul_fts WHERE modul_id = ?`, id); err != nil {
		return err
	}
	_, err := tx.ExecContext(ctx, `DELETE FROM modul WHERE id = ?`, id)
	return err
}

func adaObjek(ctx context.Context, q kueri, sha string) (bool, error) {
	var ada bool
	err := q.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM objek WHERE sha256 = ?)`, sha).Scan(&ada)
	return ada, err
}

type kueri interface {
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
}

func (p *Pustaka) bacaObjek(ctx context.Context, q kueri, sha string) ([]byte, error) {
	var ukuran int64
	var frame []byte
	if err := q.QueryRowContext(ctx, `SELECT ukuran_asli, data_zstd FROM objek WHERE sha256 = ?`, sha).Scan(&ukuran, &frame); err != nil {
		return nil, err
	}
	return p.dekom.Buka(frame, ukuran, sha)
}

// Ringkasan membentuk keterangan katalog dan objek sekolah ini.
func (p *Pustaka) Ringkasan(ctx context.Context, sekolah string) (inti.Ringkasan, error) {
	r := inti.Ringkasan{Format: inti.FormatRingkasan, Sekolah: sekolah, Katalog: inti.Katalog{}, Objek: []string{}}
	rows, err := p.db.QueryContext(ctx, `SELECT id, versi, hash_manifest FROM modul ORDER BY id, hash_manifest`)
	if err != nil {
		return r, err
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var id, versi, hash string
		if err := rows.Scan(&id, &versi, &hash); err != nil {
			return r, err
		}
		r.Katalog = inti.Gabung(r.Katalog, inti.Katalog{id: {Versi: versi, Hash: []string{hash}}})
	}
	if err := rows.Err(); err != nil {
		return r, err
	}
	obj, err := p.db.QueryContext(ctx, `SELECT sha256 FROM objek ORDER BY sha256`)
	if err != nil {
		return r, err
	}
	defer func() { _ = obj.Close() }()
	for obj.Next() {
		var h string
		if err := obj.Scan(&h); err != nil {
			return r, err
		}
		r.Objek = append(r.Objek, h)
	}
	return r, obj.Err()
}

// SemuaModul memuat seluruh modul beserta berkasnya, termasuk varian konflik.
func (p *Pustaka) SemuaModul(ctx context.Context) ([]inti.Modul, error) {
	return p.muatModul(ctx, "")
}

// muatModul memuat semua modul, atau hanya varian satu ID bila id diisi.
func (p *Pustaka) muatModul(ctx context.Context, id string) ([]inti.Modul, error) {
	rows, err := p.db.QueryContext(ctx, `SELECT id, hash_manifest, versi, judul, mapel, fase, ringkasan, utama, diterbitkan
		FROM modul WHERE (? = '' OR id = ?) ORDER BY id, hash_manifest`, id, id)
	if err != nil {
		return nil, err
	}
	type kunciModul struct{ id, hash string }
	var hasil []inti.Modul
	var kunci []kunciModul
	for rows.Next() {
		var m inti.Modul
		var h string
		if err := rows.Scan(&m.ID, &h, &m.Versi, &m.Judul, &m.Mapel, &m.Fase, &m.Ringkasan, &m.Utama, &m.Diterbitkan); err != nil {
			_ = rows.Close()
			return nil, err
		}
		hasil = append(hasil, m)
		kunci = append(kunci, kunciModul{m.ID, h})
	}
	if err := rows.Close(); err != nil {
		return nil, err
	}
	for i, k := range kunci {
		b, err := p.db.QueryContext(ctx, `SELECT b.jalur, b.sha256, o.ukuran_asli, b.mime FROM berkas b JOIN objek o ON o.sha256 = b.sha256
			WHERE b.modul_id = ? AND b.hash_manifest = ? ORDER BY b.jalur`, k.id, k.hash)
		if err != nil {
			return nil, err
		}
		for b.Next() {
			var f inti.Berkas
			if err := b.Scan(&f.Jalur, &f.SHA256, &f.Ukuran, &f.MIME); err != nil {
				_ = b.Close()
				return nil, err
			}
			hasil[i].Berkas = append(hasil[i].Berkas, f)
		}
		if err := b.Close(); err != nil {
			return nil, err
		}
		hasil[i] = hasil[i].Kanonik()
	}
	return hasil, nil
}

// OpsiEkspor mengatur pembuatan paket dari basis data.
type OpsiEkspor struct {
	Penerbit   string
	Kunci      ed25519.PrivateKey
	BatasPaket int64
	// Untuk berisi ringkasan sekolah tujuan; bila nil, dibuat paket penuh.
	Untuk *inti.Ringkasan
}

// Ekspor menulis paket penuh, atau paket delta bila opsi.Untuk diisi.
func (p *Pustaka) Ekspor(ctx context.Context, w io.Writer, opsi OpsiEkspor) (inti.Manifest, error) {
	semua, err := p.SemuaModul(ctx)
	if err != nil {
		return inti.Manifest{}, err
	}
	isi := paket.Isi{Jenis: inti.JenisPenuh, Penerbit: opsi.Penerbit, Modul: semua, Objek: inti.SemuaObjek(semua)}
	if opsi.Untuk != nil {
		if err := opsi.Untuk.Validasi(); err != nil {
			return inti.Manifest{}, err
		}
		isi.Jenis = inti.JenisDelta
		isi.Modul, isi.Objek = inti.PilihDelta(semua, *opsi.Untuk)
	} else if len(semua) == 0 {
		return inti.Manifest{}, errors.New("basis data belum berisi modul")
	}
	sedia := func(sha string) ([]byte, int64, error) {
		var ukuran int64
		var frame []byte
		err := p.db.QueryRowContext(ctx, `SELECT ukuran_asli, data_zstd FROM objek WHERE sha256 = ?`, sha).Scan(&ukuran, &frame)
		return frame, ukuran, err
	}
	return paket.Tulis(w, isi, sedia, opsi.Kunci, opsi.BatasPaket)
}

// CatatRiwayat menambahkan satu baris riwayat, misalnya saat paket dikirim.
func (p *Pustaka) CatatRiwayat(ctx context.Context, jenis, keterangan string) error {
	_, err := p.db.ExecContext(ctx, `INSERT INTO riwayat (waktu, jenis, keterangan, baru, diperbarui, konflik) VALUES (?, ?, ?, 0, 0, 0)`,
		p.Jam().UTC().Format(time.RFC3339), jenis, keterangan)
	return err
}
