package pustaka

import (
	"context"
	"database/sql"
	"errors"

	"github.com/badaruddin-arete/pustaka-3t-sync/internal/inti"
)

// ErrTidakDitemukan dipakai bila modul atau berkas tidak ada.
var ErrTidakDitemukan = errors.New("tidak ditemukan")

// InfoModul adalah ringkasan satu varian modul untuk daftar dan pencarian.
type InfoModul struct {
	ID           string `json:"id"`
	Hash         string `json:"hash"`
	Versi        string `json:"versi"`
	Judul        string `json:"judul"`
	Mapel        string `json:"mapel"`
	Fase         string `json:"fase"`
	Ringkasan    string `json:"ringkasan"`
	Utama        string `json:"utama"`
	Diterbitkan  string `json:"diterbitkan"`
	JumlahBerkas int    `json:"jumlah_berkas"`
	Ukuran       int64  `json:"ukuran"`
	Konflik      bool   `json:"konflik"`
}

const kolomInfo = `m.id, m.hash_manifest, m.versi, m.judul, m.mapel, m.fase, m.ringkasan, m.utama, m.diterbitkan,
	(SELECT COUNT(*) FROM berkas b WHERE b.modul_id = m.id AND b.hash_manifest = m.hash_manifest),
	(SELECT COALESCE(SUM(o.ukuran_asli), 0) FROM berkas b JOIN objek o ON o.sha256 = b.sha256 WHERE b.modul_id = m.id AND b.hash_manifest = m.hash_manifest),
	(SELECT COUNT(*) > 1 FROM modul k WHERE k.id = m.id)`

func pindaiInfo(s interface{ Scan(...any) error }, extra ...any) (InfoModul, error) {
	var i InfoModul
	tujuan := append([]any{&i.ID, &i.Hash, &i.Versi, &i.Judul, &i.Mapel, &i.Fase, &i.Ringkasan, &i.Utama, &i.Diterbitkan,
		&i.JumlahBerkas, &i.Ukuran, &i.Konflik}, extra...)
	err := s.Scan(tujuan...)
	return i, err
}

// Daftar mengembalikan modul, bisa disaring menurut mapel dan fase.
func (p *Pustaka) Daftar(ctx context.Context, mapel, fase string) ([]InfoModul, error) {
	rows, err := p.db.QueryContext(ctx, `SELECT `+kolomInfo+` FROM modul m
		WHERE (? = '' OR m.mapel = ?) AND (? = '' OR m.fase = ?)
		ORDER BY m.mapel, m.fase, m.judul, m.id, m.hash_manifest`, mapel, mapel, fase, fase)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	hasil := []InfoModul{}
	for rows.Next() {
		i, err := pindaiInfo(rows)
		if err != nil {
			return nil, err
		}
		hasil = append(hasil, i)
	}
	return hasil, rows.Err()
}

// DetailModul berisi semua varian satu ID modul beserta daftar berkasnya.
type DetailModul struct {
	Info   InfoModul     `json:"info"`
	Berkas []inti.Berkas `json:"berkas"`
}

// Ambil mengembalikan semua varian sebuah modul.
func (p *Pustaka) Ambil(ctx context.Context, id string) ([]DetailModul, error) {
	ms, err := p.muatModul(ctx, id)
	if err != nil {
		return nil, err
	}
	if len(ms) == 0 {
		return nil, ErrTidakDitemukan
	}
	hasil := make([]DetailModul, 0, len(ms))
	for _, m := range ms {
		info, err := pindaiInfo(p.db.QueryRowContext(ctx, `SELECT `+kolomInfo+` FROM modul m WHERE m.id = ? AND m.hash_manifest = ?`, m.ID, m.Hash()))
		if err != nil {
			return nil, err
		}
		hasil = append(hasil, DetailModul{Info: info, Berkas: m.Berkas})
	}
	return hasil, nil
}

// HasilCari adalah satu modul yang cocok dengan kueri.
type HasilCari struct {
	InfoModul
	Cuplikan []Potongan `json:"cuplikan"`
	Skor     float64    `json:"skor"`
}

// CariMaks membatasi jumlah hasil pencarian.
const CariMaks = 50

