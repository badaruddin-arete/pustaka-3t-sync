// Package server menyajikan antarmuka web dan API pustaka di jaringan lokal
// sekolah, tanpa akses internet.
package server

import (
	"crypto/ed25519"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"net/http"
	"os"
	"path"
	"strconv"
	"strings"
	"time"

	"github.com/badaruddin-arete/pustaka-3t-sync/internal/inti"
	"github.com/badaruddin-arete/pustaka-3t-sync/internal/paket"
	"github.com/badaruddin-arete/pustaka-3t-sync/internal/pustaka"
)

//go:embed all:ui
var uiTertanam embed.FS

// BatasRingkasan membatasi ukuran ringkasan yang dikirim sekolah lain.
const BatasRingkasan = 16 << 20

// Opsi mengatur server.
type Opsi struct {
	Sekolah    string
	Penerbit   string
	Versi      string
	Kunci      ed25519.PrivateKey
	BatasPaket int64
	Log        *slog.Logger
	// UI dapat diganti dalam pengujian; bawaannya antarmuka tertanam.
	UI fs.FS
}

type server struct {
	p    *pustaka.Pustaka
	opsi Opsi
}

// Baru membuat penangan HTTP untuk pustaka p.
func Baru(p *pustaka.Pustaka, opsi Opsi) http.Handler {
	if opsi.Log == nil {
		opsi.Log = slog.New(slog.DiscardHandler)
	}
	if opsi.UI == nil {
		sub, err := fs.Sub(uiTertanam, "ui")
		if err != nil {
			panic(err)
		}
		opsi.UI = sub
	}
	s := &server{p: p, opsi: opsi}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/status", s.status)
	mux.HandleFunc("GET /api/modul", s.daftar)
	mux.HandleFunc("GET /api/modul/{id}", s.ambil)
	mux.HandleFunc("GET /api/cari", s.cari)
	mux.HandleFunc("GET /api/ringkasan", s.ringkasan)
	mux.HandleFunc("POST /api/paket-delta", s.paketDelta)
	mux.HandleFunc("GET /baca/{hash}/{jalur...}", s.baca)
	mux.Handle("GET /", halamanUI(opsi.UI))
	return amankan(mux)
}

const cspUI = "default-src 'self'; img-src 'self' data:; style-src 'self' 'unsafe-inline'; script-src 'self'; " +
	"connect-src 'self'; frame-src 'self'; base-uri 'none'; form-action 'self'; object-src 'none'; frame-ancestors 'none'"

// cspModul menjalankan isi modul di kotak pasir: skrip boleh berjalan, tetapi
// dokumen tidak berasal dari situs pustaka sehingga tidak dapat membaca API.
const cspModul = "sandbox allow-scripts allow-popups; frame-ancestors 'self'; object-src 'none'; base-uri 'none'"

func amankan(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Cross-Origin-Resource-Policy", "same-origin")
		h.Set("Permissions-Policy", "camera=(), microphone=(), geolocation=(), payment=()")
		if isiModul(r.URL.Path) {
			h.Set("Content-Security-Policy", cspModul)
		} else {
			h.Set("Content-Security-Policy", cspUI)
			h.Set("X-Frame-Options", "DENY")
			h.Set("Cross-Origin-Opener-Policy", "same-origin")
		}
		next.ServeHTTP(w, r)
	})
}

// isiModul membedakan berkas modul (/baca/{hash}/{jalur}) dari halaman
// pembaca antarmuka (/baca/), yang harus tetap boleh memanggil API.
func isiModul(p string) bool {
	sisa, ok := strings.CutPrefix(p, "/baca/")
	return ok && strings.Contains(sisa, "/")
}

func (s *server) json(w http.ResponseWriter, kode int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(kode)
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(true)
	if err := enc.Encode(v); err != nil {
		s.opsi.Log.Warn("gagal mengirim JSON", "galat", err)
	}
}

func (s *server) galat(w http.ResponseWriter, r *http.Request, kode int, pesan string, err error) {
	if err != nil && kode >= 500 {
		s.opsi.Log.Error(pesan, "jalur", r.URL.Path, "galat", err)
	}
	s.json(w, kode, map[string]string{"galat": pesan})
}

func (s *server) status(w http.ResponseWriter, r *http.Request) {
	st, err := s.p.AmbilStatus(r.Context())
	if err != nil {
		s.galat(w, r, http.StatusInternalServerError, "gagal membaca status", err)
		return
	}
	s.json(w, http.StatusOK, map[string]any{"sekolah": s.opsi.Sekolah, "versi": s.opsi.Versi, "status": st})
}

func (s *server) daftar(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	ms, err := s.p.Daftar(r.Context(), q.Get("mapel"), q.Get("fase"))
	if err != nil {
		s.galat(w, r, http.StatusInternalServerError, "gagal membaca daftar modul", err)
		return
	}
	s.json(w, http.StatusOK, ms)
}

