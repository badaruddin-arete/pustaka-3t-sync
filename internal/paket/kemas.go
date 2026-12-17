package paket

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"slices"
	"strings"

	"github.com/badaruddin-arete/pustaka-3t-sync/internal/inti"
)

// NamaMetadata adalah nama berkas metadata di setiap folder modul.
const NamaMetadata = "modul.json"

// metadataModul adalah isi modul.json yang ditulis guru atau penyusun.
type metadataModul struct {
	ID        string `json:"id"`
	Versi     string `json:"versi"`
	Judul     string `json:"judul"`
	Mapel     string `json:"mapel"`
	Fase      string `json:"fase"`
	Ringkasan string `json:"ringkasan"`
	Utama     string `json:"utama"`
}

// SumberFolder adalah hasil pemindaian folder modul: daftar modul dan lokasi
// berkas untuk setiap hash objek.
type SumberFolder struct {
	Modul []inti.Modul
	fsys  fs.FS
	jalur map[string]string // sha → jalur di fsys
}

// PindaiFolder membaca setiap subfolder akar yang berisi modul.json. Berkas
// dan folder yang namanya diawali titik dilewati. diterbitkan adalah tanggal
// RFC 3339 yang dicatat untuk semua modul.
func PindaiFolder(fsys fs.FS, diterbitkan string) (*SumberFolder, error) {
	entri, err := fs.ReadDir(fsys, ".")
	if err != nil {
		return nil, err
	}
	sf := &SumberFolder{fsys: fsys, jalur: map[string]string{}}
	for _, e := range entri {
		if !e.IsDir() || strings.HasPrefix(e.Name(), ".") {
			continue
		}
		if _, err := fs.Stat(fsys, path.Join(e.Name(), NamaMetadata)); err != nil {
			continue
		}
		m, err := sf.pindaiModul(e.Name(), diterbitkan)
		if err != nil {
			return nil, err
		}
		sf.Modul = append(sf.Modul, m)
	}
	if len(sf.Modul) == 0 {
		return nil, fmt.Errorf("tidak ada subfolder berisi %s", NamaMetadata)
	}
	return sf, nil
}

func (sf *SumberFolder) pindaiModul(dir, diterbitkan string) (inti.Modul, error) {
	var meta metadataModul
	b, err := fs.ReadFile(sf.fsys, path.Join(dir, NamaMetadata))
	if err != nil {
		return inti.Modul{}, err
	}
	dec := json.NewDecoder(strings.NewReader(string(b)))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&meta); err != nil {
		return inti.Modul{}, fmt.Errorf("%s/%s: %w", dir, NamaMetadata, err)
	}
	if meta.Utama == "" {
		meta.Utama = "index.html"
	}
	m := inti.Modul{
		ID: meta.ID, Versi: meta.Versi, Judul: meta.Judul, Mapel: meta.Mapel, Fase: meta.Fase,
		Ringkasan: meta.Ringkasan, Utama: meta.Utama, Diterbitkan: diterbitkan,
	}
	err = fs.WalkDir(sf.fsys, dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if p != dir && strings.HasPrefix(d.Name(), ".") {
			if d.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		if d.IsDir() || p == path.Join(dir, NamaMetadata) {
			return nil
		}
		if !d.Type().IsRegular() {
			return fmt.Errorf("%s bukan berkas biasa", p)
		}
		data, err := fs.ReadFile(sf.fsys, p)
		if err != nil {
			return err
		}
		sha := HashData(data)
		sf.jalur[sha] = p
		m.Berkas = append(m.Berkas, inti.Berkas{
			Jalur:  strings.TrimPrefix(p, dir+"/"),
			SHA256: sha,
			Ukuran: int64(len(data)),
			MIME:   TebakMIME(p),
		})
		return nil
	})
	if err != nil {
		return inti.Modul{}, err
	}
	m = m.Kanonik()
	if err := m.Validasi(); err != nil {
		return inti.Modul{}, fmt.Errorf("folder %s: %w", dir, err)
	}
	return m, nil
}

// Objek mengembalikan seluruh hash objek dari folder, terurut.
func (sf *SumberFolder) Objek() []string {
	h := make([]string, 0, len(sf.jalur))
	for sha := range sf.jalur {
		h = append(h, sha)
	}
	slices.Sort(h)
	return h
}

// Penyedia membaca dan mengompres berkas saat paket ditulis. Berkas yang
// berubah sejak dipindai ditolak.
func (sf *SumberFolder) Penyedia() PenyediaObjek {
	return func(sha string) ([]byte, int64, error) {
		p, ada := sf.jalur[sha]
		if !ada {
			return nil, 0, ErrObjekTidakAda
		}
		data, err := fs.ReadFile(sf.fsys, p)
		if err != nil {
			return nil, 0, err
		}
		if HashData(data) != sha {
			return nil, 0, errors.New(p + " berubah setelah dipindai")
		}
		return Kompres(data), int64(len(data)), nil
	}
}

// tabelMIME memakai daftar tetap agar hasil sama di semua sistem operasi.
var tabelMIME = map[string]string{
	".html":  "text/html; charset=utf-8",
	".htm":   "text/html; charset=utf-8",
	".css":   "text/css; charset=utf-8",
	".js":    "text/javascript; charset=utf-8",
	".mjs":   "text/javascript; charset=utf-8",
	".json":  "application/json",
	".txt":   "text/plain; charset=utf-8",
	".md":    "text/markdown; charset=utf-8",
	".svg":   "image/svg+xml",
	".png":   "image/png",
	".jpg":   "image/jpeg",
	".jpeg":  "image/jpeg",
	".gif":   "image/gif",
	".webp":  "image/webp",
	".mp3":   "audio/mpeg",
	".ogg":   "audio/ogg",
	".mp4":   "video/mp4",
	".webm":  "video/webm",
	".pdf":   "application/pdf",
	".woff2": "font/woff2",
}

// TebakMIME menentukan tipe MIME dari ekstensi berkas.
func TebakMIME(p string) string {
	if t, ada := tabelMIME[strings.ToLower(path.Ext(p))]; ada {
		return t
	}
	return "application/octet-stream"
}