// Cari mencari modul dengan FTS5. Masukan pengguna disusun ulang menjadi kueri
// awalan yang aman sehingga tidak pernah menimbulkan galat sintaks.
func (p *Pustaka) Cari(ctx context.Context, masukan string, batas int) ([]HasilCari, error) {
	kueri := inti.SusunKueri(masukan)
	hasil := []HasilCari{}
	if kueri == "" {
		return hasil, nil
	}
	if batas <= 0 || batas > CariMaks {
		batas = CariMaks
	}
	rows, err := p.db.QueryContext(ctx, `SELECT `+kolomInfo+`,
			snippet(modul_fts, -1, char(57344), char(57345), '…', 16),
			bm25(modul_fts, 0, 0, 10, 5, 1) AS skor
		FROM modul_fts f JOIN modul m ON m.id = f.modul_id AND m.hash_manifest = f.hash_manifest
		WHERE modul_fts MATCH ? ORDER BY skor, m.id LIMIT ?`, kueri, batas)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var cup string
		var h HasilCari
		info, err := pindaiInfo(rows, &cup, &h.Skor)
		if err != nil {
			return nil, err
		}
		h.InfoModul = info
		h.Cuplikan = PecahCuplikan(cup)
		hasil = append(hasil, h)
	}
	return hasil, rows.Err()
}

// Berkas adalah isi satu berkas modul yang siap dikirim ke peramban.
type Berkas struct {
	Data []byte
	MIME string
}

// BacaBerkas membaca satu berkas dari varian modul dengan hash manifest.
func (p *Pustaka) BacaBerkas(ctx context.Context, hash, jalur string) (Berkas, error) {
	var b Berkas
	var sha string
	err := p.db.QueryRowContext(ctx, `SELECT sha256, mime FROM berkas WHERE hash_manifest = ? AND jalur = ? LIMIT 1`, hash, jalur).Scan(&sha, &b.MIME)
	if errors.Is(err, sql.ErrNoRows) {
		return b, ErrTidakDitemukan
	}
	if err != nil {
		return b, err
	}
	b.Data, err = p.bacaObjek(ctx, p.db, sha)
	return b, err
}

// Status merangkum isi basis data.
type Status struct {
	Modul      int         `json:"modul"`
	Varian     int         `json:"varian"`
	Objek      int         `json:"objek"`
	UkuranAsli int64       `json:"ukuran_asli"`
	UkuranZstd int64       `json:"ukuran_zstd"`
	Konflik    []string    `json:"konflik"`
	Mapel      []string    `json:"mapel"`
	Fase       []string    `json:"fase"`
	Riwayat    []Peristiwa `json:"riwayat"`
}

// Peristiwa adalah satu baris riwayat sinkronisasi.
type Peristiwa struct {
	Waktu      string `json:"waktu"`
	Jenis      string `json:"jenis"`
	Keterangan string `json:"keterangan"`
	Baru       int    `json:"baru"`
	Diperbarui int    `json:"diperbarui"`
	Konflik    int    `json:"konflik"`
}

// AmbilStatus mengembalikan jumlah modul, ukuran, konflik, dan riwayat terbaru.
func (p *Pustaka) AmbilStatus(ctx context.Context) (Status, error) {
	s := Status{Konflik: []string{}, Mapel: []string{}, Fase: []string{}, Riwayat: []Peristiwa{}}
	if err := p.db.QueryRowContext(ctx, `SELECT COUNT(DISTINCT id), COUNT(*) FROM modul`).Scan(&s.Modul, &s.Varian); err != nil {
		return s, err
	}
	if err := p.db.QueryRowContext(ctx, `SELECT COUNT(*), COALESCE(SUM(ukuran_asli), 0), COALESCE(SUM(LENGTH(data_zstd)), 0) FROM objek`).
		Scan(&s.Objek, &s.UkuranAsli, &s.UkuranZstd); err != nil {
		return s, err
	}
	for _, q := range []struct {
		sql    string
		tujuan *[]string
	}{
		{`SELECT id FROM modul GROUP BY id HAVING COUNT(*) > 1 ORDER BY id`, &s.Konflik},
		{`SELECT DISTINCT mapel FROM modul ORDER BY mapel`, &s.Mapel},
		{`SELECT DISTINCT fase FROM modul ORDER BY fase`, &s.Fase},
	} {
		if err := p.daftarTeks(ctx, q.sql, q.tujuan); err != nil {
			return s, err
		}
	}
	rows, err := p.db.QueryContext(ctx, `SELECT waktu, jenis, keterangan, baru, diperbarui, konflik FROM riwayat ORDER BY nomor DESC LIMIT 20`)
	if err != nil {
		return s, err
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var e Peristiwa
		if err := rows.Scan(&e.Waktu, &e.Jenis, &e.Keterangan, &e.Baru, &e.Diperbarui, &e.Konflik); err != nil {
			return s, err
		}
		s.Riwayat = append(s.Riwayat, e)
	}
	return s, rows.Err()
}

func (p *Pustaka) daftarTeks(ctx context.Context, q string, tujuan *[]string) error {
	rows, err := p.db.QueryContext(ctx, q)
	if err != nil {
		return err
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var t string
		if err := rows.Scan(&t); err != nil {
			return err
		}
		*tujuan = append(*tujuan, t)
	}
	return rows.Err()
}