func (s *server) ambil(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if inti.ValidasiID(id) != nil {
		s.galat(w, r, http.StatusBadRequest, "ID modul tidak sah", nil)
		return
	}
	d, err := s.p.Ambil(r.Context(), id)
	switch {
	case errors.Is(err, pustaka.ErrTidakDitemukan):
		s.galat(w, r, http.StatusNotFound, "modul tidak ditemukan", nil)
	case err != nil:
		s.galat(w, r, http.StatusInternalServerError, "gagal membaca modul", err)
	default:
		s.json(w, http.StatusOK, d)
	}
}

func (s *server) cari(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	batas, _ := strconv.Atoi(q.Get("batas"))
	h, err := s.p.Cari(r.Context(), q.Get("q"), batas)
	if err != nil {
		s.galat(w, r, http.StatusInternalServerError, "pencarian gagal", err)
		return
	}
	s.json(w, http.StatusOK, h)
}

func (s *server) ringkasan(w http.ResponseWriter, r *http.Request) {
	rk, err := s.p.Ringkasan(r.Context(), s.opsi.Sekolah)
	if err != nil {
		s.galat(w, r, http.StatusInternalServerError, "gagal membuat ringkasan", err)
		return
	}
	s.json(w, http.StatusOK, rk)
}

func (s *server) paketDelta(w http.ResponseWriter, r *http.Request) {
	var rk inti.Ringkasan
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, BatasRingkasan))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&rk); err != nil {
		s.galat(w, r, http.StatusBadRequest, "ringkasan tidak dapat dibaca: "+err.Error(), nil)
		return
	}
	if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		s.galat(w, r, http.StatusBadRequest, "ringkasan berisi data tambahan", nil)
		return
	}
	if err := rk.Validasi(); err != nil {
		s.galat(w, r, http.StatusBadRequest, err.Error(), nil)
		return
	}
	tmp, err := os.CreateTemp("", "pustaka-delta-*.p3t")
	if err != nil {
		s.galat(w, r, http.StatusInternalServerError, "gagal menyiapkan paket", err)
		return
	}
	defer func() {
		_ = tmp.Close()
		_ = os.Remove(tmp.Name())
	}()
	mf, err := s.p.Ekspor(r.Context(), tmp, pustaka.OpsiEkspor{Penerbit: s.opsi.Penerbit, Kunci: s.opsi.Kunci, BatasPaket: s.opsi.BatasPaket, Untuk: &rk})
	if err != nil {
		kode := http.StatusInternalServerError
		if errors.Is(err, paket.ErrMelebihiBatas) {
			kode = http.StatusRequestEntityTooLarge
		}
		s.galat(w, r, kode, "gagal membuat paket: "+err.Error(), err)
		return
	}
	if len(mf.Modul) > 0 {
		ket := fmt.Sprintf("paket delta %d modul untuk %s", len(mf.Modul), namaAtauTanpa(rk.Sekolah))
		if err := s.p.CatatRiwayat(r.Context(), "kirim", ket); err != nil {
			s.opsi.Log.Warn("gagal mencatat riwayat", "galat", err)
		}
	}
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Disposition", `attachment; filename="pustaka-delta.p3t"`)
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Pustaka-Modul", strconv.Itoa(len(mf.Modul)))
	http.ServeContent(w, r, "", time.Time{}, tmp)
}

// halamanUI menyajikan berkas antarmuka dan memakai 404.html untuk alamat yang
// tidak dikenal, agar pengguna tetap melihat halaman yang rapi.
func halamanUI(ui fs.FS) http.Handler {
	berkas := http.FileServerFS(ui)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		nama := strings.Trim(path.Clean(r.URL.Path), "/")
		if nama == "" || ada(ui, nama) || ada(ui, path.Join(nama, "index.html")) {
			berkas.ServeHTTP(w, r)
			return
		}
		data, err := fs.ReadFile(ui, "404.html")
		if err != nil {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusNotFound)
		if r.Method != http.MethodHead {
			_, _ = w.Write(data)
		}
	})
}

func ada(ui fs.FS, nama string) bool {
	if !fs.ValidPath(nama) {
		return false
	}
	_, err := fs.Stat(ui, nama)
	return err == nil
}

func namaAtauTanpa(s string) string {
	if s == "" {
		return "sekolah tanpa nama"
	}
	return s
}

func (s *server) baca(w http.ResponseWriter, r *http.Request) {
	hash, jalur := r.PathValue("hash"), r.PathValue("jalur")
	if !inti.HashSah(hash) || inti.ValidasiJalur(jalur) != nil {
		http.NotFound(w, r)
		return
	}
	b, err := s.p.BacaBerkas(r.Context(), hash, jalur)
	switch {
	case errors.Is(err, pustaka.ErrTidakDitemukan):
		http.NotFound(w, r)
		return
	case err != nil:
		s.galat(w, r, http.StatusInternalServerError, "gagal membaca berkas", err)
		return
	}
	w.Header().Set("Content-Type", b.MIME)
	// Isi beralamat hash tidak pernah berubah.
	w.Header().Set("Cache-Control", "private, max-age=86400, immutable")
	w.Header().Set("Content-Length", strconv.Itoa(len(b.Data)))
	w.WriteHeader(http.StatusOK)
	if r.Method != http.MethodHead {
		_, _ = w.Write(b.Data)
	}
}
